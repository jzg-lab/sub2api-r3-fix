//go:build integration

package repository

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type activityKeyFixture struct {
	*activityFixture
	keys    *service.APIKeyService
	billing *service.BillingCacheService
	usage   service.UsageBillingBatchRepository
}

func newActivityKeyFixture(t *testing.T) *activityKeyFixture {
	t.Helper()
	f := newActivityFixture(t, true, 0)
	c, db := testEntClient(t), integrationDB
	cfg := &config.Config{}
	kr := NewAPIKeyRepository(c, db)
	users := NewUserRepository(c, db)
	billing := service.ProvideBillingCacheService(service.NewTeamGate(db), f.ActivityService, nil, users, nil, kr, nil, nil, cfg, nil)
	keys := service.ProvideAPIKeyService(kr, users, NewGroupRepository(c, db), nil, nil, nil, cfg, billing, nil)
	t.Cleanup(func() {
		billing.Stop()
		for _, query := range []string{
			"DELETE FROM usage_billing_dedup WHERE api_key_id IN (SELECT id FROM api_keys WHERE activity_campaign_id=$1)",
			"DELETE FROM api_keys WHERE activity_campaign_id=$1",
		} {
			_, err := db.Exec(query, f.id)
			require.NoError(t, err)
		}
	})
	return &activityKeyFixture{f, keys, billing, NewUsageBillingRepository(c, db)}
}

func (f *activityKeyFixture) earn(n int) int64 {
	f.t.Helper()
	u := f.register(activityBrowser(n))
	require.NoError(f.t, f.Unlock(f.t.Context(), f.id, u, activityBrowser(n), true))
	return u
}
func (f *activityKeyFixture) create(uid int64) *service.APIKey {
	t, ctx := f.t, f.t.Context()
	t.Helper()
	id, err := f.keys.CreateActivityKey(ctx, uid, f.id, service.ActivityKeyOptions{})
	require.NoError(t, err)
	k, err := f.keys.GetByID(ctx, id)
	require.NoError(t, err)
	require.True(t, k.IsActivity())
	require.Nil(t, k.Activity)
	key, err := f.keys.GetByKey(ctx, k.Key)
	require.NoError(t, err)
	require.True(t, key.ActivityGroupAllowed())
	require.Equal(t, uid, key.UserID)
	require.Equal(t, f.group, key.Activity.GroupID)
	require.Equal(t, f.id, key.Activity.CampaignID)
	return key
}
func activityCmd(k *service.APIKey, n int) *service.UsageBillingCommand {
	return &service.UsageBillingCommand{RequestID: uuid.NewString(), UserID: k.UserID, APIKeyID: k.ID, Activity: k.Activity, BillingType: service.BillingTypeActivity, InputTokens: n}
}

func TestActivityKeyEligibilityAndIsolation(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	_, err := f.keys.CreateActivityKey(ctx, f.inviter, f.id, service.ActivityKeyOptions{})
	require.ErrorIs(t, err, service.ErrActivityAllowance)
	uid := f.earn(2)
	k := f.create(uid)
	require.Zero(t, k.User.Balance)
	require.Equal(t, int64(10_000_000), k.Activity.Remaining)
	require.False(t, k.User.CanBindGroup(f.group, true))
	require.False(t, service.CanUseGatewayFallbackGroup(service.WithGatewayGroupAccess(ctx, k), &service.Group{ID: f.group + 1, Status: "active"}))
	sub, err := (*service.SubscriptionService)(nil).ResolveBillingSubscription(ctx, k)
	require.NoError(t, err)
	require.Nil(t, sub)
	check := func() error { return f.billing.CheckBillingEligibility(ctx, k.User, k, k.Group, nil, k.Group.Platform) }
	require.NoError(t, check())
	require.ErrorIs(t, f.billing.CheckBillingEligibility(ctx, k.User, k, k.Group, &service.UserSubscription{}, k.Group.Platform), service.ErrActivityAllowance)
	_, err = f.keys.Create(ctx, uid, service.CreateAPIKeyRequest{Name: "private", GroupID: &f.group})
	require.ErrorIs(t, err, service.ErrGroupNotAllowed)
	ordinary := "balance"
	amount := 10.0
	for _, change := range []service.UpdateAPIKeyRequest{{BillingSource: &ordinary}, {GroupID: &f.group}, {GroupIDs: []int64{f.group}}, {Quota: &amount}, {RateLimit5h: &amount}} {
		_, err = f.keys.Update(ctx, k.ID, uid, change)
		require.ErrorIs(t, err, service.ErrActivityForbidden)
	}
	name := "renamed"
	updated, err := f.keys.Update(ctx, k.ID, uid, service.UpdateAPIKeyRequest{Name: &name})
	require.NoError(t, err)
	require.True(t, updated.IsActivity())
	require.Equal(t, name, updated.Name)
	lot := f.progress(uid).Grants[0]
	for _, action := range []string{"freeze", "unfreeze", "revoke"} {
		require.NoError(t, f.Decide(ctx, f.id, f.actor, service.ActivityDecision{Decision: action, GrantID: lot.ID, UserID: uid, Reason: "verify"}))
		if action == "unfreeze" {
			require.NoError(t, check())
			continue
		}
		require.ErrorIs(t, check(), service.ErrActivityAllowance)
		reread, err := f.keys.GetByKey(ctx, k.Key)
		require.NoError(t, err)
		require.Zero(t, reread.Activity.Remaining)
		_, err = f.keys.CreateActivityKey(ctx, uid, f.id, service.ActivityKeyOptions{})
		require.ErrorIs(t, err, service.ErrActivityAllowance)
	}
}

