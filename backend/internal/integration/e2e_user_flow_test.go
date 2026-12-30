//go:build e2e

package integration

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const model = "claude-sonnet-4-20250514"

type customer struct {
	id       int64
	token    string
	password string
}

func (app *application) register(t *testing.T, email string) customer {
	t.Helper()
	credentials := map[string]string{"email": email, "password": uuid.NewString()}
	registered := app.api(t, "POST", "/auth/register", "", credentials)
	id := registered.Get("user.id").Int()
	require.NotEmpty(t, registered.Get("access_token").String())
	return app.loginCustomer(t, id, email, credentials["password"])
}

// Use the admin workflow for fixtures that don't exercise public registration (5 per minute).
func (app *application) createCustomer(t *testing.T, email string, balance float64) customer {
	t.Helper()
	password := uuid.NewString()
	created := app.api(t, "POST", "/admin/users", app.admin, map[string]any{
		"email": email, "password": password, "balance": balance, "concurrency": 2,
	})
	return app.loginCustomer(t, created.Get("id").Int(), email, password)
}

func (app *application) loginCustomer(t *testing.T, id int64, email, password string) customer {
	t.Helper()
	require.Positive(t, id)
	login := app.api(t, "POST", "/auth/login", "", map[string]string{"email": email, "password": password})
	token := login.Get("access_token").String()
	require.NotEmpty(t, token)
	profile := app.api(t, "GET", "/user/profile", token, nil)
	require.Equal(t, id, profile.Get("id").Int())
	require.Equal(t, email, profile.Get("email").String())
	require.Equal(t, "user", profile.Get("role").String())
	return customer{id, token, password}
}

func (app *application) group(t *testing.T, name, platform string) int64 {
	t.Helper()
	payload := map[string]any{"name": name, "platform": platform, "rate_multiplier": 1, "subscription_type": "standard"}
	if platform == "subscription" {
		payload["subscription_type"] = "subscription"
		payload["daily_limit_usd"] = 10
	}
	group := app.api(t, "POST", "/admin/groups", app.admin, payload)
	id := group.Get("id").Int()
	require.Positive(t, id)
	return id
}

func (app *application) account(t *testing.T, groupID int64, platform, name string, priority int, upstream string) int64 {
	t.Helper()
	account := app.api(t, "POST", "/admin/accounts", app.admin, map[string]any{
		"name": name, "platform": platform, "type": "apikey", "concurrency": 4, "priority": priority,
		"group_ids": []int64{groupID}, "credentials": map[string]string{"api_key": "test-" + name, "base_url": upstream},
	})
	id := account.Get("id").Int()
	require.Positive(t, id)
	return id
}

func (app *application) balance(t *testing.T, user customer) float64 {
	t.Helper()
	profile := app.api(t, "GET", "/user/profile", user.token, nil)
	require.Equal(t, gjson.Number, profile.Get("balance").Type)
	return profile.Get("balance").Float()
}

func TestApplication(t *testing.T) {
	app := startApplication(t)
	t.Run("registration to billed usage", func(t *testing.T) { app.userFlow(t, false) })
	t.Run("failover bills only the winner", func(t *testing.T) { app.userFlow(t, true) })
	t.Run("recharge duplicate callback and refund", app.paymentFlow)
	t.Run("funding sources stay separate", app.walletFlow)
	t.Run("admin write retries and redemption", app.adminWriteFlow)
	t.Run("OpenAI and Gemini metering", app.providerFlow)
	t.Run("batch image retry history", app.imageRetryHistory)
}

