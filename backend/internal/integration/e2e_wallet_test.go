//go:build e2e

package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Create a verified newcomer and a real grant without external mail or CAPTCHA.
func (app *application) activityCustomer(t *testing.T, group int64) (customer, int64) {
	t.Helper()
	ctx := t.Context()
	cfg := &config.Config{}
	cfg.JWT.Secret = uuid.NewString()
	activities := service.NewActivityService(app.db, cfg)
	inviter := app.api(t, "GET", "/user/profile", app.admin, nil).Get("id").Int()
	_, err := app.db.ExecContext(ctx, "INSERT INTO membership_accounts(user_id,total) VALUES($1,1)", inviter)
	require.NoError(t, err)
	c := service.ActivityTemplate()
	c.GroupID = group
	c.StartsAt, c.EndsAt = time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour)
	draft, err := activities.Change(ctx, inviter, 0, service.ActivityChange{Action: "save", Config: c})
	require.NoError(t, err)
	_, err = activities.Change(ctx, inviter, draft.ID, service.ActivityChange{Action: "publish", Revision: draft.Revision, Config: c})
	require.NoError(t, err)
	require.NoError(t, activities.Join(ctx, draft.ID, inviter, service.ActivityClient{IP: "192.0.2.1", Device: "inviter"}))
	p, err := activities.Progress(ctx, draft.ID, inviter)
	require.NoError(t, err)
	user := app.register(t, "test-"+uuid.NewString()+"@qq.com")
	client := service.ActivityClient{IP: "192.0.2.2", Device: "newcomer"}
	require.NoError(t, activities.RecordSignup(ctx, service.ActivitySignup{CampaignID: draft.ID, Code: p.Code, Client: client}, user.id, true))
	require.NoError(t, activities.Unlock(ctx, draft.ID, user.id, client, true))
	return user, draft.ID
}

