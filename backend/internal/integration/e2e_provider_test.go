//go:build e2e

package integration

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func (app *application) imageRetryHistory(t *testing.T) {
	user := app.createCustomer(t, "image-retries@example.com", 1)
	group := app.group(t, "batch images", "gemini")
	createKey := func(name string) gjson.Result {
		return app.api(t, "POST", "/keys", user.token, map[string]any{"name": name, "group_id": group, "billing_source": "balance"})
	}
	key, other := createKey("images"), createKey("unrelated")
	_, err := app.db.ExecContext(t.Context(), `
		INSERT INTO batch_image_jobs
			(batch_id, parent_batch_id, user_id, api_key_id, provider, model, status, item_count, user_deleted_at)
		VALUES ('original', NULL, $1, $2, 'gemini_api', 'image', 'completed', 2, NULL),
		       ('first', 'original', $1, $2, 'gemini_api', 'image', 'completed', 2, NULL),
		       ('second', 'original', $1, $2, 'gemini_api', 'image', 'completed', 1, NULL),
		       ('hidden', 'original', $1, $2, 'gemini_api', 'image', 'completed', 1, NOW()),
		       ('unrelated', 'elsewhere', $1, $2, 'gemini_api', 'image', 'completed', 1, NULL)`,
		user.id, key.Get("id").Int())
	require.NoError(t, err)
	list := func(k gjson.Result, cursor string) gjson.Result {
		data := app.request(t, "GET", "/v1/images/batches?parent_batch_id=original&limit=1&cursor="+cursor, k.Get("key").String(), nil, 200)
		return gjson.ParseBytes(data)
	}
	first, second := list(key, "0"), list(key, "1")
	require.Equal(t, "second", first.Get("data.0.id").String())
	require.True(t, first.Get("has_more").Bool())
	require.Equal(t, "first", second.Get("data.0.id").String())
	require.Equal(t, "false", second.Get("has_more").Raw)
	require.Equal(t, "[]", list(other, "0").Get("data").Raw)
	require.Equal(t, 1.0, app.balance(t, user))
}

func (app *application) providerFlow(t *testing.T) {
	for _, tc := range []struct {
		name, platform, model, path, header, credential string
		input                                           map[string]any
		output, textPath                                string
		cost                                            float64
	}{
		{
			"responses", "openai", "gpt-4.1", "/v1/responses", "Authorization", "Bearer test-openai",
			map[string]any{"model": "gpt-4.1", "input": "hello", "stream": false},
			`{"id":"resp_demo","object":"response","status":"completed","model":"gpt-4.1","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"local answer"}]}],"usage":{"input_tokens":1000,"output_tokens":200,"total_tokens":1200}}`,
			"output.0.content.0.text", 0.0036,
		},
		{
			"chat-only", "openai", "gpt-4.1", "/v1/responses", "Authorization", "Bearer test-openai",
			map[string]any{"model": "gpt-4.1", "input": "hello", "stream": false},
			`{"id":"chatcmpl_demo","object":"chat.completion","model":"gpt-4.1","choices":[{"index":0,"message":{"role":"assistant","content":"local answer"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1000,"completion_tokens":200,"total_tokens":1200}}`,
			"output.0.content.0.text", 0.0036,
		},
		{
			"gemini", "gemini", "gemini-2.5-flash", "/v1beta/models/gemini-2.5-flash:generateContent", "x-goog-api-key", "test-gemini",
			map[string]any{"contents": []any{map[string]any{"role": "user", "parts": []map[string]string{{"text": "hello"}}}}},
			`{"candidates":[{"content":{"role":"model","parts":[{"text":"local answer"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":1000,"candidatesTokenCount":200,"totalTokenCount":1200}}`,
			"candidates.0.content.parts.0.text", 0.0008,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chatOnly := tc.name == "chat-only"
			user := app.createCustomer(t, tc.name+"@example.com", 1)
			group := app.group(t, tc.name, tc.platform)
			var calls atomic.Int64
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.credential, r.Header.Get(tc.header))
				body, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				w.Header().Set("Content-Type", "application/json")
				if tc.platform == "openai" && gjson.GetBytes(body, "tools.0.name").String() == "probe_ping" {
					assert.Equal(t, "/v1/responses", r.URL.Path)
					if chatOnly {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					fmt.Fprint(w, `{"output":[{"type":"function_call","name":"probe_ping","arguments":"{}"}]}`)
					return
				}
				if chatOnly {
					assert.Equal(t, "/v1/chat/completions", r.URL.Path)
				} else {
					assert.Equal(t, tc.path, r.URL.Path)
				}
				calls.Add(1)
				assert.Contains(t, string(body), "hello")
				fmt.Fprint(w, tc.output)
			}))
			defer upstream.Close()
			account := app.account(t, group, tc.platform, tc.platform, 1, upstream.URL)
			if tc.platform == "openai" {
				require.Eventually(t, func() bool {
					var supported bool
					return app.db.QueryRowContext(t.Context(), "SELECT extra->>'openai_responses_supported' FROM accounts WHERE id=$1", account).Scan(&supported) == nil && supported == !chatOnly
				}, 5*time.Second, 50*time.Millisecond, "the new account must record the correct Responses capability")
			}
			key := app.api(t, "POST", "/keys", user.token, map[string]any{"name": tc.platform, "group_id": group, "billing_source": "balance"})
			body := app.request(t, "POST", tc.path, key.Get("key").String(), tc.input, 200)
			require.Equal(t, "local answer", gjson.GetBytes(body, tc.textPath).String())
			require.EqualValues(t, 1, calls.Load())
			require.Eventually(t, func() bool {
				var count int
				return app.db.QueryRowContext(t.Context(), "SELECT count(*) FROM usage_logs WHERE user_id=$1", user.id).Scan(&count) == nil && count == 1
			}, 10*time.Second, 100*time.Millisecond)
			record := app.api(t, "GET", "/usage?api_key_id="+key.Get("id").String(), user.token, nil)
			require.EqualValues(t, 1, record.Get("total").Int())
			row := record.Get("items.0")
			require.Equal(t, account, row.Get("account_id").Int())
			require.Equal(t, tc.model, row.Get("model").String())
			require.EqualValues(t, 1000, row.Get("input_tokens").Int())
			require.EqualValues(t, 200, row.Get("output_tokens").Int())
			require.InDelta(t, tc.cost, row.Get("actual_cost").Float(), 1e-8)
			require.InDelta(t, 1-tc.cost, app.balance(t, user), 1e-8)
		})
	}
}