func TestActivityHideBlocksNewInvitesAndKeepsExistingAwards(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	existing := f.earn(2)
	key := f.create(existing)
	waiting := f.register(activityBrowser(3))
	outsider := f.user(service.User{Email: "@qq.com"})
	hide, err := f.Change(ctx, f.actor, f.id, service.ActivityChange{Revision: 2, Action: "hide"})
	require.NoError(t, err)
	require.True(t, hide.Hidden)
	require.Equal(t, "active", hide.Phase)
	require.True(t, f.budget(20_000_000, 0).Hidden)
	for _, uid := range []int64{outsider, existing, waiting} {
		list, err := f.List(ctx, uid, false)
		require.NoError(t, err)
		for _, item := range list.Items {
			require.NotEqual(t, f.id, item.ID)
		}
		if uid == outsider {
			require.Empty(t, list.Rewards)
		} else {
			require.Len(t, list.Rewards, 1)
			require.Equal(t, f.id, list.Rewards[0].ID)
		}
	}
	admin, err := f.List(ctx, f.actor, true)
	require.NoError(t, err)
	require.Contains(t, admin.Items, hide)
	require.Empty(t, admin.Rewards)
	_, err = f.Public(ctx, f.id)
	require.ErrorIs(t, err, service.ErrActivityMissing)
	valid, err := f.ValidInvite(ctx, f.id, f.code)
	require.NoError(t, err)
	require.False(t, valid)
	_, err = f.Progress(ctx, f.id, outsider)
	require.ErrorIs(t, err, service.ErrActivityMissing)
	require.ErrorIs(t, f.Join(ctx, f.id, outsider, activityBrowser(4)), service.ErrActivityMissing)
	require.ErrorIs(t, f.Join(ctx, f.id, existing, activityBrowser(2)), service.ErrActivityMissing)
	require.ErrorIs(t, f.RecordSignup(ctx, service.ActivitySignup{CampaignID: f.id, Code: f.code, Client: activityBrowser(4)}, outsider, true), service.ErrActivityMissing)
	require.Empty(t, f.progress(f.inviter).Code)
	require.True(t, f.progress(waiting).CanUnlock)
	require.NoError(t, f.Unlock(ctx, f.id, waiting, activityBrowser(3), false))
	require.Equal(t, "review", f.progress(waiting).State)
	require.NoError(t, f.decide(waiting, "approve"))
	require.Equal(t, int64(10_000_000), f.create(waiting).Activity.Remaining)
	charge, err := f.usage.Apply(ctx, activityCmd(key, 144))
	require.NoError(t, err)
	require.Equal(t, int64(144), charge.ActivityTokensDebited)
	require.Equal(t, int64(144), f.progress(existing).Grants[0].Used)
	f.budget(45_000_000, 0)
	show, err := f.Change(ctx, f.actor, f.id, service.ActivityChange{Revision: hide.Revision, Action: "show"})
	require.NoError(t, err)
	require.False(t, show.Hidden)
	shown, err := f.List(ctx, waiting, false)
	require.NoError(t, err)
	require.Len(t, shown.Rewards, 1)
	require.Equal(t, f.id, shown.Rewards[0].ID)
	require.Contains(t, shown.Items, show)
	valid, err = f.ValidInvite(ctx, f.id, f.code)
	require.NoError(t, err)
	require.True(t, valid)
	require.Equal(t, f.code, f.progress(f.inviter).Code)
	require.NoError(t, f.Join(ctx, f.id, outsider, activityBrowser(4)))
}

