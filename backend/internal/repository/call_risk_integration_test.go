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
	defer func() { require.NoError(t, db.Close()) }()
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
	daily, err := service.ReadAdminCallRisk(ctx, db, service.CallRiskFilter{Scope: "daily"})
	require.NoError(t, err)
	require.Equal(t, all.Requests, daily.Requests)
	require.Nil(t, daily.Signals[0].Evidence[0].Reward)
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

func TestCallRiskReviewQueueAndEscalation(t *testing.T) {
	f := newActivityFixture(t, false, 0)
	second := f.user(service.User{Email: "@example.test", Role: service.RoleAdmin})
	ctx := t.Context()
	db, err := openSQLWithRetry(ctx, integrationDSN, 5*time.Second)
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	db.SetMaxOpenConns(1)
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := db.ExecContext(ctx, q, args...)
		require.NoError(t, err)
	}
	exec(`CREATE TEMP TABLE usage_logs AS SELECT * FROM usage_logs WITH NO DATA`)
	// 120 low-volume shared networks exceed the old global cap. Two additional
	// groups spend identical amounts. Only one of them uses a single model.
	exec(`INSERT INTO pg_temp.usage_logs
 (user_id,api_key_id,group_id,call_source,created_at,billing_type,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,model)
 SELECT $1::bigint+n*10+u,1000+n*10+u,1,convert_to('office'||n,'UTF8'),now()-(25-u*6-k)*interval '1 minute',0,
 CASE WHEN n<=120 THEN 100 ELSE 100000 END,0,0,0,CASE WHEN n=122 AND u=3 AND k=5 THEN 'other' ELSE 'common' END
 FROM generate_series(1,122)n,generate_series(1,3)u,generate_series(1,5)k`, second)
	filter := service.CallRiskFilter{Scope: "daily", ReviewerID: f.actor, Queue: "focus"}
	read := func(queue string) service.CallRiskReport {
		t.Helper()
		v := filter
		v.Queue = queue
		report, err := service.ReadAdminCallRisk(ctx, db, v)
		require.NoError(t, err)
		require.NotNil(t, report.Queue)
		return report
	}
	mark := func(id, action string) error {
		t.Helper()
		return service.ReviewCallRisk(ctx, db, filter, service.CallRiskDecision{ID: id, Action: action})
	}
	require.Empty(t, read("focus").Signals)
	exec(`INSERT INTO pg_temp.usage_logs
 (user_id,api_key_id,group_id,call_source,created_at,billing_type,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,model,actual_cost)
 SELECT $1,n,1,convert_to('origin'||u,'UTF8'),now()-(CASE WHEN n=91 THEN 1 ELSE u END*3+k)*interval '1 minute',0,
 100,0,0,0,'model',0.5 FROM generate_series(91,92)n,generate_series(1,4)u,generate_series(1,2)k`, f.actor)
	first := read("focus")
	require.Equal(t, service.CallRiskQueue{High: 1, Medium: 1, Low: 122}, *first.Queue)
	require.Len(t, first.Signals, 2)
	require.Equal(t, "high", first.Signals[0].Level)
	require.Equal(t, "medium", first.Signals[1].Level)
	require.Equal(t, int64(91), first.Signals[0].KeyID)
	require.Equal(t, 4.0, first.Signals[0].RecentCost)
	require.Positive(t, first.Signals[0].Overlap)
	warnings, err := service.KeyWarnings(ctx, db, f.actor)
	require.NoError(t, err)
	require.Len(t, warnings, 2)
	d := service.CallRiskDecision{ID: warnings[0].ID, Action: "normal"}
	require.ErrorIs(t, service.AcknowledgeKeyWarning(ctx, db, second, d), service.ErrCallRiskChanged)
	require.NoError(t, service.AcknowledgeKeyWarning(ctx, db, f.actor, d))
	require.Equal(t, "normal", read("focus").Signals[0].OwnerDecision)
	remaining, err := service.KeyWarnings(ctx, db, f.actor)
	require.NoError(t, err)
	require.Len(t, remaining, 1)
	require.Equal(t, int64(92), remaining[0].KeyID)
	require.Len(t, read("low").Signals, 100)
	require.Equal(t, 367, first.FlaggedUsers)
	id := first.Signals[0].ID
	require.Len(t, id, 64)
	require.NoError(t, mark(id, "snooze"))
	require.ErrorIs(t, mark(id, "normal"), service.ErrCallRiskChanged)
	handled := read("handled")
	require.Len(t, handled.Signals, 1)
	require.Equal(t, "snooze", handled.Signals[0].Review.Decision)
	require.WithinDuration(t, time.Now().Add(2*time.Hour), handled.Signals[0].Review.ExpiresAt, time.Minute)
	require.Equal(t, 1, handled.High) // raw monitoring is unchanged
	require.Zero(t, handled.Queue.High)
	require.Len(t, read("focus").Signals, 1)
	filter.ReviewerID = second
	require.Len(t, read("focus").Signals, 2)
	require.ErrorIs(t, mark(id, "restore"), service.ErrCallRiskChanged)
	filter.ReviewerID = f.actor
	require.NoError(t, mark(id, "restore"))
	require.ErrorIs(t, mark(id, "restore"), service.ErrCallRiskChanged)
	require.NoError(t, mark(first.Signals[1].ID, "normal"))
	handled = read("handled")
	require.Equal(t, "normal", handled.Signals[0].Review.Decision)
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), handled.Signals[0].Review.ExpiresAt, time.Minute)
	// More traffic from the same members does not reset a review. A stronger
	// pattern on the same origin or any roster change must return to the inbox.
	exec(`UPDATE pg_temp.usage_logs SET input_tokens=input_tokens+1000 WHERE user_id>=$1::bigint+1221`, second)
	require.Equal(t, 1, read("focus").Queue.Handled)
	exec(`UPDATE pg_temp.usage_logs SET created_at=now()-interval '1 minute' WHERE api_key_id=92`)
	updated := read("focus")
	require.Equal(t, 2, updated.Queue.High)
	require.Empty(t, read("handled").Signals)
	require.ErrorIs(t, mark(first.Signals[1].ID, "normal"), service.ErrCallRiskChanged)
	require.NoError(t, mark(id, "snooze"))
	exec(`UPDATE call_risk_reviews SET expires_at=now()-interval '1 second' WHERE reviewer_id=$1`, f.actor)
	require.Len(t, read("focus").Signals, 2)
	require.NoError(t, mark(id, "normal"))
	exec(`UPDATE pg_temp.usage_logs SET call_source='changed' WHERE api_key_id=91 AND call_source='origin1'`)
	require.Equal(t, 2, read("focus").Queue.High)
	require.ErrorIs(t, mark(id, "snooze"), service.ErrCallRiskChanged)
	require.Equal(t, int64(0), f.summary(f.inviter).Usable)
}

