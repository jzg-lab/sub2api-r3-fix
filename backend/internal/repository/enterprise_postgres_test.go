//go:build unit

package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

// Use an isolated server with CREATEDB. The suite never migrates the supplied database.
func TestEnterprisePostgres(t *testing.T) {
	dsn := os.Getenv("ENTERPRISE_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated ENTERPRISE_TEST_DSN (libpq key/value)")
	}
	ctx := t.Context()
	base, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer base.Close()
	name := fmt.Sprintf("enterprise_test_%d", time.Now().UnixNano())
	_, err = base.Exec("CREATE DATABASE " + name)
	require.NoError(t, err)
	defer func() { _, err := base.Exec("DROP DATABASE " + name); require.NoError(t, err) }()
	db, err := sql.Open("postgres", dsn+" dbname="+name)
	require.NoError(t, err)
	defer db.Close()
	c := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	s := service.NewRedeemService(NewRedeemCodeRepository(c), NewUserRepository(c, db), nil, nil, nil, c, nil, nil)
	exec := func(q string) { t.Helper(); _, err := db.Exec(q); require.NoError(t, err) }
	check := func(q string, want string) {
		t.Helper()
		var got string
		require.NoError(t, db.QueryRow(q).Scan(&got))
		require.Equal(t, want, got)
	}
	prior := fstest.MapFS{}
	files, err := migrations.FS.ReadDir(".")
	require.NoError(t, err)
	for _, file := range files {
		if file.Name() < "312_" {
			data, err := migrations.FS.ReadFile(file.Name())
			require.NoError(t, err)
			prior[file.Name()] = &fstest.MapFile{Data: data}
		}
	}
	require.NoError(t, applyMigrationsFS(ctx, db, prior))
	exec(`INSERT INTO users(id,email,password_hash) VALUES (10,'a@example.org','x'),(11,'b@example.org','x'),(12,'c@example.org','x'),(13,'d@example.org','x'),(14,'e@example.org','x');
 INSERT INTO groups(id,name) VALUES (31,'standard'),(32,'public');
 UPDATE membership_settings SET config=jsonb_set(config,'{levels,0,rate}','5');`)
	exec(`INSERT INTO redeem_codes(code,used_by,used_at,type,value) VALUES('before-upgrade',13,now(),'balance',100)`)
	check("SELECT pending::numeric(20,8) FROM membership_accounts WHERE user_id=13", "5.00000000")
	require.NoError(t, ApplyMigrations(ctx, db))
	require.NoError(t, ApplyMigrations(ctx, db))
	require.NoError(t, applyMigrationsFS(ctx, db, prior))
	check("SELECT enterprise FROM users WHERE id=13", "false")
	exec(`INSERT INTO redeem_codes(code,used_by,used_at,type,value) VALUES('after-upgrade',13,now(),'balance',100)`)
	check("SELECT pending::numeric(20,8) FROM membership_accounts WHERE user_id=13", "10.00000000")
	config := service.EnterpriseSettings{Name: "Acme", BonusRate: 25, APIEnabled: true, GroupIDs: []int64{31}}
	require.NoError(t, s.SaveEnterprise(ctx, 10, config))
	require.Error(t, s.SaveEnterprise(ctx, 10, config))
	require.NoError(t, s.SaveEnterprise(ctx, 11, config))
	exec(`INSERT INTO redeem_codes(code,type,value) VALUES ('credit-test','balance',80),('no-concurrency','concurrency',2)`)
	_, err = s.Redeem(ctx, 11, "credit-test")
	require.NoError(t, err)
	_, err = s.Redeem(ctx, 11, "credit-test")
	require.Error(t, err)
	_, err = s.Redeem(ctx, 11, "no-concurrency")
	require.ErrorIs(t, err, service.ErrEnterpriseBalanceOnly)
	check("SELECT balance FROM users WHERE id=11", "100.00000000")
	check("SELECT bonus FROM enterprise_credits WHERE user_id=11", "20.00000000")
	_, err = s.ClaimDailyCheckin(ctx, 11)
	require.True(t, dbent.IsNotFound(err))
	_, err = s.OpenDailyGiftBox(ctx, 11, "today")
	require.True(t, dbent.IsNotFound(err))
	check("SELECT count(*) FROM membership_events WHERE user_id=11", "0")
	otherKey, err := s.SetEnterpriseToken(ctx, 11, true)
	require.NoError(t, err)
	_, err = s.SetEnterpriseToken(ctx, 11, false)
	require.NoError(t, err)
	_, err = s.EnterpriseTokenOwner(ctx, otherKey)
	require.ErrorIs(t, err, service.ErrInsufficientPerms)
	check("SELECT token_hash IS NULL FROM enterprises WHERE user_id=11", "true")
	_, err = s.SetEnterpriseToken(ctx, 10, true)
	require.NoError(t, err)
	_, err = s.SetEnterpriseToken(ctx, 10, false)
	require.NoError(t, err)
	check("SELECT count(*) FROM enterprises WHERE token_hash IS NOT NULL", "0")
	payment := service.NewPaymentConfigService(c, nil, nil)
	personal := &service.PaymentConfig{RechargeBonusMode: "discount", RechargeBonusTiers: []service.RechargeBonusTier{{MinAmount: 100, BonusPercent: 10}}}
	checkout, err := payment.EnterpriseCheckout(ctx, 10, personal)
	require.NoError(t, err)
	require.Equal(t, []service.RechargeBonusTier{{BonusPercent: 25}}, checkout.RechargeBonusTiers)
	require.Equal(t, "discount", personal.RechargeBonusMode)
	require.Equal(t, "bonus", checkout.RechargeBonusMode)
	_, err = s.AssignMembership(ctx, 10, "bronze", 1)
	require.Error(t, err)
	_, err = s.ClaimMembership(ctx, 10, 1)
	require.Error(t, err)
	a, err := s.EnterpriseAccount(ctx, 10)
	require.NoError(t, err)
	require.Contains(t, string(a), "standard")
	require.NotContains(t, string(a), "public")
	list, err := s.ListEnterprises(ctx, "Acme", 0)
	require.NoError(t, err)
	require.Contains(t, string(list), "b@example.org")
	token, err := s.SetEnterpriseToken(ctx, 10, true)
	require.NoError(t, err)
	owner, err := s.EnterpriseTokenOwner(ctx, token)
	require.NoError(t, err)
	require.EqualValues(t, 10, owner)
	exec("UPDATE users SET status='disabled' WHERE id=10")
	_, err = s.EnterpriseTokenOwner(ctx, token)
	require.ErrorIs(t, err, service.ErrInsufficientPerms)
	exec("UPDATE users SET status='active' WHERE id=10")
	next, err := s.SetEnterpriseToken(ctx, 10, true)
	require.NoError(t, err)
	_, err = s.EnterpriseTokenOwner(ctx, token)
	require.Error(t, err)
	_, err = s.SetEnterpriseToken(ctx, 12, true)
	require.Error(t, err)
	exec(`INSERT INTO redeem_codes(code,used_by,used_at,type,value) VALUES('ent-card',10,now(),'balance',100),
 ('manual',10,now(),'admin_balance',100),('personal',12,now(),'balance',100);
 UPDATE redeem_codes SET used_at=now() WHERE code='ent-card';
 INSERT INTO payment_orders(user_id,recharge_code,paid_at,expires_at,status,amount,pay_amount,bonus_amount)
 VALUES(10,'paid',now(),now(),'RECHARGING',125,10,25);
 INSERT INTO redeem_codes(code,used_by,used_at,type,value) VALUES('paid',10,now(),'balance',125);
 UPDATE users SET balance=balance+125 WHERE id=10;
 UPDATE payment_orders SET completed_at=now(),status='COMPLETED' WHERE recharge_code='paid';
 UPDATE payment_orders SET status='COMPLETED' WHERE recharge_code='paid';`)
	// The card fixture only invokes its bonus trigger. Payment redemption includes the full order credit.
	check("SELECT balance FROM users WHERE id=10", "150.00000000")
	check("SELECT count(*) FROM membership_events WHERE user_id=10", "0")
	check("SELECT pending::numeric(20,8) FROM membership_accounts WHERE user_id=12", "5.00000000")
	require.Error(t, s.SaveEnterprise(ctx, 12, config))
	_, err = db.Exec("INSERT INTO user_group_rate_multipliers(user_id,group_id,rate_multiplier) VALUES(10,31,0.50)")
	require.Error(t, err)
	_, err = db.Exec("INSERT INTO user_subscriptions(user_id,group_id,starts_at,expires_at) VALUES (10,31,now(),now()+interval '1 day')")
	require.ErrorContains(t, err, "cannot receive personal grants")
	exec(`INSERT INTO activity_campaigns(id, starts_at, ends_at, budget, settings) VALUES (1,now(),now()+interval '1 day',1,'{}');
 INSERT INTO activity_members(campaign_id,user_id,state) VALUES (1,14,'pending')`)
	require.ErrorContains(t, s.SaveEnterprise(ctx, 14, config), "ENTERPRISE_HISTORY")
	_, err = db.Exec("INSERT INTO activity_members(campaign_id,user_id,state) VALUES (1,10,'pending')")
	require.ErrorContains(t, err, "cannot receive personal grants")
	exec("INSERT INTO teams(id,owner_user_id,name) VALUES (3,12,'demo')")
	_, err = db.Exec("INSERT INTO team_members(team_id,user_id,role) VALUES (3,10,'member')")
	require.ErrorContains(t, err, "cannot receive personal grants")
	exec("INSERT INTO team_members(team_id,user_id,role) VALUES (3,12,'owner')")
	config.Revision = 1
	for _, invalid := range [][]int64{nil, {31, 31}, {31, 404}} {
		candidate := config
		candidate.GroupIDs = invalid
		require.Error(t, s.SaveEnterprise(ctx, 10, candidate))
	}
	check("SELECT group_id FROM user_allowed_groups WHERE user_id=10", "31")
	config.BonusRate = 50
	config.APIEnabled = false
	require.NoError(t, s.SaveEnterprise(ctx, 10, config))
	require.Error(t, s.SaveEnterprise(ctx, 10, config))
	_, err = s.EnterpriseTokenOwner(ctx, next)
	require.Error(t, err)
	exec(`UPDATE payment_orders SET status='PARTIALLY_REFUNDED',refund_amount=50 WHERE recharge_code='paid'; UPDATE users SET balance=balance-50 WHERE id=10`)
	check("SELECT balance FROM users WHERE id=10", "100.00000000")
	exec(`UPDATE payment_orders SET status='REFUNDED',refund_amount=125 WHERE recharge_code='paid'; UPDATE users SET balance=balance-75 WHERE id=10`)
	check("SELECT balance FROM users WHERE id=10", "25.00000000")
	f := service.EnterpriseFilter{Limit: 100}
	credit, err := s.EnterpriseCredits(ctx, 10, f)
	require.NoError(t, err)
	require.Contains(t, string(credit), "-15.00000000")
	exec(`INSERT INTO api_keys(id,user_id,key,name,group_id,billing_source) VALUES (21,10,'invoice-key-private','prod',31,'balance')`)
	keys, err := s.EnterpriseKeys(ctx, 10, f)
	require.NoError(t, err)
	require.NotContains(t, string(keys), "invoice-key-private")
	k, err := NewAPIKeyRepository(c, db).GetByKeyForAuth(ctx, "invoice-key-private")
	require.NoError(t, err)
	require.True(t, k.User.Enterprise)
	require.True(t, k.User.CanBindGroup(31, false))
	require.False(t, k.User.CanBindGroup(32, false))
	billing := NewUsageBillingRepository(c, db)
	group := int64(31)
	cmd := func(id string) *service.UsageBillingCommand {
		return &service.UsageBillingCommand{RequestID: id, APIKeyID: 21, UserID: 10, BalanceCost: 1.234567891,
			EnterpriseUsage: &service.UsageLog{EnterpriseRefs: &service.EnterpriseRefs{Order: id, User: "client1", Project: "agent2"}, GroupID: &group, Model: "private-model", RequestedModel: "public-model", InputTokens: 5, OutputTokens: 2, CreatedAt: time.Now()}}
	}
	result, err := billing.Apply(ctx, cmd("a"))
	require.NoError(t, err)
	require.True(t, result.Applied)
	_, err = billing.ApplyBatch(ctx, []*service.UsageBillingCommand{cmd("b"), cmd("a"), cmd("c")})
	require.NoError(t, err)
	check("SELECT balance FROM users WHERE id=10", "21.29629633")
	check("SELECT sum(cost) FROM enterprise_usage WHERE user_id=10", "3.70370367")
	exec("ALTER TABLE enterprise_usage ADD CONSTRAINT test_fail_receipt CHECK(cost=0) NOT VALID")
	_, err = billing.Apply(ctx, cmd("rollback"))
	require.Error(t, err)
	check("SELECT balance FROM users WHERE id=10", "21.29629633")
	page, err := s.EnterpriseUsage(ctx, 11, f, false)
	require.NoError(t, err)
	require.JSONEq(t, `{"items":[],"next_cursor":"0"}`, string(page))
	f.Order = "b"
	filtered, err := s.EnterpriseUsage(ctx, 10, f, true)
	require.NoError(t, err)
	require.Contains(t, string(filtered), "1.23456789")
	f.Order = ""
	summary, err := s.EnterpriseUsage(ctx, 10, f, true)
	require.NoError(t, err)
	require.Contains(t, string(summary), "3.70370367")
	f.Limit = 2
	var data struct {
		Items  []map[string]any `json:"items"`
		Cursor int64            `json:"next_cursor,string"`
	}
	page, err = s.EnterpriseUsage(ctx, 10, f, false)
	require.NoError(t, err)
	require.NotContains(t, string(page), "private-model")
	require.NoError(t, json.Unmarshal(page, &data))
	require.Len(t, data.Items, 2)
	f.After = data.Cursor
	page, err = s.EnterpriseUsage(ctx, 10, f, false)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(page, &data))
	require.Len(t, data.Items, 1)
	exec("ALTER TABLE enterprise_usage DROP CONSTRAINT test_fail_receipt")
	t.Run("image capture", func(t *testing.T) {
		id, err := service.NewBatchImageID()
		require.NoError(t, err)
		key, amount := int64(21), 3.0
		snapshot := &service.BatchImageBillingSnapshot{Enterprise: true, GroupID: group, Refs: &service.EnterpriseRefs{Order: "batch-1"}}
		job, err := NewBatchImageRepository(db).CreateBatchImageJob(ctx, service.CreateBatchImageJobParams{
			BatchID: id, UserID: 10, APIKeyID: &key, Provider: service.BatchImageProviderGeminiAPI,
			Model: "gemini-2.5-flash-image", ItemCount: 1, HoldAmount: &amount, BillingSnapshot: snapshot,
		})
		require.NoError(t, err)
		require.Equal(t, snapshot, job.BillingSnapshot)
		hold := &service.BatchImageBalanceHoldCommand{BatchID: id, RequestID: service.BatchImageHoldRequestID(id), UserID: 10, APIKeyID: key, HoldAmount: amount}
		_, err = billing.ReserveBatchImageBalance(ctx, hold)
		require.NoError(t, err)
		check("SELECT balance FROM users WHERE id=10", "18.29629633")
		acct, err := s.EnterpriseAccount(ctx, 10)
		require.NoError(t, err)
		require.Contains(t, string(acct), "3.00000000")
		capture := &service.BatchImageBalanceHoldCommand{BatchID: id, RequestID: service.BatchImageCaptureRequestID(id), UserID: 10, APIKeyID: key, HoldAmount: amount, ActualAmount: 2,
			EnterpriseUsage: &service.UsageLog{GroupID: &group, EnterpriseRefs: snapshot.Refs, Model: job.Model, ImageCount: 1, CreatedAt: job.CreatedAt}}
		for _, applied := range []bool{true, false} {
			result, err := billing.CaptureBatchImageBalance(ctx, capture)
			require.NoError(t, err)
			require.Equal(t, applied, result.Applied)
		}
		check("SELECT balance FROM users WHERE id=10", "19.29629633")
		check("SELECT cost FROM enterprise_usage WHERE detail->>'external_order_id'='batch-1'", "2.00000000")
	})
	t.Run("same client concurrent retries", func(t *testing.T) {
		const n = 12
		results := make(chan error, n*2)
		for i := 0; i < n*2; i++ {
			go func() {
				charge := cmd(fmt.Sprintf("retry-%d", i%n))
				charge.BalanceCost = 0.01
				_, err := billing.Apply(ctx, charge)
				results <- err
			}()
		}
		for range n * 2 {
			require.NoError(t, <-results)
		}
		check("SELECT balance FROM users WHERE id=10", "19.17629633")
		check("SELECT count(*) FROM enterprise_usage WHERE detail->>'external_order_id' LIKE 'retry-%'", "12")
	})
}