func TestActivityKeyBillingOrderAndDedup(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	child := f.earn(2)
	f.earn(3)
	k := f.create(f.inviter)
	require.Equal(t, int64(25_000_000), k.Activity.Remaining)
	lots := f.progress(f.inviter).Grants
	require.Len(t, lots, 2)
	// Force the second lot to expire first, independent of insertion order.
	_, err := integrationDB.Exec("UPDATE activity_grants SET expires_at=now()+interval '10 minutes' WHERE id=$1", lots[1].ID)
	require.NoError(t, err)
	cmd := activityCmd(k, 15_000_000)
	cmd.CacheCreationTokens, cmd.CacheReadTokens, cmd.OutputTokens = 10, 100, 1000
	result, err := f.usage.Apply(ctx, cmd)
	require.NoError(t, err)
	require.True(t, result.Applied)
	require.Nil(t, result.NewBalance)
	require.Equal(t, int64(15_001_060), result.ActivityTokensDebited)
	fresh, err := f.keys.GetByKey(ctx, k.Key)
	require.NoError(t, err)
	require.Equal(t, int64(9_998_940), fresh.Activity.Remaining)
	items, _, err := f.keys.List(ctx, f.inviter, pagination.PaginationParams{Page: 1, PageSize: 20}, service.APIKeyListFilters{})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.NotNil(t, items[0].ActivitySummary)
	require.Nil(t, items[0].Activity)
	require.Equal(t, f.id, items[0].ActivitySummary.CampaignID)
	require.Equal(t, fresh.Activity.Remaining, items[0].ActivitySummary.Remaining)
	require.NotNil(t, items[0].ActivitySummary.NextExpiry)
	summary := f.summary(f.inviter)
	require.Equal(t, items[0].ActivitySummary.Remaining, summary.Usable)
	require.True(t, items[0].ActivitySummary.NextExpiry.Equal(*summary.NextExpiry))
	require.Equal(t, result.ActivityTokensDebited, summary.Used)
	require.Equal(t, int64(25_000_000), summary.Granted)
	require.Equal(t, 2, summary.Invited)
	require.Equal(t, 1, f.progress(f.inviter).KeyCount)
	cmd.Activity = fresh.Activity
	cmd.RequestFingerprint = ""
	duplicate, err := f.usage.Apply(ctx, cmd)
	require.NoError(t, err)
	require.False(t, duplicate.Applied)
	cmd.InputTokens++
	cmd.RequestFingerprint = ""
	_, err = f.usage.Apply(ctx, cmd)
	require.ErrorIs(t, err, service.ErrUsageBillingRequestConflict)
	after := f.progress(f.inviter).Grants
	require.Equal(t, lots[1].ID, after[0].ID)
	require.Equal(t, after[0].Tokens, after[0].Used)
	require.Equal(t, int64(1060), after[1].Used)
	require.Zero(t, f.progress(child).Grants[0].Used)
	for _, change := range []func(*service.UsageBillingCommand){
		func(c *service.UsageBillingCommand) { c.BalanceCost = 1 },
		func(c *service.UsageBillingCommand) { c.TeamCost = 1 },
		func(c *service.UsageBillingCommand) { c.SubscriptionCost = 1 },
		func(c *service.UsageBillingCommand) { c.UserID = child },
		func(c *service.UsageBillingCommand) { c.BillingType = service.BillingTypeBalance },
		func(c *service.UsageBillingCommand) { c.Activity = nil },
		func(c *service.UsageBillingCommand) { c.Activity.GroupID++ },
		func(c *service.UsageBillingCommand) { c.Activity.CampaignID++ },
		func(c *service.UsageBillingCommand) { c.InputTokens = -1 },
	} {
		req := activityCmd(k, 1)
		a := *k.Activity
		req.Activity = &a
		change(req)
		_, err = f.usage.Apply(ctx, req)
		require.ErrorIs(t, err, service.ErrUsageBillingRequestConflict)
	}
	require.Equal(t, after, f.progress(f.inviter).Grants)
}