func (app *application) walletFlow(t *testing.T) {
	group := app.group(t, "wallet", "anthropic")
	var calls atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		answer(t, w, r)
	}))
	defer upstream.Close()
	app.account(t, group, "anthropic", "wallet", 1, upstream.URL)
	user, campaign := app.activityCustomer(t, group)
	app.api(t, "POST", fmt.Sprintf("/admin/users/%d/balance", user.id), app.admin, map[string]any{"operation": "set", "balance": 20})
	plan := app.group(t, "plan", "subscription")
	sub := app.api(t, "POST", "/admin/subscriptions/assign", app.admin, map[string]any{"group_id": plan, "user_id": user.id, "validity_days": 30}).Get("id").Int()
	require.Positive(t, sub)
	team := app.api(t, "POST", "/teams", user.token, map[string]string{"name": "test team"}).Get("id").Int()
	require.Positive(t, team)
	teamPath := fmt.Sprintf("/teams/%d", team)
	deposit := map[string]any{"password": user.password, "amount": 5, "ref_id": uuid.NewString(), "action": "deposit"}
	for range 2 {
		app.api(t, "POST", teamPath+"/wallet", user.token, deposit)
	}
	teamKey := app.api(t, "POST", teamPath+"/keys", user.token, map[string]any{
		"name": "team", "action": "create", "password": user.password, "status": "active", "group_ids": []int64{group},
	}).Get("key").String()
	keyID := app.api(t, "POST", fmt.Sprintf("/activities/%d/keys", campaign), user.token, nil).Get("id").String()
	activity := app.api(t, "GET", "/keys/"+keyID, user.token, nil)
	require.Equal(t, "activity", activity.Get("billing_source").String())
	balanceKey := app.api(t, "POST", "/keys", user.token, map[string]any{"name": "balance", "group_id": group, "billing_source": "balance"}).Get("key").String()
	subKey := app.api(t, "POST", "/keys", user.token, map[string]any{"name": "plan", "group_id": group, "billing_source": "subscription", "billing_subscription_id": sub}).Get("key").String()

	check := func(count int, personal, subscription, wallet float64, tokens int64) {
		t.Helper()
		require.EventuallyWithT(t, func(c *assert.CollectT) {
			var requests int
			var balance, used, teamBalance float64
			var debited int64
			err := app.db.QueryRowContext(t.Context(), `SELECT u.balance,s.daily_usage_usd,t.balance,
				(SELECT sum(used) FROM activity_grants WHERE user_id=u.id AND campaign_id=$4),
				(SELECT count(*) FROM usage_logs WHERE user_id=u.id)
				FROM users u JOIN user_subscriptions s ON s.user_id=u.id JOIN teams t ON t.owner_user_id=u.id
				WHERE u.id=$1 AND s.id=$2 AND t.id=$3`, user.id, sub, team, campaign).Scan(&balance, &used, &teamBalance, &debited, &requests)
			assert.NoError(c, err)
			assert.Equal(c, count, requests)
			assert.InDelta(c, personal, balance, 1e-8, "personal")
			assert.InDelta(c, subscription, used, 1e-8, "subscription")
			assert.InDelta(c, wallet, teamBalance, 1e-8, "team")
			assert.Equal(c, tokens, debited, "activity")
		}, 8*time.Second, 100*time.Millisecond)
	}
	check(0, 15, 0, 5, 0)
	app.invoke(t, balanceKey)
	check(1, 14.994, 0, 5, 0)
	app.invoke(t, subKey)
	check(2, 14.994, 0.006, 5, 0)
	app.invoke(t, activity.Get("key").String())
	check(3, 14.994, 0.006, 5, 2400)
	app.invoke(t, teamKey)
	check(4, 14.994, 0.006, 4.994, 2400)

	// All four keys have been used already. A cached authorization must not
	// bypass a later revocation or silently charge the personal wallet.
	denied := func(secret, code string) {
		t.Helper()
		body := app.request(t, "POST", "/v1/messages", secret, message(), http.StatusForbidden)
		require.Equal(t, code, gjson.GetBytes(body, "code").String(), "%s", body)
		require.EqualValues(t, 4, calls.Load())
	}
	app.api(t, "POST", fmt.Sprintf("/admin/subscriptions/%d/revoke", sub), app.admin, nil)
	denied(subKey, "SUBSCRIPTION_NOT_FOUND")
	var grant int64
	require.NoError(t, app.db.QueryRowContext(t.Context(), "SELECT id FROM activity_grants WHERE campaign_id=$1 AND user_id=$2 AND state='active'", campaign, user.id).Scan(&grant))
	app.api(t, "POST", fmt.Sprintf("/admin/activities/%d/reviews", campaign), app.admin, map[string]any{
		"user_id": user.id, "grant_id": grant, "decision": "freeze", "reason": "test freeze",
	})
	denied(activity.Get("key").String(), "ACTIVITY_ALLOWANCE_UNAVAILABLE")
	check(4, 14.994, 0.006, 4.994, 2400)
	app.api(t, "POST", teamPath+"/wallet", user.token, map[string]any{
		"password": user.password, "amount": 4.994, "ref_id": uuid.NewString(), "action": "withdraw",
	})
	denied(teamKey, "TEAM_UNAVAILABLE")
	check(4, 19.988, 0.006, 0, 2400)
	app.invoke(t, balanceKey)
	check(5, 19.982, 0.006, 0, 2400)
}

