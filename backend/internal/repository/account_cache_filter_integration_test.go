//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRollingCacheFilterPostgres(t *testing.T) {
	ctx, db := t.Context(), integrationDB
	r := &channelMonitorV2Repository{db: db}
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := db.ExecContext(ctx, q, args...)
		require.NoError(t, err)
	}
	id := func(q string, args ...any) int64 {
		t.Helper()
		var n int64
		require.NoError(t, db.QueryRowContext(ctx, q, args...).Scan(&n))
		return n
	}
	gid := id(`INSERT INTO groups(name,platform) VALUES($1,'openai') RETURNING id`, uuid.NewString())
	aid := id(`INSERT INTO accounts(name,platform,type) VALUES('window-test','openai','apikey') RETURNING id`)
	key := fmt.Sprintf("account_routing_rule_%d", gid)
	var users, keys []int64
	t.Cleanup(func() {
		for _, table := range []string{"account_cache_filter_buckets", "channel_monitor_v2_metrics_1m", "channel_monitor_v2_metrics_rollup", "usage_logs", "api_keys"} {
			_, err := db.Exec("DELETE FROM "+table+" WHERE group_id=$1", gid)
			require.NoError(t, err)
		}
		_, err := db.Exec("DELETE FROM settings WHERE key=$1", key)
		require.NoError(t, err)
		for _, uid := range users {
			_, err = db.Exec("DELETE FROM users WHERE id=$1", uid)
			require.NoError(t, err)
		}
		_, err = db.Exec("DELETE FROM accounts WHERE id=$1", aid)
		require.NoError(t, err)
		_, err = db.Exec("DELETE FROM groups WHERE id=$1", gid)
		require.NoError(t, err)
	})
	for i := 0; i < 4; i++ {
		uid := id(`INSERT INTO users(email,password_hash,role) VALUES($1,'unused','user') RETURNING id`, uuid.NewString()+"@example.invalid")
		users = append(users, uid)
		keys = append(keys, id(`INSERT INTO api_keys(name,key,group_id,user_id) VALUES('window',$1,$2,$3) RETURNING id`, uuid.NewString(), gid, uid))
	}
	configure := func(mode string, n int, enabled bool) {
		exec(`INSERT INTO settings(key,value) VALUES($1,$2) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`, key, fmt.Sprintf(`{"cache_filter":{"enabled":%t,"window_mode":"%s","window_size":%d}}`, enabled, mode, n))
	}
	now := time.Now().UTC().Truncate(time.Minute).Add(time.Second)
	at := now.Add(-3 * time.Minute)
	add := func(i, rate int, model string, when time.Time) {
		exec(`INSERT INTO usage_logs(group_id,user_id,api_key_id,account_id,model,requested_model,request_id,input_tokens,cache_read_tokens,actual_cost,created_at)
  SELECT $1,$2,$3,$4,'mapped',$5,$6::text || n::text,10000-$7::int,$7,0.01,$8 FROM generate_series(1,20) n`, gid, users[i], keys[i], aid, model, uuid.NewString(), rate*100, when)
	}
	evaluate := func(ts time.Time) map[int64]service.AccountCacheFilterAdjustment {
		t.Helper()
		snap, err := r.RecomputeAccountCacheFilters(ctx, ts)
		require.NoError(t, err)
		return snap[gid].ByAccount
	}
	configure("minutes", 30, true)
	for i, rate := range []int{10, 88, 90, 92} {
		add(i, rate, "one", at)
	}
	// A different model on the same account can't dilute the result.
	add(0, 100, "other", at.Add(time.Minute))
	cache := &gatewayCache{rdb: integrationRedis}
	// Native runs use fresh databases with recurring numeric IDs and a shared test Redis.
	keysToClear := []string{trialStatsKey(aid), accountRecentStatsKey(aid), accountCacheFilterAdjustmentKey(gid)}
	require.NoError(t, integrationRedis.Del(ctx, keysToClear...).Err())
	t.Cleanup(func() {
		require.NoError(t, integrationRedis.Del(context.Background(), keysToClear...).Err())
	})
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, gid, 10, nil, time.Minute))
	for _, model := range []string{"one", "other"} {
		o := service.AccountAttemptObservation{Success: true, Followup: &service.AccountFollowup{GroupID: gid, UserID: users[0], Model: model}, InputTokens: 10000, CacheReadTokens: 1000}
		require.NoError(t, cache.RecordAccountAttempt(ctx, aid, o, at))
	}
	snapshot := evaluate(now)
	require.EqualValues(t, 200000, snapshot[aid].InputTokens)
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, gid, 10, snapshot, time.Minute))
	adjustments, err := cache.GetAccountCacheFilterAdjustments(ctx, gid, 10, []int64{aid})
	require.NoError(t, err)
	require.EqualValues(t, 200000, adjustments[aid].InputTokens)
	rule := service.DefaultAccountRoutingRule()
	rule.TrialEnabled, rule.CacheFilter.Enabled = true, true
	filtered, _, err := cache.GetAccountRoutingStats(ctx, []int64{aid}, now, rule, gid)
	require.NoError(t, err)
	require.EqualValues(t, 1, filtered[aid].FilteredFollowups)
	require.EqualValues(t, 1, filtered[aid].FollowupSamples)
	require.EqualValues(t, 1000, filtered[aid].FollowupReadTokens)
	require.EqualValues(t, 10000, filtered[aid].FollowupInputTokens)
	list, err := r.ListAccountCacheFilters(ctx, gid, now)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "one", list[0].Model)
	require.InDelta(t, 90, list[0].PeerMeanCachePct, 0.001)
	expired, err := r.ListAccountCacheFilters(ctx, gid, now.Add(service.AccountCacheFilterSnapshotTTL))
	require.NoError(t, err)
	require.Empty(t, expired)
	// Existing facts and fixed rollups must recover without re-aggregation.
	start := at.Truncate(5 * time.Minute)
	exec(`INSERT INTO channel_monitor_v2_metrics_1m(bucket_start,platform,group_id,model,input_tokens) VALUES($1,'openai',$2,'one',800000)`, at.Truncate(time.Minute), gid)
	exec(`INSERT INTO channel_monitor_v2_metrics_rollup(bucket_start,bucket_seconds,platform,group_id,model,input_tokens) VALUES($1,300,'openai',$2,'one',800000)`, start, gid)
	checkFacts := func(want int64) {
		t.Helper()
		for _, bucket := range []time.Duration{time.Minute, 5 * time.Minute} {
			f := service.ChannelMonitorV2Filter{Start: start, End: start.Add(5 * time.Minute), Bucket: bucket}
			cfg := service.ChannelMonitorV2Config{GroupIDs: []int64{gid}, Platforms: []service.ChannelMonitorV2PlatformConfig{{Enabled: true, Platform: "openai"}}}
			facts, err := r.loadFacts(ctx, f, cfg, true)
			require.NoError(t, err)
			require.Len(t, facts, 1)
			require.EqualValues(t, 800000, facts[0].Input)
			require.Equal(t, want, facts[0].CacheExcludedInput)
		}
	}
	checkFacts(200000)
	configure("minutes", 2, true)
	require.Empty(t, evaluate(now))
	checkFacts(0)
	configure("requests", 80, true)
	require.EqualValues(t, 200000, evaluate(now)[aid].InputTokens)
	// Forced cache billing is not an eligible request, even at the head of the line.
	add(0, 100, "one", now.Add(-time.Minute))
	exec(`UPDATE usage_logs SET force_cache_billing=true WHERE group_id=$1 AND created_at=$2`, gid, now.Add(-time.Minute))
	require.EqualValues(t, 200000, evaluate(now)[aid].InputTokens)
	// Same timestamp: newest 80 records win by ID. No prior cooldown or streak.
	for i := 0; i < 4; i++ {
		add(i, 90, "one", at)
	}
	require.Empty(t, evaluate(now.Add(time.Minute)))
	checkFacts(0)
	for i, rate := range []int{10, 88, 90, 92} {
		add(i, rate, "one", now)
	}
	require.EqualValues(t, 200000, evaluate(now.Add(2 * time.Minute))[aid].InputTokens)
	configure("requests", 80, false)
	require.Empty(t, evaluate(now.Add(2*time.Minute)))
	checkFacts(0)
	configure("requests", 80, true)
	require.EqualValues(t, 200000, evaluate(now.Add(2 * time.Minute))[aid].InputTokens)
	require.NoError(t, r.ReleaseAccountCacheFilter(ctx, gid, aid, users[0], "one", now.Add(2*time.Minute), service.AccountCacheFilterManualCooldown))
	require.Empty(t, evaluate(now.Add(3*time.Minute)))
	configure("requests", 80, false)
	require.Empty(t, evaluate(now.Add(4*time.Minute)))
}