func TestActivitySummaryExcludesUnavailableTokens(t *testing.T) {
	f := newActivityKeyFixture(t)
	f.earn(2)
	f.earn(3)
	lots := f.progress(f.inviter).Grants
	require.Len(t, lots, 2)
	_, err := integrationDB.Exec("UPDATE activity_grants SET used=12,held=15 WHERE id=$1", lots[0].ID)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE activity_grants SET granted_at=now()-interval '2 days',expires_at=now()-interval '1 day',used=10 WHERE id=$1", lots[1].ID)
	require.NoError(t, err)
	s := f.summary(f.inviter)
	require.Equal(t, lots[0].Tokens-27, s.Usable)
	require.Equal(t, int64(22), s.Used)
	require.True(t, lots[0].ExpiresAt.Equal(*s.NextExpiry))
	// A held request must settle before an administrator can revoke the lot.
	_, err = integrationDB.Exec("UPDATE activity_grants SET held=0 WHERE id=$1", lots[0].ID)
	require.NoError(t, err)
	for _, action := range []string{"freeze", "revoke"} {
		require.NoError(t, f.Decide(t.Context(), f.id, f.actor, service.ActivityDecision{
			Decision: action, GrantID: lots[0].ID, UserID: f.inviter, Reason: "verify",
		}))
		s = f.summary(f.inviter)
		require.Zero(t, s.Usable)
		require.Nil(t, s.NextExpiry)
		require.Equal(t, int64(22), s.Used)
	}
}

func TestActivityConcurrentKeysCapAndExpiry(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	uid := f.earn(2)
	keys := []*service.APIKey{f.create(uid), f.create(uid)}
	_, err := integrationDB.Exec("UPDATE users SET balance=123 WHERE id=$1", uid)
	require.NoError(t, err)
	const workers = 16
	var wg sync.WaitGroup
	var errs [workers]error
	var res [workers]*service.UsageBillingApplyResult
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := activityCmd(keys[i%2], 1_600_000)
			cmd.RequestID = fmt.Sprintf("activity-%d-%d", f.id, i)
			res[i], errs[i] = f.usage.Apply(ctx, cmd)
		}()
	}
	wg.Wait()
	var total int64
	for i := range workers {
		require.NoError(t, errs[i])
		require.True(t, res[i].Applied)
		total += res[i].ActivityTokensDebited
	}
	require.Equal(t, int64(10_000_000), total)
	require.Equal(t, total, f.progress(uid).Grants[0].Used)
	metrics, err := f.Monitor(ctx, f.id)
	require.NoError(t, err)
	require.Equal(t, int64(workers*1_600_000), metrics.DueTokens)
	require.Equal(t, total, metrics.DebitedTokens)
	require.Equal(t, metrics.DueTokens-total, metrics.ShortfallTokens)
	require.Zero(t, metrics.SavedTokens)
	var balance float64
	require.NoError(t, integrationDB.QueryRow("SELECT balance FROM users WHERE id=$1", uid).Scan(&balance))
	require.Equal(t, 123.0, balance)
	for _, key := range keys {
		require.ErrorIs(t, f.billing.CheckBillingEligibility(ctx, key.User, key, key.Group, nil, ""), service.ErrActivityAllowance)
	}
	// An earlier admission may finish after expiry/deletion. A subsequent
	// grant must not pay for it.
	k := f.create(f.inviter)
	lot := f.progress(f.inviter).Grants[0]
	_, err = integrationDB.Exec("UPDATE activity_grants SET granted_at=now()-interval '25 hours',expires_at=$1 WHERE id=$2", k.Activity.AdmittedAt.Add(time.Microsecond), lot.ID)
	require.NoError(t, err)
	require.ErrorIs(t, f.billing.CheckBillingEligibility(ctx, k.User, k, k.Group, nil, ""), service.ErrActivityAllowance)
	f.earn(3)
	require.NoError(t, f.keys.Delete(ctx, k.ID, k.UserID))
	result, err := f.usage.Apply(ctx, activityCmd(k, 20_000_000))
	require.NoError(t, err)
	require.Equal(t, int64(10_000_000), result.ActivityTokensDebited)
	newer := f.create(f.inviter)
	require.Equal(t, int64(15_000_000), newer.Activity.Remaining)
}

