//go:build e2e

package integration

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (app *application) paymentFlow(t *testing.T) {
	user := app.createCustomer(t, "payer@example.com", 0)
	before := app.balance(t, user)
	var refunds atomic.Int64
	var paid, allowRefund atomic.Bool
	cashier := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api.php", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("act") {
		case "order":
			if !paid.Load() {
				fmt.Fprint(w, `{"code":1,"status":0}`)
				return
			}
			fmt.Fprintf(w, `{"code":1,"pid":1001,"out_trade_no":%q,"trade_no":"test001","money":"10.00","status":1}`, r.FormValue("out_trade_no"))
		case "refund":
			refunds.Add(1)
			assert.Equal(t, "10.00", r.FormValue("money"))
			assert.NotEmpty(t, r.FormValue("out_trade_no"))
			if !allowRefund.Load() {
				fmt.Fprint(w, `{"code":-1,"msg":"refund rejected"}`)
				return
			}
			fmt.Fprint(w, `{"code":1,"msg":"ok"}`)
		default:
			t.Errorf("unexpected payment operation: %s", r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer cashier.Close()
	const callback = "/api/v1/payment/webhook/easypay"
	app.apiStatus(t, "POST", "/admin/payment/providers", app.admin, map[string]any{
		"name": "test cashier", "provider_key": "easypay", "supported_types": []string{"alipay"},
		"payment_mode": "popup", "enabled": true, "refund_enabled": true,
		"config": map[string]string{"pid": "1001", "pkey": "test-only", "apiBase": cashier.URL,
			"notifyUrl": app.url + callback, "returnUrl": app.url + "/payment/result"},
	}, http.StatusCreated)
	app.api(t, "PUT", "/admin/payment/config", app.admin, map[string]any{
		"enabled": true, "enabled_payment_types": []string{"alipay"}, "min_amount": 1, "balance_recharge_multiplier": 1,
	})
	order := app.api(t, "POST", "/payment/orders", user.token, map[string]any{"amount": 10, "payment_type": "alipay", "order_type": "balance"})
	id, ref := order.Get("order_id").String(), order.Get("out_trade_no").String()
	require.Positive(t, order.Get("order_id").Int())
	require.NotEmpty(t, ref)
	payURL, err := url.Parse(order.Get("pay_url").String())
	require.NoError(t, err)
	require.Equal(t, cashier.URL+"/submit.php", payURL.Scheme+"://"+payURL.Host+payURL.Path)
	require.Equal(t, ref, payURL.Query().Get("out_trade_no"))
	require.Equal(t, "10.00", payURL.Query().Get("money"))
	orderPath := "/payment/orders/" + id
	check := func(status string, balance float64) {
		t.Helper()
		result := app.api(t, "GET", orderPath, user.token, nil)
		require.Equal(t, status, result.Get("status").String())
		require.Equal(t, user.id, result.Get("user_id").Int())
		require.Equal(t, balance, app.balance(t, user))
	}
	check("PENDING", before)
	// EasyPay's test merchant uses the provider's legacy signature format.
	notice := func(money string) string {
		values := url.Values{"pid": {"1001"}, "out_trade_no": {ref}, "trade_no": {"test001"}, "money": {money}, "trade_status": {"TRADE_SUCCESS"}}
		values.Set("sign", fmt.Sprintf("%x", md5.Sum([]byte(values.Encode()+"test-only"))))
		return callback + "?" + values.Encode()
	}
	notify := notice("10.00")
	app.request(t, "GET", notify, "", nil, http.StatusBadGateway)
	check("PENDING", before)
	paid.Store(true)
	app.request(t, "GET", notice("9.00"), "", nil, http.StatusBadGateway)
	check("PENDING", before)

	_, err = app.db.ExecContext(t.Context(), "UPDATE payment_orders SET status='EXPIRED', expires_at=now()-interval '90 days' WHERE id=$1", id)
	require.NoError(t, err)
	check("EXPIRED", before)
	// Hold the credit until a second callback sees a live fulfillment lease.
	tx, err := app.db.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(t.Context(), "SELECT id FROM users WHERE id=$1 FOR UPDATE", user.id)
	require.NoError(t, err)
	first := make(chan error, 1)
	go func() {
		res, err := app.client.Get(app.url + notify)
		if err == nil {
			defer func() { _ = res.Body.Close() }()
			var body []byte
			body, err = io.ReadAll(res.Body)
			if err == nil && (res.StatusCode != http.StatusOK || string(body) != "success") {
				err = fmt.Errorf("first notification: HTTP %d %s", res.StatusCode, body)
			}
		}
		first <- err
	}()
	require.Eventually(t, func() bool {
		var status string
		return app.db.QueryRowContext(t.Context(), "SELECT status FROM payment_orders WHERE id=$1", id).Scan(&status) == nil && status == "RECHARGING"
	}, 5*time.Second, 20*time.Millisecond)
	require.Equal(t, "handle failed", string(app.request(t, "GET", notify, "", nil, http.StatusInternalServerError)))
	require.NoError(t, tx.Rollback())
	require.NoError(t, <-first)
	require.Equal(t, "success", string(app.request(t, "GET", notify, "", nil, http.StatusOK)))
	check("COMPLETED", before+10)

	refund := map[string]any{"amount": 10, "reason": "test refund", "deduct_balance": true}
	path := "/admin" + orderPath + "/refund"
	app.request(t, "POST", "/api/v1"+path, user.token, refund, 403)
	require.Zero(t, refunds.Load())
	failed := app.api(t, "POST", path, app.admin, refund)
	require.Equal(t, "false", failed.Get("success").Raw)
	require.Equal(t, "false", failed.Get("pending").Raw)
	require.Contains(t, failed.Get("warning").String(), "rolled back")
	require.EqualValues(t, 1, refunds.Load())
	check("COMPLETED", before+10)
	allowRefund.Store(true)
	result := app.api(t, "POST", path, app.admin, refund)
	require.True(t, result.Get("success").Bool())
	require.Equal(t, "false", result.Get("pending").Raw)
	require.Equal(t, 10.0, result.Get("balance_deducted").Float())
	check("REFUNDED", before)
	app.request(t, "POST", "/api/v1"+path, app.admin, refund, 400)
	require.Equal(t, "success", string(app.request(t, "GET", notify, "", nil, 200)))
	check("REFUNDED", before)
	require.EqualValues(t, 2, refunds.Load())
	for _, action := range []string{"ORDER_RECOVERED", "ORDER_PAID", "RECHARGE_SUCCESS", "REFUND_GATEWAY_FAILED", "REFUND_SUCCESS"} {
		var count int
		err := app.db.QueryRowContext(t.Context(), "SELECT count(*) FROM payment_audit_logs WHERE order_id=$1 AND action=$2", id, action).Scan(&count)
		require.NoError(t, err)
		require.Equal(t, 1, count, action)
	}
}
