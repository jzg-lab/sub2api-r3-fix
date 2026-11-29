//go:build integration

package repository

import (
	"os"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

// Run the exact SQL from the candidate without shipping its data migration in the bridge.
func TestAllowanceBridgeAcrossCutover(t *testing.T) {
	dir := os.Getenv("SUB2API_TEST_ALLOWANCE_MIGRATIONS")
	if dir == "" {
		t.Skip("set SUB2API_TEST_ALLOWANCE_MIGRATIONS to the candidate migrations directory")
	}
	tx := testEntTx(t)
	ctx := t.Context()
	exec := func(query string) { t.Helper(); _, err := tx.ExecContext(ctx, query); require.NoError(t, err) }
	exec(`INSERT INTO users(id,email,password_hash,balance) VALUES(-701,'bridge@example.invalid','test',20);
	INSERT INTO groups(id,name,platform,subscription_type,is_exclusive,daily_limit_usd)
	VALUES(-701,'bridge-legacy','anthropic','subscription',true,10),(-702,'bridge-public','openai','standard',false,NULL);
	INSERT INTO api_keys(user_id,key,name,group_id,billing_source)
	VALUES(-701,'bridge-wallet','test',-702,'balance'),(-701,'bridge-subscriber','test',-701,'subscription');
	INSERT INTO user_subscriptions(id,user_id,group_id,starts_at,expires_at,daily_usage_usd,daily_window_start,weekly_window_start,monthly_window_start)
	VALUES(-701,-701,-701,now()-interval '1 day',now()+interval '8 days',2,now(),now(),now())`)
	client := tx.Client()
	keys := NewAPIKeyRepository(client, nil)
	subs := NewUserSubscriptionRepository(client)
	groups := NewGroupRepository(client, nil)
	svc := service.NewSubscriptionService(groups, subs, nil, client, nil)
	defer svc.Stop()
	keyService := service.ProvideAPIKeyService(keys, nil, groups, subs, nil, nil, nil, nil, nil, svc)
	source := service.APIKeyBillingSubscription
	k, err := keys.GetByKeyForAuth(ctx, "bridge-wallet")
	require.NoError(t, err)
	_, err = keyService.Create(ctx, k.UserID, service.CreateAPIKeyRequest{Name: "early", BillingSource: &source})
	require.ErrorContains(t, err, "after the subscription migration")
	changeSource := func() error {
		_, err := keyService.Update(ctx, k.ID, k.UserID, service.UpdateAPIKeyRequest{BillingSource: &source})
		return err
	}
	require.ErrorContains(t, changeSource(), "after the subscription migration")
	resolve := func(key string) (*service.UserSubscription, error) {
		k, err := keys.GetByKeyForAuth(ctx, key)
		require.NoError(t, err)
		return svc.ResolveBillingSubscription(ctx, k)
	}
	for _, key := range []string{"bridge-wallet", "bridge-subscriber"} {
		sub, err := resolve(key)
		require.NoError(t, err)
		require.EqualValues(t, -701, sub.ID)
	}
	// The old service allowed a wallet-funded call to an explicitly granted
	// legacy route when the user had no active allowance.
	exec(`UPDATE user_subscriptions SET status='expired' WHERE id=-701`)
	sub, err := resolve("bridge-subscriber")
	require.ErrorIs(t, err, service.ErrSubscriptionNotFound)
	exec(`INSERT INTO user_allowed_groups(user_id,group_id) VALUES(-701,-701)`)
	sub, err = resolve("bridge-subscriber")
	require.NoError(t, err)
	require.Nil(t, sub)
	exec(`DELETE FROM user_allowed_groups WHERE user_id=-701; UPDATE user_subscriptions SET status='active' WHERE id=-701`)
	for _, name := range []string{"287_capture_paid_subscription_routes.sql", "287_legacy_checkout_routes.sql", "287_migrate_platform_subscription_allowances.sql", "288_restore_paid_subscription_routes.sql"} {
		body, err := os.ReadFile(dir + "/" + name)
		require.NoError(t, err)
		exec(string(body))
		_, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations(filename,checksum) VALUES($1,'test')", name)
		require.NoError(t, err)
	}
	sub, err = resolve("bridge-wallet")
	require.NoError(t, err)
	require.Nil(t, sub)
	sub, err = resolve("bridge-subscriber")
	require.NoError(t, err)
	require.EqualValues(t, -701, sub.ID)
	require.Positive(t, sub.GroupID)
	require.EqualValues(t, 2, sub.DailyUsageUSD)
	require.NoError(t, subs.IncrementUsage(ctx, sub.ID, 8))
	_, err = resolve("bridge-subscriber")
	require.ErrorIs(t, err, service.ErrDailyLimitExceeded)
	sub, err = resolve("bridge-wallet")
	require.NoError(t, err)
	require.Nil(t, sub)
	require.NoError(t, changeSource())
	_, err = resolve("bridge-wallet")
	require.ErrorIs(t, err, service.ErrDailyLimitExceeded)
}