func TestActivityReportedUsageAndAccountCosts(t *testing.T) {
	ctx, client := t.Context(), testEntClient(t)
	f := newActivityKeyFixture(t)
	key := f.create(f.earn(2))
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString()})
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM usage_logs WHERE api_key_id=$1", key.ID)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM accounts WHERE id=$1", account.ID)
		require.NoError(t, err)
	})
	before, err := f.Monitor(ctx, f.id)
	require.NoError(t, err)
	require.Nil(t, before.EstimatedCost)
	repo := NewUsageLogRepository(client, integrationDB)
	rate, price := 0.5, 0.12
	log := service.UsageLog{UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID, RequestID: uuid.NewString(), GroupID: key.GroupID, Model: "model-test",
		CreatedAt: time.Now(), BillingType: service.BillingTypeActivity, InputTokens: 96, CacheReadTokens: 32, OutputTokens: 16, ReasoningTokens: 4,
		TotalCost: 1, RateMultiplier: 2, AccountRateMultiplier: &rate, AccountStatsCost: &price}
	_, err = repo.Create(ctx, &log)
	require.NoError(t, err)
	cmd := activityCmd(key, log.InputTokens)
	cmd.RequestID, cmd.CacheReadTokens, cmd.OutputTokens = log.RequestID, log.CacheReadTokens, log.OutputTokens
	_, err = f.usage.Apply(ctx, cmd)
	require.NoError(t, err)
	// A second upstream omitted token counts and the custom account price.
	_, err = repo.Create(ctx, &service.UsageLog{UserID: key.UserID, APIKeyID: key.ID, AccountID: account.ID, RequestID: uuid.NewString(),
		GroupID: key.GroupID, Model: "model-test", CreatedAt: time.Now(), BillingType: service.BillingTypeActivity, TotalCost: 0.03, RateMultiplier: 1})
	require.NoError(t, err)
	// Soft deletion cannot erase the campaign's statistics.
	require.NoError(t, f.keys.Delete(ctx, key.ID, key.UserID))
	m, err := f.Monitor(ctx, f.id)
	require.NoError(t, err)
	require.Equal(t, int64(2), m.Requests)
	require.Equal(t, int64(128), m.Used)
	require.Equal(t, int64(144), m.LoggedTokens)
	require.Zero(t, m.LogExcess)
	require.Equal(t, int64(16), m.SavedTokens)
	require.Equal(t, m.Used, m.DebitedTokens)
	require.Equal(t, m.DebitedTokens, m.DueTokens)
	require.Zero(t, m.ShortfallTokens)
	read, err := repo.GetByID(ctx, log.ID)
	require.NoError(t, err)
	require.NotNil(t, read.ActivityCharge)
	require.Equal(t, int64(144), read.ActivityCharge.Raw)
	require.Equal(t, int64(128), read.ActivityCharge.Debited)
	require.Equal(t, int64(5000), read.ActivityCharge.Rates.CacheRead)
	require.Equal(t, int64(1), m.ZeroTokenRequests)
	require.Equal(t, int64(1), m.PriceFallbacks)
	require.NotNil(t, m.EstimatedCost)
	require.InDelta(t, 0.09, *m.EstimatedCost, 1e-8)
	linked, err := f.GroupBenefits(ctx, f.group)
	require.NoError(t, err)
	require.Len(t, linked, 1)
	require.InDelta(t, 2.03, *linked[0].SiteCredits, 1e-8)
	require.InDelta(t, 0.25, *linked[0].CacheHit, 1e-8)
}