func (app *application) adminWriteFlow(t *testing.T) {
	user := app.createCustomer(t, "adjust@example.com", 5)
	post := func(path, key string, payload any) gjson.Result {
		t.Helper()
		body := app.request(t, "POST", "/api/v1/admin/"+path, app.admin, payload, 200, key)
		data, err := apiData(body)
		require.NoError(t, err)
		return data
	}
	repeat := func(path, key string, payload any) {
		t.Helper()
		first := post(path, key, payload)
		require.JSONEq(t, first.Raw, post(path, key, payload).Raw)
	}
	balancePath := fmt.Sprintf("users/%d/balance", user.id)
	key := uuid.NewString()
	repeat(balancePath, key, map[string]any{"balance": 2.25, "operation": "add", "notes": "adjustment"})
	require.Equal(t, 7.25, app.balance(t, user))
	conflict := app.request(t, "POST", "/api/v1/admin/"+balancePath, app.admin, map[string]any{"balance": 3, "operation": "add"}, 409, key)
	require.Equal(t, "IDEMPOTENCY_KEY_CONFLICT", gjson.GetBytes(conflict, "reason").String())
	repeat(balancePath, uuid.NewString(), map[string]any{"balance": 1, "operation": "subtract"})
	require.Equal(t, 6.25, app.balance(t, user))

	generate := map[string]any{"type": "balance", "count": 2, "value": 3.75, "expires_in_days": 7}
	batchKey := uuid.NewString()
	codes := post("redeem-codes/generate", batchKey, generate)
	retry := post("redeem-codes/generate", batchKey, generate)
	require.Len(t, codes.Array(), 2)
	require.Len(t, retry.Array(), 2)
	for i, code := range codes.Array() {
		require.Positive(t, code.Get("id").Int())
		require.False(t, code.Get("created_at").Time().IsZero())
		require.Equal(t, code.Get("id").Int(), retry.Array()[i].Get("id").Int())
		require.Equal(t, "***", retry.Array()[i].Get("code").String())
	}
	require.NotEmpty(t, codes.Get("0.code").String())
	require.NotEqual(t, codes.Get("0.code").String(), codes.Get("1.code").String())
	var count int
	require.NoError(t, app.db.QueryRowContext(t.Context(), "SELECT count(*) FROM redeem_codes WHERE type='balance' AND value=3.75").Scan(&count))
	require.Equal(t, 2, count)
	payload := map[string]any{"code": codes.Get("0.code").String()}
	app.api(t, "POST", "/redeem", user.token, payload)
	used := app.request(t, "POST", "/api/v1/redeem", user.token, payload, 409)
	require.Equal(t, "REDEEM_CODE_USED", gjson.GetBytes(used, "reason").String())
	require.Equal(t, 10.0, app.balance(t, user))
	history := app.api(t, "GET", "/redeem/history?page=1&page_size=2", user.token, nil)
	require.EqualValues(t, 3, history.Get("total").Int())
	require.Len(t, history.Get("items").Array(), 2)

	plan := app.group(t, "adjustment plan", "subscription")
	sub := app.api(t, "POST", "/admin/subscriptions/assign", app.admin, map[string]any{"group_id": plan, "user_id": user.id, "validity_days": 30})
	path := fmt.Sprintf("subscriptions/%d", sub.Get("id").Int())
	before := sub.Get("expires_at").Time()
	require.False(t, before.IsZero())
	for _, days := range []int{15, -2} {
		repeat(path+"/extend", uuid.NewString(), map[string]any{"days": days})
		after := app.api(t, "GET", "/admin/"+path, app.admin, nil).Get("expires_at").Time()
		require.True(t, before.AddDate(0, 0, days).Equal(after), "before=%v days=%d after=%v", before, days, after)
		before = after
	}

	// Force the second insert to fail. No redeemable code may survive a failed batch.
	_, err := app.db.ExecContext(t.Context(), "CREATE UNIQUE INDEX fail_second_code ON redeem_codes(value) WHERE type='balance' AND value=4.75")
	require.NoError(t, err)
	generate["value"] = 4.75
	app.request(t, "POST", "/api/v1/admin/redeem-codes/generate", app.admin, generate, 500, uuid.NewString())
	require.NoError(t, app.db.QueryRowContext(t.Context(), "SELECT count(*) FROM redeem_codes WHERE type='balance' AND value=4.75").Scan(&count))
	require.Zero(t, count)
}