func TestCallRiskObservationDays(t *testing.T) {
	ctx := t.Context()
	db, err := openSQLWithRetry(ctx, integrationDSN, 5*time.Second)
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, `CREATE TEMP TABLE audit_logs(action text,status_code int,created_at timestamptz,extra jsonb)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO audit_logs
 SELECT 'admin.risk_control.calls.read',code,now()-n*interval '1 day',
   jsonb_build_object('risk_sample',sample,'risk_high',h,'risk_medium',m,'risk_low',l,'risk_coverage',c)
 FROM (VALUES(0,'daily/0/0',1,3,7,92,200),(0,'daily/0/0',1,3,7,92,200),
 (0,'daily/0/0',2,1,33,99,200),(0,'daily/0/0',8,9,10,99,500),(0,'daily/3/0',9,9,0,100,200),
 (0,'activity/0/8',7,8,1,82,200),(2,'daily/0/0',0,0,4,91,200),(7,'daily/0/0',9,9,5,90,200))
 AS t(n,sample,h,m,l,c,code)`)
	require.NoError(t, err)
	filter := service.CallRiskFilter{Scope: "daily", ReviewerID: 7}
	days, err := service.ReadCallRiskObservations(ctx, db, filter)
	require.NoError(t, err)
	require.Len(t, days, 7)
	require.Nil(t, days[0].SampledAt)
	require.NotNil(t, days[4].SampledAt)
	require.Equal(t, 4, days[4].Low)
	require.Nil(t, days[5].SampledAt)
	require.Equal(t, 1, days[6].High)
	require.Equal(t, 3, days[6].Medium)
	require.Equal(t, 7, days[6].Low)
	require.Equal(t, 92, days[6].Coverage)
	filter.CampaignID = 8
	_, err = service.ReadCallRiskObservations(ctx, db, filter)
	require.ErrorIs(t, err, service.ErrCallRiskFilter)
	filter.Scope = "activity"
	days, err = service.ReadCallRiskObservations(ctx, db, filter)
	require.NoError(t, err)
	require.Equal(t, 7, days[6].High)
}