func TestActivityBenefitKeyForm(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	uid := f.earn(2)
	f.earn(3)
	expiry := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	opts := service.ActivityKeyOptions{Name: "  Demo & test ", IPWhitelist: []string{"192.0.2.0/24"}, IPBlacklist: []string{"192.0.2.42"}, ExpiresAt: &expiry}
	pick := func(user int64) []service.ActivityBenefit {
		got, err := f.Benefits(ctx, user, false, service.ActivityBenefitFilter{State: "active", UserID: f.inviter})
		require.NoError(t, err)
		return got.Items
	}
	require.Empty(t, pick(f.actor))
	rows := pick(uid)
	require.Len(t, rows, 1)
	require.Equal(t, int64(10_000_000), rows[0].Usable)
	require.Equal(t, rows[0].Usable, rows[0].Expiring)
	require.Empty(t, rows[0].Keys)
	other := pick(f.inviter)
	require.Len(t, other, 1)
	require.Equal(t, int64(25_000_000), other[0].Granted)
	id, err := f.keys.CreateActivityKey(ctx, uid, f.id, opts)
	require.NoError(t, err)
	key, err := f.keys.GetByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "Demo &amp; test", key.Name)
	require.Equal(t, opts.IPWhitelist, key.IPWhitelist)
	require.Equal(t, opts.IPBlacklist, key.IPBlacklist)
	require.True(t, key.ExpiresAt.Equal(expiry))
	require.Equal(t, f.group, *key.GroupID)
	f.create(uid)
	all, err := f.Benefits(ctx, uid, false, service.ActivityBenefitFilter{})
	require.NoError(t, err)
	require.Len(t, all.Items, 1)
	require.Equal(t, rows[0].Usable, all.Items[0].Usable)
	require.Contains(t, string(all.Items[0].Keys), "Demo &amp; test")
	require.NotContains(t, string(all.Items[0].Keys), key.Key)
	past := time.Now().Add(-time.Minute)
	for _, bad := range []service.ActivityKeyOptions{{Name: " "}, {Name: "foo", IPWhitelist: []string{"oops"}}, {Name: "foo", ExpiresAt: &past}} {
		_, err = f.keys.CreateActivityKey(ctx, uid, f.id, bad)
		require.Error(t, err)
	}
	_, err = integrationDB.Exec("UPDATE groups SET status='inactive' WHERE id=$1", f.group)
	require.NoError(t, err)
	require.Empty(t, pick(uid))
	_, err = f.keys.CreateActivityKey(ctx, uid, f.id, opts)
	require.ErrorIs(t, err, service.ErrActivityAllowance)
	_, err = integrationDB.Exec("UPDATE groups SET status='active' WHERE id=$1", f.group)
	require.NoError(t, err)
	_, err = f.Change(ctx, f.actor, f.id, service.ActivityChange{Revision: 2, Action: "hide"})
	require.NoError(t, err)
	require.Empty(t, pick(uid))
	_, err = f.keys.CreateActivityKey(ctx, uid, f.id, opts)
	require.ErrorIs(t, err, service.ErrActivityAllowance)
	f.create(uid)
	_, err = f.keys.CreateActivityKey(ctx, uid, f.id, service.ActivityKeyOptions{VisibleOnly: true})
	require.ErrorIs(t, err, service.ErrActivityAllowance)
	admin, err := f.Benefits(ctx, f.actor, true, service.ActivityBenefitFilter{Page: 1, CampaignID: f.id, UserID: uid})
	require.NoError(t, err)
	require.Equal(t, 1, admin.Total)
	require.Empty(t, admin.Items[0].Keys)
	ids, err := f.BenefitGroupIDs(ctx)
	require.NoError(t, err)
	var groupIDs []int64
	require.NoError(t, json.Unmarshal(ids, &groupIDs))
	require.Contains(t, groupIDs, f.group)
	linked, err := f.GroupBenefits(ctx, f.group)
	require.NoError(t, err)
	require.Len(t, linked, 1)
	require.Equal(t, int64(3), linked[0].Holders)
	require.Equal(t, f.id, linked[0].CampaignID)
	require.Equal(t, int64(45_000_000), linked[0].Issued)
}

func TestActivityLegacyAndInconsistentUsage(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	// Model a campaign published before configurable metering existed.
	_, err := integrationDB.Exec("UPDATE activity_campaigns SET settings=settings-'metering' WHERE id=$1", f.id)
	require.NoError(t, err)
	uid := f.earn(2)
	key := f.create(uid)
	require.Nil(t, key.Activity.Metering)
	opt, err := f.Benefits(ctx, uid, false, service.ActivityBenefitFilter{State: "active"})
	require.NoError(t, err)
	require.Len(t, opt.Items, 1)
	require.Nil(t, opt.Items[0].Metering)
	cmd := activityCmd(key, 10000)
	cmd.CacheReadTokens = 80000
	cmd.OutputTokens = 2000
	got, err := f.usage.Apply(ctx, cmd)
	require.NoError(t, err)
	require.Equal(t, int64(92000), got.ActivityTokensDebited)
	for _, issue := range []string{"missing", "inconsistent"} {
		next := activityCmd(key, 0)
		if issue == "inconsistent" {
			next.CacheReadTokens = 10
			next.ActivityUsageInconsistent = true
		}
		result, err := f.usage.Apply(ctx, next)
		require.NoError(t, err)
		require.Zero(t, result.ActivityTokensDebited)
		var saved string
		require.NoError(t, integrationDB.QueryRow("select issue from activity_token_charges where request_id=$1 and api_key_id=$2", next.RequestID, key.ID).Scan(&saved))
		require.Equal(t, issue, saved)
	}
	require.Equal(t, int64(92000), f.summary(uid).Used)
	m, err := f.Monitor(ctx, f.id)
	require.NoError(t, err)
	require.Equal(t, int64(1), m.InconsistentUsage)
	require.Equal(t, int64(92000), m.SettledTokens)
	require.Zero(t, m.SavedTokens)
	require.Zero(t, m.ShortfallTokens)
}

