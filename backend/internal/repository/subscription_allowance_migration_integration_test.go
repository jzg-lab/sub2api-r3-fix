//go:build integration

package repository

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestPlatformSubscriptionAllowanceMigration(t *testing.T) {
	tx := testTx(t)
	exec := func(query string) {
		t.Helper()
		_, err := tx.ExecContext(t.Context(), query)
		require.NoError(t, err)
	}
	// Recreate the state directly before 287 inside a rolled-back transaction.
	exec(`DROP TRIGGER keep_batch_quota_identity ON batch_image_jobs; DROP FUNCTION keep_batch_quota_identity();
 DROP TRIGGER reject_retired_checkout_route ON payment_orders; DROP FUNCTION reject_retired_checkout_route();
		DROP TRIGGER grant_paid_subscription_route ON payment_audit_logs;
		DROP FUNCTION grant_paid_subscription_route();
		ALTER TABLE groups DROP CONSTRAINT groups_subscription_requires_allowance;
		ALTER TABLE user_subscriptions DROP COLUMN legacy_route_group_id;
		ALTER TABLE payment_orders DROP COLUMN legacy_route_group_id;
		INSERT INTO groups(id,name,platform,subscription_type,is_exclusive,rate_multiplier,daily_limit_usd,weekly_limit_usd,monthly_limit_usd)
		VALUES (-201,'Original','anthropic','subscription',true,3,10,50,100),
		       (-202,'Second','openai','subscription',true,1,5,NULL,NULL);
		INSERT INTO users(id,email,password_hash,balance) VALUES(-200,'migration@example.invalid','test',25);
		INSERT INTO user_subscriptions(id,user_id,group_id,starts_at,expires_at,daily_window_start,weekly_window_start,monthly_window_start,daily_usage_usd,weekly_usage_usd,monthly_usage_usd)
		VALUES(-201,-200,-201,now()-interval '4 days',now()+interval '10 days',now(),now()-interval '2 days',now()-interval '4 days',3,20,45),
		      (-202,-200,-202,now()-interval '3 days',now()-interval '1 day',NULL,NULL,NULL,0,0,0);
		CREATE TEMP TABLE original_subs ON COMMIT DROP AS SELECT id,to_jsonb(s)-'group_id' AS fields FROM user_subscriptions s WHERE user_id=-200;
		INSERT INTO api_keys(user_id,key,name,group_id,billing_source) VALUES(-200,'migration-test','migration',-201,'subscription');
		INSERT INTO subscription_plans(name,group_id,price) VALUES('Migration plan',-201,25);
		INSERT INTO payment_orders(user_id,amount,pay_amount,expires_at,subscription_group_id) VALUES(-200,25,25,now(),-201);
		INSERT INTO users(id,email,password_hash) VALUES(-203,'first-purchase@example.invalid','test');
		INSERT INTO payment_orders(id,user_id,amount,pay_amount,expires_at,subscription_group_id,order_type,status,paid_at)
		VALUES(-203,-203,25,25,now(),-202,'subscription','PAID',now()),
		      (-204,-203,25,25,now(),-201,'subscription','PENDING',NULL);
		INSERT INTO redeem_codes(code,type,value,group_id) VALUES('migration','subscription',0,-201);
		INSERT INTO settings(key,value) VALUES ('auth_source_default_email_subscriptions','[{"group_id":-201,"validity_days":7},{"group_id":-202,"validity_days":3}]')
			ON CONFLICT (key) DO UPDATE SET value=excluded.value;
		INSERT INTO announcements(id,title,content,targeting) VALUES(-201,'test','test','{"any_of":[{"all_of":[{"type":"subscription","group_ids":[-202,-201]}]}]}');
		INSERT INTO batch_image_jobs(batch_id,user_id,provider,model,item_count,billing_snapshot)
		VALUES('migration',-200,'gemini_api','test',1,'{"subscription_id":-201,"quota_group_id":-201,"group_id":-201}')`)
	apply := func(name string) {
		t.Helper()
		migration, err := migrations.FS.ReadFile(name)
		require.NoError(t, err)
		exec(string(migration))
	}
	apply("287_capture_paid_subscription_routes.sql")
	exec(`DELETE FROM schema_migrations WHERE filename='287_migrate_platform_subscription_allowances.sql'`)
	apply("287_legacy_checkout_routes.sql")
	apply("287_migrate_platform_subscription_allowances.sql")
	var routeID int64
	require.NoError(t, tx.QueryRowContext(t.Context(), "SELECT legacy_route_group_id FROM payment_orders WHERE id=-203").Scan(&routeID))
	require.EqualValues(t, -202, routeID)

	// Replay the upgrade from a build that had already run 287 without capture.
	exec(`INSERT INTO schema_migrations(filename,checksum) VALUES('287_migrate_platform_subscription_allowances.sql','test');
		UPDATE payment_orders SET legacy_route_group_id=NULL WHERE id=-203;
		INSERT INTO user_subscriptions(user_id,group_id,starts_at,expires_at,notes,daily_usage_usd)
		SELECT user_id,subscription_group_id,now(),now()+interval '7 days','payment order -203',4 FROM payment_orders WHERE id=-203;
		UPDATE payment_orders SET status='COMPLETED',completed_at=now() WHERE id=-203`)
	apply("288_restore_paid_subscription_routes.sql")
	for _, query := range []string{
		`SELECT o.legacy_route_group_id=-202 AND s.legacy_route_group_id=-202 AND s.daily_usage_usd=4
			FROM payment_orders o JOIN user_subscriptions s ON s.user_id=o.user_id AND s.group_id=o.subscription_group_id WHERE o.id=-203`,
		`SELECT legacy_route_group_id=-201 FROM payment_orders WHERE id=-204`,
		`SELECT bool_and(o.fields = to_jsonb(s)-'group_id'-'legacy_route_group_id' AND s.legacy_route_group_id=o.id AND g.platform='subscription')
			FROM original_subs o JOIN user_subscriptions s USING(id) JOIN groups g ON g.id=s.group_id`,
		`SELECT s.group_id <> t.group_id AND g.daily_limit_usd=10 AND g.weekly_limit_usd=50 AND g.monthly_limit_usd=100
			FROM user_subscriptions s JOIN groups g ON g.id=s.group_id CROSS JOIN user_subscriptions t WHERE s.id=-201 AND t.id=-202`,
		`SELECT g.subscription_type='legacy_route' AND g.is_exclusive AND g.rate_multiplier=3 AND g.platform='anthropic' AND g.daily_limit_usd IS NULL
			AND k.billing_source='subscription' AND u.balance=25 FROM groups g JOIN api_keys k ON k.group_id=g.id JOIN users u ON u.id=k.user_id WHERE g.id=-201 AND u.id=-200`,
		`SELECT s.group_id=p.group_id AND s.group_id=o.subscription_group_id AND s.group_id=r.group_id AND
			j.billing_snapshot=jsonb_build_object('subscription_id',s.id,'quota_group_id',s.group_id,'group_id',s.legacy_route_group_id,'original_quota_group_id',s.legacy_route_group_id)
			FROM user_subscriptions s,subscription_plans p,payment_orders o,redeem_codes r,batch_image_jobs j
			WHERE s.id=-201 AND p.name='Migration plan' AND o.user_id=-200 AND r.code='migration' AND j.batch_id='migration'`,
		`SELECT d.value::jsonb=jsonb_build_array(jsonb_build_object('group_id',s.group_id,'validity_days',7),jsonb_build_object('group_id',t.group_id,'validity_days',3))
			AND a.targeting#>'{any_of,0,all_of,0,group_ids}'=jsonb_build_array(t.group_id,s.group_id)
			FROM settings d,announcements a,user_subscriptions s,user_subscriptions t
			WHERE d.key='auth_source_default_email_subscriptions' AND a.id=-201 AND s.id=-201 AND t.id=-202`,
	} {
		var matches bool
		require.NoError(t, tx.QueryRowContext(t.Context(), query).Scan(&matches))
		require.True(t, matches, query)
	}
	// The accounting key moves while retries retain the pre-migration receipt.
	var snapshotJSON []byte
	require.NoError(t, tx.QueryRowContext(t.Context(), `SELECT billing_snapshot FROM batch_image_jobs WHERE batch_id='migration'`).Scan(&snapshotJSON))
	var snapshot service.BatchImageBillingSnapshot
	require.NoError(t, json.Unmarshal(snapshotJSON, &snapshot))
	after := service.BatchImageBalanceHoldCommand{BatchID: "migration", BillingSnapshot: &snapshot}
	beforeSnapshot := snapshot
	beforeSnapshot.QuotaGroupID, beforeSnapshot.OriginalQuotaGroupID = -201, 0
	before := after
	before.BillingSnapshot = &beforeSnapshot
	before.Normalize()
	after.Normalize()
	require.Equal(t, before.RequestFingerprint, after.RequestFingerprint)
	// A pending order alone must not grant access. Its later assignment must.
	exec(`INSERT INTO user_subscriptions(user_id,group_id,starts_at,expires_at,notes)
		SELECT user_id,subscription_group_id,now(),now()+interval '7 days','payment order -204'
		FROM payment_orders WHERE id=-204`)
	var hasRoute bool
	const checkRoute = `SELECT s.legacy_route_group_id IS NOT NULL FROM user_subscriptions s
		JOIN payment_orders o ON s.group_id=o.subscription_group_id AND s.user_id=o.user_id WHERE o.id=-204`
	require.NoError(t, tx.QueryRowContext(t.Context(), checkRoute).Scan(&hasRoute))
	require.False(t, hasRoute)
	exec(`UPDATE payment_orders SET status='PAID',paid_at=now() WHERE id=-204;
		INSERT INTO payment_audit_logs(order_id,action) VALUES('-204','SUBSCRIPTION_ASSIGNED')`)
	require.NoError(t, tx.QueryRowContext(t.Context(), checkRoute).Scan(&hasRoute))
	require.True(t, hasRoute)

	// Repair an installation where this checkout was already fulfilled after 288.
	exec(`UPDATE user_subscriptions SET legacy_route_group_id=NULL WHERE notes='payment order -204';
		UPDATE payment_orders SET legacy_route_group_id=NULL, completed_at=now() WHERE id=-204;
		INSERT INTO payment_orders(id,user_id,amount,pay_amount,expires_at,created_at,subscription_group_id,order_type)
		SELECT -205,user_id,25,25,now(),now()+interval '1 second',subscription_group_id,'subscription' FROM payment_orders WHERE id=-204`)
	exec(`DROP TRIGGER keep_batch_quota_identity ON batch_image_jobs; DROP FUNCTION keep_batch_quota_identity();
 DROP TRIGGER reject_retired_checkout_route ON payment_orders; DROP FUNCTION reject_retired_checkout_route()`)
	apply("287_legacy_checkout_routes.sql")
	require.NoError(t, tx.QueryRowContext(t.Context(), checkRoute).Scan(&hasRoute))
	require.True(t, hasRoute)
	require.NoError(t, tx.QueryRowContext(t.Context(), `SELECT legacy_route_group_id IS NOT NULL FROM payment_orders WHERE id=-205`).Scan(&hasRoute))
	require.False(t, hasRoute)

	exec("SAVEPOINT stale_checkout")
	_, err := tx.ExecContext(t.Context(), `INSERT INTO payment_orders(user_id,amount,pay_amount,expires_at,order_type,subscription_group_id)
		VALUES(-203,25,25,now(),'subscription',-201)`)
	require.ErrorContains(t, err, "plan changed")
	exec("ROLLBACK TO SAVEPOINT stale_checkout")
}