func TestCallRiskRotationChecksActualGrants(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	db, err := openSQLWithRetry(ctx, integrationDSN, 5*time.Second)
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, `CREATE TEMP TABLE usage_logs AS SELECT * FROM usage_logs WITH NO DATA`)
	require.NoError(t, err)
	var members []int64
	for i := 0; i < 3; i++ {
		uid := f.earn(i + 2)
		members = append(members, uid)
		key := f.create(uid)
		_, err = db.ExecContext(ctx, `INSERT INTO pg_temp.usage_logs
   (user_id,api_key_id,group_id,call_source,created_at,billing_type,input_tokens,output_tokens,cache_creation_tokens,cache_read_tokens,model)
   SELECT $1,$2,$3,'demo'::bytea,now()-($4::int-k)*interval '1 minute',2,1800000,0,0,0,'model-'||$4::int
   FROM generate_series(1,5) k`, uid, key.ID, f.group, 26-6*i)
		require.NoError(t, err)
	}
	filter := service.CallRiskFilter{Scope: "activity", CampaignID: f.id, ReviewerID: f.actor, Queue: "focus"}
	read := func() service.CallRiskSignal {
		t.Helper()
		report, err := service.ReadAdminCallRisk(ctx, db, filter)
		require.NoError(t, err)
		require.Len(t, report.Signals, 1)
		return report.Signals[0]
	}
	_, err = db.ExecContext(ctx, `UPDATE activity_grants SET state='frozen' WHERE campaign_id=$1 AND user_id=$2`, f.id, members[0])
	require.NoError(t, err)
	initial := read()
	require.Equal(t, 3, initial.Rotation)
	require.Zero(t, initial.NearLimit)
	require.False(t, initial.SameModel)
	require.Equal(t, "medium", initial.Level)
	require.NoError(t, service.ReviewCallRisk(ctx, db, filter, service.CallRiskDecision{ID: initial.ID, Action: "normal"}))
	hidden, err := service.ReadAdminCallRisk(ctx, db, filter)
	require.NoError(t, err)
	require.Empty(t, hidden.Signals)
	require.Equal(t, 1, hidden.Queue.Handled)
	_, err = db.ExecContext(ctx, `UPDATE activity_grants SET used=tokens*9/10 WHERE campaign_id=$1 AND user_id IN ($2,$3)`, f.id, members[1], members[2])
	require.NoError(t, err)
	signal := read()
	require.Equal(t, "high", signal.Level)
	require.Equal(t, 2, signal.NearLimit)
	require.NotEqual(t, initial.ID, signal.ID)
	require.Equal(t, members[0], signal.Evidence[0].UserID)
	require.False(t, signal.Evidence[0].NearLimit)
	require.True(t, signal.Evidence[1].NearLimit)
	require.Equal(t, int64(1000000), signal.Evidence[1].Reward.Available)
	raw, err := json.Marshal(signal)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "model-")
	require.NotContains(t, string(raw), "demo")
	monitor, err := service.ReadCallRisk(ctx, db, service.CallRiskFilter{Scope: "activity", CampaignID: f.id})
	require.NoError(t, err)
	require.Equal(t, 1, monitor.High)
	require.Nil(t, monitor.Queue)
	require.Empty(t, monitor.Signals[0].ID)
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
	regular := read(service.CallRiskFilter{Scope: "daily", GroupID: f.group})
	require.Equal(t, int64(1200), regular.Tokens)
	require.Equal(t, int64(3), regular.Requests)
	require.Equal(t, 1, regular.Shared)
	require.Zero(t, regular.Signals[0].CampaignID)
	require.Zero(t, regular.Clusters)
	require.Nil(t, regular.Signals[0].Evidence[0].Reward)
	admin, err := service.ReadAdminCallRisk(ctx, integrationDB, service.CallRiskFilter{Scope: "activity", CampaignID: f.id})
	require.NoError(t, err)
	for _, e := range admin.Signals[0].Evidence {
		require.NotNil(t, e.Reward)
		require.Equal(t, int64(10_000_000), e.Reward.Available)
		require.Len(t, e.Reward.GrantIDs, 1)
		require.Positive(t, e.Minutes)
		require.Less(t, e.Minutes, 1<<30)
	}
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

