//go:build integration

package repository

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCallRiskCommonProxyAndMonitorFallback(t *testing.T) {
	f := newActivityFixture(t, false, 0)
	ctx := t.Context()
	// Keep synthetic site-wide traffic on a private connection.
	db, err := openSQLWithRetry(ctx, integrationDSN, 5*time.Second)
	require.NoError(t, err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, `CREATE TEMP TABLE usage_logs AS SELECT * FROM usage_logs WITH NO DATA`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
 (user_id,api_key_id,group_id,call_source,created_at,billing_type,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens)
 SELECT n,n,n%2+1,CASE WHEN n<=27 THEN 'proxy'::bytea ELSE 'office'::bytea END,now()-interval '1 minute',0,1,0,0,0
 FROM generate_series(1,30) AS n`)
	require.NoError(t, err)
	all, err := service.ReadCallRisk(ctx, db, service.CallRiskFilter{})
	require.NoError(t, err)
	require.Equal(t, int64(27), all.ProxyRequests)
	require.Equal(t, 3, all.FlaggedUsers)
	require.Equal(t, 1, all.Shared)
	group, err := service.ReadCallRisk(ctx, db, service.CallRiskFilter{GroupID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(13), group.ProxyRequests)
	require.Empty(t, group.Signals)

	// Simulate losing the optional origin column without affecting reward data.
	_, err = db.ExecContext(ctx, `ALTER TABLE pg_temp.usage_logs RENAME COLUMN call_source TO unavailable`)
	require.NoError(t, err)
	metrics, err := service.NewActivityService(db, nil).Monitor(ctx, f.id)
	require.NoError(t, err)
	require.Equal(t, f.id, metrics.CampaignID)
	require.Positive(t, metrics.Budget)
	require.True(t, metrics.CallRiskUnavailable)
	require.Nil(t, metrics.CallRisk)
}

func TestCallRiskActivityFundingAndSource(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	client := testEntClient(t)
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString()})
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM usage_logs WHERE account_id=$1", account.ID)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM accounts WHERE id=$1", account.ID)
		require.NoError(t, err)
	})
	repo := NewUsageLogRepository(client, integrationDB)
	source := []byte("synthetic-origin")
	put := func(key *service.APIKey, tag []byte, n int, billing int8, age time.Duration) {
		t.Helper()
		address := "9.9.9.9"
		log := &service.UsageLog{UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID, RequestID: uuid.NewString(), GroupID: key.GroupID,
			Model: "risk-test", CreatedAt: time.Now().Add(-age), IPAddress: &address, CallSource: tag, BillingType: billing, CacheReadTokens: n}
		created, err := repo.Create(ctx, log)
		require.NoError(t, err)
		require.True(t, created)
	}
	for i := 2; i < 5; i++ {
		u := f.earn(i)
		key := f.create(u)
		for j := 0; j < 4; j++ {
			put(key, source, 20, service.BillingTypeActivity, time.Minute)
		}
		// Only the fifth request uses a second key. It still belongs to this user.
		put(f.create(u), source, 20, service.BillingTypeActivity, 2*time.Minute)
		put(key, nil, 25, service.BillingTypeActivity, 3*time.Hour)
		put(key, source, 400, service.BillingTypeBalance, 10*time.Minute)
		put(key, source, 0, service.BillingTypeActivity, time.Minute)
		put(key, source, 500, service.BillingTypeActivity, 25*time.Hour)
		require.NoError(t, f.keys.Delete(ctx, key.ID, u))
	}
	_, err := integrationDB.Exec("UPDATE activity_campaigns SET hidden=true, ends_at=now() WHERE id=$1", f.id)
	require.NoError(t, err)
	read := func(filter service.CallRiskFilter) service.CallRiskReport {
		t.Helper()
		data, err := service.ReadCallRisk(ctx, integrationDB, filter)
		require.NoError(t, err)
		return data
	}
	scoped := read(service.CallRiskFilter{Scope: "activity", CampaignID: f.id})
	require.Equal(t, int64(21), scoped.Requests)
	require.Equal(t, int64(18), scoped.Verified)
	require.Equal(t, int64(375), scoped.Tokens)
	require.Equal(t, 3, scoped.FlaggedUsers)
	require.Equal(t, 1, scoped.Clusters)
	require.Zero(t, scoped.Shared)
	require.Len(t, scoped.Signals, 1)
	first := scoped.Signals[0]
	require.True(t, first.AlsoShared)
	require.Equal(t, "invite_cluster", first.Kind)
	require.Equal(t, f.inviter, first.InviterID)
	require.Equal(t, f.id, first.CampaignID)
	require.Equal(t, int64(300), first.Tokens)
	for _, e := range first.Evidence {
		require.Equal(t, 2, e.Keys)
		require.Equal(t, int64(5), e.Requests)
		require.Equal(t, int64(100), e.Tokens)
		require.Equal(t, int64(125), e.TotalTokens)
		require.Len(t, e.Source, 10)
	}
	raw, err := json.Marshal(scoped)
	require.NoError(t, err)
	for _, s := range []string{"9.9.9.9", string(source), "api_key_id", "email", "invite_code"} {
		require.NotContains(t, string(raw), s)
	}
	full := read(service.CallRiskFilter{GroupID: f.group})
	require.Equal(t, int64(1575), full.Tokens)
	require.Equal(t, int64(300), full.Signals[0].Tokens)
	require.NotEqual(t, first.Evidence[0].Source, full.Signals[0].Evidence[0].Source)
	empty := read(service.CallRiskFilter{Scope: "activity", CampaignID: f.id, GroupID: f.group + 1})
	require.Empty(t, empty.Signals)
	require.Zero(t, empty.Tokens)
	metrics, err := f.Monitor(ctx, f.id)
	require.NoError(t, err)
	require.NotNil(t, metrics.CallRisk)
	require.Equal(t, 1, metrics.CallRisk.Clusters)
	raw, err = json.Marshal(metrics)
	require.NoError(t, err)
	for _, s := range []string{"evidence", "user_id", "inviter_id", first.Evidence[0].Source} {
		require.NotContains(t, string(raw), s)
	}

	// Split this fixture's activity keys across two campaigns in the very same
	// group. They still share an origin site-wide, but neither has three users.
	var second int64
	err = integrationDB.QueryRow(`INSERT INTO activity_campaigns(state,group_id,starts_at,ends_at,budget,settings,hidden)
 SELECT state,group_id,starts_at,ends_at,budget,settings,hidden FROM activity_campaigns WHERE id=$1 RETURNING id`, f.id).Scan(&second)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec("UPDATE api_keys SET activity_campaign_id=$1 WHERE activity_campaign_id=$2", f.id, second)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM activity_members WHERE campaign_id=$1", second)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM activity_campaigns WHERE id=$1", second)
		require.NoError(t, err)
	})
	uid := first.Evidence[0].UserID
	_, err = integrationDB.Exec(`INSERT INTO activity_members(campaign_id,user_id,inviter_id,state,verified_at)
 VALUES($1,$2,NULL,'approved',now()),($1,$3,$2,'approved',now())`, second, f.inviter, uid)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE api_keys SET activity_campaign_id=$1 WHERE activity_campaign_id=$2 AND user_id=$3", second, f.id, uid)
	require.NoError(t, err)
	allRewards := read(service.CallRiskFilter{Scope: "activity", GroupID: f.group})
	require.Equal(t, int64(375), allRewards.Tokens)
	require.Empty(t, allRewards.Signals)
	require.Equal(t, int64(125), read(service.CallRiskFilter{Scope: "activity", CampaignID: second}).Tokens)
	require.Equal(t, int64(250), read(service.CallRiskFilter{Scope: "activity", CampaignID: f.id}).Tokens)
	site := read(service.CallRiskFilter{GroupID: f.group})
	require.Equal(t, 1, site.Shared)
	require.Zero(t, site.Clusters)
}