func TestActivityThresholdDebitsFixedPack(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	settings, err := json.Marshal(service.ActivityTemplate().ActivitySettings)
	require.NoError(t, err)
	_, err = integrationDB.Exec("UPDATE activity_campaigns SET settings=$2::jsonb WHERE id=$1", f.id, string(settings))
	require.NoError(t, err)
	uid := f.earn(2)
	key := f.create(uid)
	require.Equal(t, int64(50_000_000), key.Activity.Remaining)
	require.Equal(t, service.ActivityTemplate().Metering, key.Activity.Metering)
	for _, tt := range []struct {
		read int
		due  int64
	}{{59, 600}, {60, 480}, {70, 360}, {80, 240}, {89, 240}, {90, 120}} {
		cmd := activityCmd(key, 100-tt.read)
		cmd.CacheReadTokens, cmd.OutputTokens = tt.read, 20
		cmd.Activity.Metering = nil // Settlement uses the published campaign, never a caller's rates.
		result, err := f.usage.Apply(ctx, cmd)
		require.NoError(t, err)
		require.Equal(t, tt.due, result.ActivityTokensDebited)
		_, err = f.usage.Apply(ctx, cmd)
		require.NoError(t, err)
		var rates service.ActivityTokenRates
		var raw, due int64
		require.NoError(t, integrationDB.QueryRow("SELECT rates,raw,due FROM activity_token_charges WHERE api_key_id=$1 AND request_id=$2", key.ID, cmd.RequestID).Scan(&rates, &raw, &due))
		require.Equal(t, *service.ActivityTemplate().Metering, rates)
		require.Equal(t, int64(120), raw)
		require.Equal(t, tt.due, due)
	}
	require.Equal(t, int64(50_000_000-2040), f.summary(uid).Usable)
	require.Equal(t, int64(50_000_000), f.summary(f.inviter).Usable)
}

func TestActivityDurationEditOnlyChangesFutureGrants(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	uid := f.earn(2)
	previous, inviter := f.progress(uid).Grants, f.progress(f.inviter).Grants
	before, err := f.Public(ctx, f.id)
	require.NoError(t, err)
	cfg := before.ActivityConfig
	cfg.EndsAt = cfg.EndsAt.Add(24 * time.Hour)
	cfg.Rules.Newcomer.Hours = 48
	cfg.Rules.Inviter[1].Hours = 36
	cfg.Metering = service.ActivityTemplate().Metering
	cfg.Metering.CacheTiers[1].Threshold = 8225
	cfg.Metering.CacheTiers[1].Rate = 25000
	_, err = f.Change(ctx, f.actor, f.id, service.ActivityChange{Action: "save", Revision: before.Revision, Config: cfg})
	require.NoError(t, err)
	after, err := f.Public(ctx, f.id)
	require.NoError(t, err)
	require.Equal(t, cfg.Metering, after.Metering)
	require.True(t, cfg.EndsAt.Equal(after.EndsAt))
	require.Equal(t, previous, f.progress(uid).Grants)
	require.Equal(t, inviter, f.progress(f.inviter).Grants)
	next := f.earn(3)
	require.Equal(t, 48, f.progress(next).Grants[0].Hours)
	require.Equal(t, previous, f.progress(uid).Grants)
	for _, grant := range f.progress(f.inviter).Grants {
		require.Equal(t, 36, grant.Hours)
	}
}

func TestActivityAdjustmentPreservesAdmissionRatesAndDailySpend(t *testing.T) {
	f := newActivityKeyFixture(t)
	ctx := t.Context()
	uid := f.earn(2)
	key := f.create(uid)
	late := activityCmd(key, 100)
	before, err := f.Public(ctx, f.id)
	require.NoError(t, err)
	cfg := before.ActivityConfig
	cfg.Metering = service.ActivityTemplate().Metering
	cfg.DailyBudget = 30_000_000
	cfg.Budget = 100_000_000
	change := service.ActivityChange{Action: "save", Revision: before.Revision, Config: cfg}
	updated, err := f.Change(ctx, f.actor, f.id, change)
	require.NoError(t, err)
	require.NotNil(t, updated.MeteringChangedAt)
	_, err = f.Change(ctx, f.actor, f.id, change)
	require.ErrorIs(t, err, service.ErrActivityStale)
	require.Equal(t, int64(20_000_000), updated.DailyCommitted)
	next := f.register(activityBrowser(3))
	require.ErrorIs(t, f.Unlock(ctx, f.id, next, activityBrowser(3), true), service.ErrActivityDailyLimit)
	fresh, err := f.keys.GetByKey(ctx, key.Key)
	require.NoError(t, err)
	require.Equal(t, updated.Revision, fresh.Activity.Revision)
	for _, tc := range []struct {
		cmd   *service.UsageBillingCommand
		debit int64
	}{
		{activityCmd(fresh, 100), 500}, {late, 100},
	} {
		res, err := f.usage.Apply(ctx, tc.cmd)
		require.NoError(t, err)
		require.Equal(t, tc.debit, res.ActivityTokensDebited)
	}
	_, err = f.usage.Apply(ctx, late)
	require.NoError(t, err)
	require.Equal(t, int64(10_000_000-600), f.summary(uid).Usable)
	history, err := f.List(ctx, uid, false)
	require.NoError(t, err)
	require.NotNil(t, history.Rewards[0].MeteringChangedAt)
}