func TestCallRiskFreezeOnlyCurrentRewardsAndWarnOwner(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	friend := f.earn(2)
	f.earn(3)
	k := f.create(f.inviter)
	key2 := f.create(f.inviter)
	account := mustCreateAccount(t, testEntClient(t), &service.Account{Name: uuid.NewString()})
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM usage_logs WHERE account_id=$1", account.ID)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM accounts WHERE id=$1", account.ID)
		require.NoError(t, err)
	})
	repo := NewUsageLogRepository(testEntClient(t), integrationDB)
	read := func() *service.CallRewardBalance {
		t.Helper()
		r, err := service.ReadAdminCallRisk(ctx, integrationDB, service.CallRiskFilter{Scope: "activity", CampaignID: f.id})
		require.NoError(t, err)
		require.Len(t, r.Signals, 1)
		require.Equal(t, "many_sources", r.Signals[0].Kind)
		return r.Signals[0].Evidence[0].Reward
	}
	warnings := func(uid int64) []service.ActivityFreezeWarning {
		t.Helper()
		result, err := f.FreezeWarnings(ctx, uid)
		require.NoError(t, err)
		return result
	}
	d := service.ActivityDecision{UserID: f.inviter, Reason: "private admin note", Decision: "freeze_balance", WarningKind: "many_sources", GrantIDs: []int64{f.progress(f.inviter).Grants[0].ID}}
	require.ErrorIs(t, f.Decide(ctx, f.id, f.actor, d), service.ErrActivityReview)
	for i := 0; i < 8; i++ {
		ok, err := repo.Create(ctx, &service.UsageLog{UserID: k.UserID, APIKeyID: k.ID, GroupID: k.GroupID, AccountID: account.ID, RequestID: uuid.NewString(), Model: "risk-test", BillingType: service.BillingTypeActivity,
			CallSource: []byte{byte(i%4 + 1)}, InputTokens: 200, CreatedAt: time.Now().Add(-time.Duration(i+1) * time.Minute)})
		require.NoError(t, err)
		require.True(t, ok)
	}
	before := read()
	require.Len(t, before.GrantIDs, 2)
	require.Equal(t, int64(25_000_000), before.Available)
	d.GrantIDs = before.GrantIDs
	d.WarningKind = "shared_source"
	require.ErrorIs(t, f.Decide(ctx, f.id, f.actor, d), service.ErrActivityReview)
	d.WarningKind = "many_sources"
	require.ErrorIs(t, f.Decide(ctx, f.id, f.inviter, d), service.ErrActivityInvalid)
	f.earn(4)
	require.ErrorIs(t, f.Decide(ctx, f.id, f.actor, d), service.ErrActivityReview)
	require.Empty(t, warnings(f.inviter))
	require.Equal(t, int64(40_000_000), f.summary(f.inviter).Usable)
	d.GrantIDs = read().GrantIDs
	require.Len(t, d.GrantIDs, 3)
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- f.Decide(ctx, f.id, f.actor, d) }()
	}
	err1, err2 := <-results, <-results
	if err1 != nil {
		err1, err2 = err2, err1
	}
	require.NoError(t, err1)
	require.ErrorIs(t, err2, service.ErrActivityReview)
	after := read()
	require.Empty(t, after.GrantIDs)
	require.Equal(t, int64(40_000_000), after.Frozen)
	require.Zero(t, after.Available)
	require.Equal(t, after.Frozen, f.summary(f.inviter).Frozen)
	require.Equal(t, int64(10_000_000), f.summary(friend).Usable)
	for _, key := range []*service.APIKey{k, key2} {
		require.ErrorIs(t, f.billing.CheckBillingEligibility(ctx, key.User, key, key.Group, nil, key.Group.Platform), service.ErrActivityAllowance)
	}
	var audits int
	require.NoError(t, integrationDB.QueryRow("SELECT count(*) FROM activity_reviews WHERE campaign_id=$1 AND warning_kind='many_sources' AND decision='freeze'", f.id).Scan(&audits))
	require.Equal(t, 3, audits)
	list := warnings(f.inviter)
	require.Len(t, list, 1)
	w := list[0]
	require.Equal(t, f.id, w.CampaignID)
	require.Equal(t, after.Frozen, w.Tokens)
	require.Equal(t, d.WarningKind, w.Kind)
	raw, err := json.Marshal(list)
	require.NoError(t, err)
	for _, hidden := range []string{"private admin note", "reviewer_id", "grant_id", "user_id", "evidence", "inviter_id"} {
		require.NotContains(t, string(raw), hidden)
	}
	require.Empty(t, warnings(friend))
	require.ErrorIs(t, f.ReadFreezeWarning(ctx, f.id, friend, w.ID), service.ErrActivityMissing)
	require.ErrorIs(t, f.ReadFreezeWarning(ctx, f.id+1, f.inviter, w.ID), service.ErrActivityMissing)
	require.NoError(t, f.ReadFreezeWarning(ctx, f.id, f.inviter, w.ID))
	require.Empty(t, warnings(f.inviter))
	require.Zero(t, f.summary(f.inviter).Usable)
	one := service.ActivityDecision{UserID: f.inviter, GrantID: d.GrantIDs[0], Decision: "unfreeze", Reason: "checked"}
	require.NoError(t, f.Decide(ctx, f.id, f.actor, one))
	require.Equal(t, int64(10_000_000), f.summary(f.inviter).Usable)
	d.GrantIDs = read().GrantIDs
	require.NoError(t, f.Decide(ctx, f.id, f.actor, d))
	require.NoError(t, f.ReadFreezeWarning(ctx, f.id, f.inviter, w.ID))
	require.Len(t, warnings(f.inviter), 1)
	require.NoError(t, f.Decide(ctx, f.id, f.actor, one))
	require.Empty(t, warnings(f.inviter))
	one.Decision = "freeze"
	require.NoError(t, f.Decide(ctx, f.id, f.actor, one))
	require.Empty(t, warnings(f.inviter))
}
