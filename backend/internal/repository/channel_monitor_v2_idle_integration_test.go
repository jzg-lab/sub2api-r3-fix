//go:build integration

package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestChannelIdleProbePostgres(t *testing.T) {
	ctx := t.Context()
	db := integrationDB
	repo := &channelMonitorV2Repository{db: db}
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := db.ExecContext(ctx, q, args...)
		require.NoError(t, err)
	}
	insertID := func(q string, args ...any) int64 {
		t.Helper()
		var id int64
		require.NoError(t, db.QueryRowContext(ctx, q, args...).Scan(&id))
		return id
	}
	gid := insertID(`INSERT INTO groups(name,platform) VALUES($1,'openai') RETURNING id`, uuid.NewString())
	uid := insertID(`INSERT INTO users(email,password_hash,role) VALUES($1,'unused','admin') RETURNING id`, uuid.NewString()+"@example.invalid")
	kid := insertID(`INSERT INTO api_keys(name,key,group_id,user_id) VALUES('monitor',$1,$2,$3) RETURNING id`, uuid.NewString(), gid, uid)
	aid := insertID(`INSERT INTO accounts(name,platform,type) VALUES('test','openai','apikey') RETURNING id`)
	cfg, err := repo.GetConfig(ctx)
	require.NoError(t, err)
	original := *cfg
	t.Cleanup(func() {
		// The suite database is shared by tests. Restore the monitor selections and remove this test's rows.
		for _, q := range []struct {
			sql string
			id  int64
		}{
			{"DELETE FROM ops_error_logs WHERE group_id=$1", gid}, {"DELETE FROM usage_logs WHERE group_id=$1", gid},
			{"DELETE FROM api_keys WHERE id=$1", kid}, {"DELETE FROM users WHERE id=$1", uid},
			{"DELETE FROM accounts WHERE id=$1", aid}, {"DELETE FROM groups WHERE id=$1", gid},
		} {
			_, e := db.Exec(q.sql, q.id)
			require.NoError(t, e)
		}
	})
	// The picker exposes only usable single-group keys owned by the signed-in admin.
	keys, err := repo.ListProbeKeys(ctx, uid)
	require.NoError(t, err)
	require.Equal(t, []service.ChannelProbeKey{{ID: kid, GroupID: gid, Name: "monitor"}}, keys)
	keys, err = repo.ListProbeKeys(ctx, uid+1)
	require.NoError(t, err)
	require.Empty(t, keys)
	exec(`UPDATE api_keys SET expires_at=now()-interval '1 minute' WHERE id=$1`, kid)
	keys, err = repo.ListProbeKeys(ctx, uid)
	require.NoError(t, err)
	require.Empty(t, keys)
	exec(`UPDATE api_keys SET expires_at=NULL WHERE id=$1`, kid)
	cfg.UpdatedBy = &uid
	cfg.Enabled = true
	cfg.GroupIDs = []int64{gid}
	cfg.IdleProbes = []service.ChannelIdleProbeConfig{{GroupID: gid, KeyID: kid, Model: "text-model", Platform: "openai"}}
	updated, err := repo.UpdateConfig(ctx, *cfg, cfg.Version)
	require.NoError(t, err)
	defer func() {
		current, e := repo.GetConfig(ctx)
		require.NoError(t, e)
		original.IdleProbes = append([]service.ChannelIdleProbeConfig{}, original.IdleProbes...)
		_, e = repo.UpdateConfig(ctx, original, current.Version)
		require.NoError(t, e)
	}()
	require.Equal(t, cfg.IdleProbes, updated.IdleProbes)
	claim := func(lease string) *service.ChannelIdleProbeJob {
		t.Helper()
		job, e := repo.ClaimIdleProbe(ctx, lease)
		require.NoError(t, e)
		return job
	}
	status := func() *service.ChannelLiveStatus {
		t.Helper()
		items := []service.ChannelMonitorV2MatrixRow{{GroupID: &gid, Platform: "openai"}}
		require.NoError(t, repo.attachLiveStatus(ctx, items, *cfg))
		return items[0].Live
	}
	usage := func(agent string) {
		exec(`INSERT INTO usage_logs(group_id,user_id,api_key_id,account_id,model,request_id,output_tokens,actual_cost,user_agent) VALUES($1,$2,$3,$4,'text-model',$5,1,0.01,$6)`, gid, uid, kid, aid, uuid.NewString(), agent)
	}
	failure := func(agent, request string, code int, msg string) {
		exec(`INSERT INTO ops_error_logs(group_id,platform,error_phase,error_type,error_owner,status_code,user_agent,request_id,error_message) VALUES($1,'openai','upstream','upstream','provider',$2,$3,$4,$5)`, gid, code, agent, request, msg)
	}
	// A composite group with zero traffic still gets exactly its selected platform card.
	exec(`UPDATE groups SET platform='composite' WHERE id=$1`, gid)
	svc := service.NewChannelMonitorV2Service(repo)
	filter, err := svc.ParseFilter("90m", nil, nil, []int64{gid})
	require.NoError(t, err)
	filter.IncludeLive = true
	filter.RestrictGroups = true
	filter.AllowedGroupIDs = []int64{gid}
	matrix, err := svc.Matrix(ctx, filter, service.ChannelMonitorV2GroupByPlatformGroup, false)
	require.NoError(t, err)
	require.Len(t, matrix.Items, 1)
	require.Equal(t, "openai", matrix.Items[0].Platform)
	require.Nil(t, matrix.Items[0].Live)
	filter.AllowedGroupIDs = nil
	hidden, err := svc.Matrix(ctx, filter, service.ChannelMonitorV2GroupByPlatformGroup, false)
	require.NoError(t, err)
	require.Empty(t, hidden.Items)

	usage(service.ChannelIdleProbeAgent)
	failure(service.ChannelIdleProbeAgent, "probe", 502, "bad gateway")
	require.Nil(t, status())
	// The final local rejection must supersede an earlier failed attempt.
	failure("customer", "local-final", 502, "bad gateway")
	exec(`INSERT INTO ops_error_logs(group_id,platform,error_phase,error_type,error_owner,status_code,request_id,error_message,is_business_limited)
		VALUES($1,'openai','routing','model_not_found','platform',404,'local-final','Model "m" is not available for this group',true)`, gid)
	require.Nil(t, status())
	lease := uuid.NewString()
	require.NotNil(t, claim(lease))
	require.Nil(t, claim(uuid.NewString()))
	require.NoError(t, repo.FinishIdleProbe(ctx, gid, uuid.NewString(), "success"))
	require.Nil(t, status())
	require.NoError(t, repo.FinishIdleProbe(ctx, gid, lease, "failure"))
	require.Equal(t, "rechecking", status().State)
	exec(`UPDATE channel_monitor_v2_idle_probes SET next_check_at=now() WHERE group_id=$1`, gid)
	lease = uuid.NewString()
	require.NotNil(t, claim(lease))
	require.NoError(t, repo.FinishIdleProbe(ctx, gid, lease, "failure"))
	require.Equal(t, "abnormal", status().State)
	require.Equal(t, "text-model", status().Model)
	usage("customer")
	require.Equal(t, "normal", status().State)
	require.Equal(t, "traffic", status().Source)
	exec(`UPDATE channel_monitor_v2_idle_probes SET next_check_at=now() WHERE group_id=$1`, gid)
	require.Nil(t, claim(uuid.NewString()), "fresh traffic suppresses a paid check")
	failure("customer", "one", 502, "bad gateway")
	failure("customer", "one", 502, "bad gateway")
	failure("customer", "balance", 502, "insufficient balance")
	require.Equal(t, "rechecking", status().State)
	failure("customer", "two", 502, "bad gateway")
	require.Equal(t, "abnormal", status().State)
	start := time.Now().UTC().Truncate(time.Minute).Add(-time.Minute)
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	end := start.Add(2 * time.Minute)
	_, err = tx.ExecContext(ctx, `DELETE FROM channel_monitor_v2_metrics_1m WHERE bucket_start>=$1 AND bucket_start<$2`, start, end)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, fmt.Sprintf(channelMonitorV2UsageMetricsSQL, channelMonitorV2PlatformSQL, channelMonitorV2ModelSQL), start, end)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, channelMonitorV2ErrorAggregationSQL, start, end)
	require.NoError(t, err)
	var successes, failures int
	require.NoError(t, tx.QueryRow(`SELECT sum(success_requests), sum(error_requests) FROM channel_monitor_v2_metrics_1m WHERE group_id=$1`, gid).Scan(&successes, &failures))
	require.NoError(t, tx.Rollback())
	require.Equal(t, 1, successes)
	require.Equal(t, 3, failures)
	// A conclusive probe remains valid after an inconclusive attempt.
	exec(`DELETE FROM ops_error_logs WHERE group_id=$1`, gid)
	exec(`DELETE FROM usage_logs WHERE group_id=$1`, gid)
	exec(`UPDATE channel_monitor_v2_idle_probes SET next_check_at=now() WHERE group_id=$1`, gid)
	lease = uuid.NewString()
	require.NotNil(t, claim(lease))
	require.NoError(t, repo.FinishIdleProbe(ctx, gid, lease, "success"))
	before := status()
	exec(`UPDATE channel_monitor_v2_idle_probes SET next_check_at=now() WHERE group_id=$1`, gid)
	lease = uuid.NewString()
	require.NotNil(t, claim(lease))
	require.NoError(t, repo.FinishIdleProbe(ctx, gid, lease, "unknown"))
	require.Equal(t, before, status())
	states, err := svc.LiveGroups(ctx, []int64{gid})
	require.NoError(t, err)
	require.Len(t, states, 1)
	require.Equal(t, before.State, states[0].State)
	require.Equal(t, before.ExpiresAt, *states[0].ExpiresAt)
	states, err = svc.LiveGroups(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, states)

	// An older success cannot suppress the recheck. A newer success cancels it.
	usage("customer")
	exec(`UPDATE usage_logs SET created_at=now()-interval '4 minutes' WHERE group_id=$1`, gid)
	exec(`UPDATE channel_monitor_v2_idle_probes SET checked_at=now()-interval '5 minutes',last_attempt_at=now()-interval '5 minutes' WHERE group_id=$1`, gid)
	failure("customer", "real-failure", 502, "bad gateway")
	require.Nil(t, claim(uuid.NewString()), "allow time for recovery before rechecking")
	exec(`UPDATE ops_error_logs SET created_at=now()-interval '2 minutes' WHERE group_id=$1`, gid)
	lease = uuid.NewString()
	require.NotNil(t, claim(lease))
	require.Nil(t, claim(uuid.NewString()), "only one active lease")
	require.NoError(t, repo.FinishIdleProbe(ctx, gid, lease, "failure"))
	require.Equal(t, "abnormal", status().State)
	exec(`UPDATE channel_monitor_v2_idle_probes SET next_check_at=now() WHERE group_id=$1`, gid)
	usage("customer")
	require.Nil(t, claim(uuid.NewString()), "customer recovery cancels the due recheck")
	updated.IdleProbes = nil // older clients omit the field when saving unrelated settings
	updated, err = repo.UpdateConfig(ctx, *updated, updated.Version)
	require.NoError(t, err)
	require.Equal(t, cfg.IdleProbes, updated.IdleProbes)
	updated.IdleProbes = []service.ChannelIdleProbeConfig{}
	_, err = repo.UpdateConfig(ctx, *updated, updated.Version)
	require.NoError(t, err)
	require.Nil(t, claim(uuid.NewString()))
}