func TestActivityKeyListSharedProgressAndRecovery(t *testing.T) {
	f, ctx := newActivityKeyFixture(t), t.Context()
	f.earn(2)
	var ordinary int64
	require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO api_keys(user_id,name,key,status) VALUES($1,'ordinary',$2,'active') RETURNING id`, f.inviter, uuid.NewString()).Scan(&ordinary))
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM api_keys WHERE id=$1", ordinary)
		require.NoError(t, err)
	})
	key := f.create(f.inviter)
	second := f.create(f.inviter)
	lot := f.progress(f.inviter).Grants[0]
	change := func(fields string) {
		t.Helper()
		_, err := integrationDB.Exec("UPDATE activity_grants SET "+fields+" WHERE id=$1", lot.ID)
		require.NoError(t, err)
	}
	list := func(status string, size int) []service.APIKey {
		t.Helper()
		rows, _, err := f.keys.List(ctx, f.inviter, pagination.PaginationParams{Page: 1, PageSize: size, SortBy: "created_at", SortOrder: "desc"}, service.APIKeyListFilters{Status: status})
		require.NoError(t, err)
		return rows
	}
	change("used=12,held=15")
	rows := list("active", 10)
	require.Len(t, rows, 3)
	require.Equal(t, second.ID, rows[0].ID)
	require.Equal(t, key.ID, rows[1].ID)
	require.Equal(t, rows[0].ActivitySummary, rows[1].ActivitySummary)
	summary := rows[0].ActivitySummary
	require.NotEmpty(t, summary.Title)
	require.Equal(t, lot.Tokens, summary.Granted)
	require.Equal(t, int64(12), summary.Used)
	require.Equal(t, lot.Tokens-27, summary.Remaining)
	change("held=tokens-used")
	require.Equal(t, "held", list("held", 10)[0].ActivitySummary.State)
	change("held=0,state='frozen'")
	require.Equal(t, "frozen", list("frozen", 10)[0].ActivitySummary.State)
	change("state='active',used=tokens")
	require.Equal(t, ordinary, list("", 1)[0].ID)
	require.Len(t, list("active", 10), 1)
	require.Equal(t, "spent", list("quota_exhausted", 10)[0].ActivitySummary.State)
	change("used=12,granted_at=now()-interval '2 days',expires_at=now()-interval '1 day'")
	require.Equal(t, ordinary, list("", 1)[0].ID)
	require.Equal(t, "expired", list("expired", 10)[0].ActivitySummary.State)
	require.NoError(t, f.keys.Delete(ctx, second.ID, f.inviter))
	f.earn(3)
	rows = list("active", 10)
	require.Len(t, rows, 2)
	require.Equal(t, key.ID, rows[0].ID)
	summary = rows[0].ActivitySummary
	require.Equal(t, "active", summary.State)
	require.Equal(t, int64(25_000_000), summary.Granted)
	require.Equal(t, int64(12), summary.Used)
	require.Equal(t, int64(15_000_000), summary.Remaining)

	// Key-specific expiry still wins after the campaign receives more credit.
	_, err := integrationDB.Exec("UPDATE api_keys SET expires_at=now()-interval '1 minute' WHERE id=$1", key.ID)
	require.NoError(t, err)
	require.Equal(t, key.ID, list("expired", 10)[0].ID)
	require.Equal(t, ordinary, list("", 1)[0].ID)
	rows, _, err = f.keys.List(ctx, f.inviter, pagination.PaginationParams{Page: 1, PageSize: 1, SortBy: "status", SortOrder: "desc"}, service.APIKeyListFilters{})
	require.NoError(t, err)
	require.Equal(t, key.ID, rows[0].ID)
	_, err = integrationDB.Exec("UPDATE api_keys SET status='inactive',expires_at=NULL WHERE id=$1", key.ID)
	require.NoError(t, err)
	require.Equal(t, key.ID, list("inactive", 10)[0].ID)
	require.Len(t, list("active", 10), 1)
}