func (app *application) userFlow(t *testing.T, failover bool) {
	name := "standard"
	if failover {
		name = "failover"
	}
	user := app.register(t, name+"@example.com")
	app.request(t, "GET", "/api/v1/admin/accounts", user.token, nil, http.StatusForbidden)
	app.api(t, "POST", fmt.Sprintf("/admin/users/%d/balance", user.id), app.admin, map[string]any{"operation": "set", "balance": 10})
	require.Equal(t, 10.0, app.balance(t, user))
	group := app.group(t, name, "anthropic")
	var calls, failures atomic.Int64
	var reject atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") == "test-unavailable" {
			failures.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(503)
			fmt.Fprint(w, `{"type":"error","error":{"type":"overloaded_error","message":"unavailable"}}`)
			return
		}
		calls.Add(1)
		assert.Equal(t, "test-"+name, r.Header.Get("x-api-key"))
		if reject.Load() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"type":"error","error":{"type":"invalid_request_error","message":"invalid request"}}`)
			return
		}
		answer(t, w, r)
	}))
	defer upstream.Close()
	if failover {
		app.account(t, group, "anthropic", "unavailable", 1, upstream.URL)
	}
	account := app.account(t, group, "anthropic", name, 100, upstream.URL)
	key := app.api(t, "POST", "/keys", user.token, map[string]any{"name": "user-key", "group_id": group, "billing_source": "balance"})
	secret := key.Get("key").String()
	require.NotEmpty(t, secret)
	require.Positive(t, key.Get("id").Int())
	models := app.request(t, "GET", "/v1/models", secret, nil, 200)
	require.NotEmpty(t, gjson.GetBytes(models, "data").Array())
	if failover {
		msg := message()
		msg["stream"] = true
		body := app.request(t, "POST", "/v1/messages", secret, msg, 200)
		require.NoError(t, checkStream(bytes.NewReader(body), false))
		require.Contains(t, string(body), "local answer")
	} else {
		app.invoke(t, secret)
	}
	require.EqualValues(t, 1, calls.Load())

	if failover {
		require.Positive(t, failures.Load())
	} else {
		require.Zero(t, failures.Load())
	}
	// The HTTP response can finish before the usage and billing workers commit.
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		var records int
		var balance float64
		err := app.db.QueryRowContext(t.Context(), `SELECT balance, (SELECT count(*) FROM usage_logs WHERE user_id=users.id) FROM users WHERE id=$1`, user.id).Scan(&balance, &records)
		assert.NoError(c, err)
		assert.Equal(c, 1, records)
		assert.InDelta(c, 9.994, balance, 1e-8)
	}, 10*time.Second, 100*time.Millisecond)
	require.InDelta(t, 9.994, app.balance(t, user), 1e-8)
	stats := app.api(t, "GET", "/usage/dashboard/stats", user.token, nil)
	require.EqualValues(t, 1, stats.Get("total_requests").Int())
	require.EqualValues(t, 1200, stats.Get("total_tokens").Int())
	require.InDelta(t, 0.006, stats.Get("total_actual_cost").Float(), 1e-8)
	usage := app.api(t, "GET", "/usage", user.token, nil)
	require.EqualValues(t, 1, usage.Get("total").Int())
	require.Equal(t, key.Get("id").Int(), usage.Get("items.0.api_key_id").Int())
	require.Equal(t, account, usage.Get("items.0.account_id").Int())
	require.Equal(t, model, usage.Get("items.0.model").String())
	if !failover {
		other := app.createCustomer(t, "other@example.com", 0)
		denied := app.request(t, "GET", "/api/v1/keys/"+key.Get("id").String(), other.token, nil, http.StatusNotFound)
		require.NotContains(t, string(denied), secret)
		require.Zero(t, app.api(t, "GET", "/usage", other.token, nil).Get("total").Int())
	}
	reject.Store(true)
	app.request(t, "POST", "/v1/messages", secret, message(), http.StatusBadRequest)
	require.EqualValues(t, 2, calls.Load(), "a terminal upstream failure must not be replayed")
	app.api(t, "DELETE", "/keys/"+key.Get("id").String(), user.token, nil)
	app.request(t, "POST", "/v1/messages", secret, message(), http.StatusUnauthorized)
	require.EqualValues(t, 2, calls.Load())
	require.InDelta(t, 9.994, app.balance(t, user), 1e-8)
	require.EqualValues(t, 1, app.api(t, "GET", "/usage", user.token, nil).Get("total").Int())
}

func answer(t *testing.T, w http.ResponseWriter, r *http.Request) {
	assert.Equal(t, "/v1/messages", r.URL.Path)

	body, err := io.ReadAll(r.Body)
	assert.NoError(t, err)
	assert.Equal(t, model, gjson.GetBytes(body, "model").String())
	w.Header().Set("request-id", uuid.NewString())
	if gjson.GetBytes(body, "stream").Bool() {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, answerStream)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id":"msg_test","type":"message","role":"assistant","model":%q,"content":[{"type":"text","text":"local answer"}],"stop_reason":"end_turn","usage":{"input_tokens":1000,"output_tokens":200}}`, model)
}

func (app *application) invoke(t *testing.T, secret string) {
	t.Helper()
	require.NotEmpty(t, secret)
	msg := message()
	reply := app.request(t, "POST", "/v1/messages", secret, msg, 200)
	require.Equal(t, "local answer", gjson.GetBytes(reply, "content.0.text").String())
}

func message() map[string]any {
	return map[string]any{"model": model, "max_tokens": 256, "messages": []map[string]string{{"role": "user", "content": "hello"}}}
}

const answerStream = `event: message_start
data: {"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","model":"claude-sonnet-4-20250514","content":[],"usage":{"input_tokens":1000,"output_tokens":0}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"local answer"}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":200}}

event: message_stop
data: {"type":"message_stop"}

`

func TestRejectBrokenResponses(t *testing.T) {
	for _, status := range []int{302, 401, 404, 429, 500, 503} {
		require.Error(t, checkStatus(status, 200))
	}
	for _, payload := range []string{`<html>Not Found</html>`, `{"data":{}}`, `{"code":1,"data":{}}`, `{"code":0,"data":null}`, `{"code":0,"data":{}}garbage`} {
		_, err := apiData([]byte(payload))
		require.Error(t, err, payload)
	}
	start, _, _ := strings.Cut(answerStream, "event: message_stop")
	for _, stream := range []string{"", start, start + `data: {"type":"error"}`, answerStream + `data: {"error":{"message":"failed"}}`, start + "data: {bad json}", answerStream + `data: {"type":"content_block_delta","delta":{"text":"late"}}`, "data: [DONE]"} {
		require.Error(t, checkStream(strings.NewReader(stream), false))
	}
	require.NoError(t, checkStream(strings.NewReader(answerStream+"data: [DONE]\n"), false))
	require.Error(t, checkStream(strings.NewReader(answerStream+"data: [DONE]\ndata: [DONE]\n"), false))
	require.Error(t, checkStream(strings.NewReader(start+answerStream), false))
	gemini := `data: {"candidates":[{"content":{"parts":[{"text":"local answer"}]}}]}` + "\n\n"
	require.Error(t, checkStream(strings.NewReader(gemini), true))
	for _, reason := range []string{"SAFETY", "BLOCKLIST", "RECITATION", "UNKNOWN"} {
		stream := gemini + fmt.Sprintf(`data: {"candidates":[{"finishReason":%q}]}`, reason)
		require.Error(t, checkStream(strings.NewReader(stream), true), reason)
	}
	stop := `data: {"candidates":[{"finishReason":"STOP"}]}` + "\n\n"
	require.NoError(t, checkStream(strings.NewReader(gemini+stop), true))
	require.Error(t, checkStream(strings.NewReader(stop+gemini+stop), true))
}