func TestPaidLegacySubscriptionFulfillment(t *testing.T) {
	ctx := t.Context()
	client := integrationEntClient
	stamp := time.Now().UnixNano()
	user := mustCreateUser(t, client, &service.User{Email: fmt.Sprintf("paid-legacy-%d@example.invalid", stamp)})
	route := mustCreateGroup(t, client, &service.Group{Name: fmt.Sprintf("legacy-route-%d", stamp), SubscriptionType: "legacy_route", IsExclusive: true})
	allowance := mustCreateGroup(t, client, &service.Group{Name: fmt.Sprintf("paid-allowance-%d", stamp), Platform: service.SubscriptionTemplatePlatform, SubscriptionType: service.SubscriptionTypeSubscription, IsExclusive: true})
	var orderID int64
	trade := fmt.Sprintf("late-legacy-%d", stamp)
	require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO payment_orders
		(user_id,amount,pay_amount,expires_at,updated_at,order_type,status,out_trade_no,subscription_group_id,legacy_route_group_id,subscription_days)
		VALUES ($1,25,25,now()-interval '2 days',now()-interval '2 days','subscription','EXPIRED',$4,$2,$3,7) RETURNING id`, user.ID, allowance.ID, route.ID, trade).Scan(&orderID))
	t.Cleanup(func() {
		for _, query := range []string{"DELETE FROM payment_audit_logs WHERE order_id=$1::text", "DELETE FROM payment_orders WHERE id=$1"} {
			_, err := integrationDB.Exec(query, orderID)
			require.NoError(t, err)
		}
		_, err := integrationDB.Exec("DELETE FROM users WHERE id=$1", user.ID)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM groups WHERE id IN ($1,$2)", allowance.ID, route.ID)
		require.NoError(t, err)
	})
	groups := NewGroupRepository(client, integrationDB)
	subs := NewUserSubscriptionRepository(client)
	subscriptions := service.NewSubscriptionService(groups, subs, nil, client, nil)
	defer subscriptions.Stop()
	payments := service.NewPaymentService(client, nil, nil, nil, subscriptions, nil, nil, groups, nil)
	notice := &payment.PaymentNotification{OrderID: trade, TradeNo: trade, Amount: 25, Status: payment.NotificationStatusSuccess}
	require.NoError(t, payments.HandlePaymentNotification(ctx, notice, ""))
	sub, err := subs.GetByUserIDAndGroupID(ctx, user.ID, allowance.ID)
	require.NoError(t, err)
	require.Equal(t, &route.ID, sub.LegacyRouteGroupID)
	require.NoError(t, payments.HandlePaymentNotification(ctx, notice, ""))
	require.NoError(t, payments.ExecuteSubscriptionFulfillment(ctx, orderID))
	replayed, err := subs.GetByUserIDAndGroupID(ctx, user.ID, allowance.ID)
	require.NoError(t, err)
	require.Equal(t, sub.ExpiresAt, replayed.ExpiresAt)

	renew := func() *service.UserSubscription {
		t.Helper()
		var id int64
		require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO payment_orders
			(user_id,amount,pay_amount,expires_at,order_type,status,paid_at,subscription_group_id,subscription_days)
			VALUES($1,25,25,now(),'subscription','PAID',now(),$2,7) RETURNING id`, user.ID, allowance.ID).Scan(&id))
		t.Cleanup(func() {
			for _, query := range []string{"DELETE FROM payment_audit_logs WHERE order_id=$1::text", "DELETE FROM payment_orders WHERE id=$1"} {
				_, err := integrationDB.Exec(query, id)
				require.NoError(t, err)
			}
		})
		require.NoError(t, payments.ExecuteSubscriptionFulfillment(ctx, id))
		current, err := subs.GetByID(ctx, sub.ID)
		require.NoError(t, err)
		require.Equal(t, &route.ID, current.LegacyRouteGroupID)
		return current
	}
	require.NoError(t, subs.IncrementUsage(ctx, sub.ID, 5))
	active := renew()
	require.Equal(t, sub.ExpiresAt.AddDate(0, 0, 7), active.ExpiresAt)
	require.Equal(t, sub.StartsAt, active.StartsAt)
	require.Equal(t, []float64{5, 5, 5}, []float64{active.DailyUsageUSD, active.WeeklyUsageUSD, active.MonthlyUsageUSD})

	_, err = integrationDB.ExecContext(ctx, `UPDATE user_subscriptions SET starts_at=now()-interval '8 days',expires_at=now()-interval '1 day',status='expired' WHERE id=$1`, sub.ID)
	require.NoError(t, err)
	renewed := renew()
	require.Equal(t, service.SubscriptionStatusActive, renewed.Status)
	require.Equal(t, []float64{0, 0, 0}, []float64{renewed.DailyUsageUSD, renewed.WeeklyUsageUSD, renewed.MonthlyUsageUSD})
	require.Equal(t, renewed.StartsAt.AddDate(0, 0, 7), renewed.ExpiresAt)
}
