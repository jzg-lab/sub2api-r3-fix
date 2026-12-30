//go:build integration

package repository

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type activityFixture struct {
	*service.ActivityService
	t                         *testing.T
	id, inviter, actor, group int64
	code                      string
	users                     []int64
}

func (f *activityFixture) user(u service.User) int64 {
	f.t.Helper()
	u.Email = uuid.NewString() + u.Email
	id := mustCreateUser(f.t, testEntClient(f.t), &u).ID
	f.users = append(f.users, id)
	return id
}

func newActivityFixture(t *testing.T, paid bool, budget int64) *activityFixture {
	return newBudgetFixture(t, paid, budget, 0)
}

func newBudgetFixture(t *testing.T, paid bool, budget, daily int64) *activityFixture {
	c := service.ActivityTemplate()
	// Keep the original published ladder and cache-read discount for legacy campaign regressions.
	c.Metering = &service.ActivityTokenRates{Input: 10000, Output: 10000, CacheWrite: 10000, CacheRead: 5000}
	c.ClaimAliyun = false
	c.Rules.Inviter = make([]service.ActivityInvitationStep, 48)
	c.Rules.Newcomer.Tokens = 10_000_000
	for i := range c.Rules.Inviter {
		c.Rules.Inviter[i].Tokens = 10_000_000
		c.Rules.Inviter[i].Hours = []int{24, 32, 40, 48, 54, 60, 66, 72}[min(i, 7)]
	}
	c.Rules.Inviter[1].Tokens, c.Rules.Inviter[2].Tokens, c.Rules.Inviter[7].Tokens = 15_000_000, 15_000_000, 20_000_000
	c.DailyBudget = daily
	if budget > 0 {
		c.Budget = budget
	}
	return newCampaignFixture(t, paid, c)
}

func newCampaignFixture(t *testing.T, paid bool, c service.ActivityConfig) *activityFixture {
	t.Helper()
	ctx := t.Context()
	cfg := &config.Config{}
	cfg.JWT.Secret = uuid.NewString()
	f := &activityFixture{ActivityService: service.NewActivityService(integrationDB, cfg), t: t}
	f.actor = f.user(service.User{Email: "@example.test", Role: service.RoleAdmin})
	f.inviter = f.user(service.User{Email: "@example.test", CreatedAt: time.Now().Add(-30 * 24 * time.Hour)})
	if paid {
		_, err := integrationDB.Exec("INSERT INTO membership_accounts(user_id,total) VALUES($1,1)", f.inviter)
		require.NoError(t, err)
	}
	f.group = mustCreateGroup(t, testEntClient(t), &service.Group{Name: uuid.NewString(), RateMultiplier: 1, IsExclusive: true}).ID
	c.StartsAt = time.Now().Add(-time.Hour)
	c.EndsAt = time.Now().Add(24 * time.Hour)
	c.GroupID = f.group
	draft, err := f.Change(ctx, f.actor, 0, service.ActivityChange{Action: "save", Config: c})
	require.NoError(t, err)
	f.id = draft.ID
	t.Cleanup(func() {
		for _, table := range []string{"activity_reviews", "activity_grants", "activity_members", "activity_revisions"} {
			_, err := integrationDB.Exec("DELETE FROM "+table+" WHERE campaign_id=$1", f.id)
			require.NoError(t, err)
		}
		_, err := integrationDB.Exec("DELETE FROM activity_campaigns WHERE id=$1", f.id)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM groups WHERE id=$1", f.group)
		require.NoError(t, err)
		for _, uid := range f.users {
			_, err = integrationDB.Exec("DELETE FROM users WHERE id=$1", uid)
			require.NoError(t, err)
		}
	})
	_, err = f.Change(ctx, f.actor, f.id, service.ActivityChange{Action: "publish", Revision: draft.Revision, Config: c})
	require.NoError(t, err)
	require.NoError(t, f.Join(ctx, f.id, f.inviter, activityBrowser(1)))
	p := f.progress(f.inviter)
	require.Len(t, p.Code, 12)
	if paid && !c.ClaimAliyun {
		require.Equal(t, "approved", p.State)
	} else {
		require.Equal(t, "pending", p.State)
	}
	f.code = p.Code
	return f
}
func TestActivityPreviewOnlyDesignatedInviter(t *testing.T) {
	ctx := t.Context()
	f := newCampaignFixture(t, false, service.ActivityTemplate())
	other := f.user(service.User{Email: "@qq.com"})
	_, err := integrationDB.Exec(`UPDATE activity_campaigns SET starts_at=now()+interval '2 hours',settings=settings || jsonb_build_object('preview_user_id',$2::bigint) WHERE id=$1`, f.id, other)
	require.NoError(t, err)
	public, err := f.Public(ctx, f.id)
	require.NoError(t, err)
	require.Equal(t, "upcoming", public.Phase)
	require.Zero(t, public.PreviewUserID)
	require.False(t, public.EarlyAccess)
	for _, uid := range []int64{other, f.inviter} {
		list, err := f.List(ctx, uid, false)
		require.NoError(t, err)
		require.Len(t, list.Items, 1)
		require.Zero(t, list.Items[0].PreviewUserID)
		require.Equal(t, uid == other, list.Items[0].EarlyAccess)
	}
	require.ErrorIs(t, f.Join(ctx, f.id, f.inviter, activityBrowser(1)), service.ErrActivityUnavailable)
	require.False(t, f.progress(f.inviter).CanUnlock)
	require.ErrorIs(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), true), service.ErrActivityUnavailable)
	client := activityBrowser(2)
	require.NoError(t, f.Join(ctx, f.id, other, client))
	p := f.progress(other)
	require.Len(t, p.Code, 12)
	require.True(t, p.CanUnlock)
	friend := f.user(service.User{Email: "@qq.com"})
	require.ErrorIs(t, f.RecordSignup(ctx, service.ActivitySignup{CampaignID: f.id, Code: p.Code, Client: activityBrowser(3)}, friend, true), service.ErrActivityUnavailable)
	require.ErrorIs(t, f.Unlock(ctx, f.id, other, client, false), service.ErrAliyunCaptchaVerificationFailed)
	require.NoError(t, f.Unlock(ctx, f.id, other, client, true))
	require.Equal(t, "approved", f.summary(other).State)
	require.Empty(t, f.progress(other).Grants)
	f.budget(0, 0)
}

func TestActivityAliyunRequiredForBothSides(t *testing.T) {
	ctx := t.Context()
	f := newCampaignFixture(t, true, service.ActivityTemplate())
	p := f.progress(f.inviter)
	require.True(t, p.ClaimAliyun)
	require.False(t, p.CanUnlock)
	uid := f.register(activityBrowser(2))
	require.True(t, f.progress(uid).CanUnlock)
	require.ErrorIs(t, f.Unlock(ctx, f.id, uid, activityBrowser(2), false), service.ErrAliyunCaptchaVerificationFailed)
	require.Equal(t, "pending", f.progress(uid).State)
	require.NoError(t, f.Unlock(ctx, f.id, uid, activityBrowser(2), true))
	require.True(t, f.summary(f.inviter).CanUnlock)
	require.Equal(t, int64(20_000_000), f.summary(uid).Usable)
	require.ErrorIs(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), false), service.ErrAliyunCaptchaVerificationFailed)
	require.Zero(t, f.summary(f.inviter).Usable)
	require.NoError(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), true))
	require.Equal(t, int64(20_000_000), f.summary(f.inviter).Usable)
	for n := 2; n <= 41; n++ {
		client := activityBrowser(n + 1)
		friend := f.register(client)
		require.NoError(t, f.Unlock(ctx, f.id, friend, client, true))
		if n%10 == 0 {
			want := []int64{340, 560, 780, 1000}[n/10-1] * 1_000_000
			require.Equal(t, want, f.summary(f.inviter).Usable)
			f.budget(want+int64(n)*20_000_000, 0)
		}
		if n == 41 {
			require.Equal(t, int64(20_000_000), f.summary(friend).Usable)
			require.Len(t, f.progress(f.inviter).Grants, 40)
			f.budget(1_820_000_000, 0)
		}
	}
}

func activityBrowser(n int) service.ActivityClient {
	return service.ActivityClient{IP: fmt.Sprintf("192.0.2.%d", n), Device: fmt.Sprintf("browser-%d", n)}
}
func (f *activityFixture) register(client service.ActivityClient) int64 {
	f.t.Helper()
	uid := f.user(service.User{Email: "@qq.com"})
	require.NoError(f.t, f.RecordSignup(f.t.Context(), service.ActivitySignup{CampaignID: f.id, Code: f.code, Client: client}, uid, true))
	return uid
}
func (f *activityFixture) progress(uid int64) service.ActivityProgress {
	f.t.Helper()
	p, err := f.Progress(f.t.Context(), f.id, uid)
	require.NoError(f.t, err)
	return p
}

func (f *activityFixture) summary(uid int64) service.ActivityRewardSummary {
	f.t.Helper()
	list, err := f.List(f.t.Context(), uid, false)
	require.NoError(f.t, err)
	require.Len(f.t, list.Rewards, 1)
	require.Equal(f.t, f.id, list.Rewards[0].ID)
	s := list.Rewards[0].Summary
	require.Equal(f.t, f.progress(uid).ActivityParticipation, s.ActivityParticipation)
	return s
}

func TestActivityListShowsOnlyOwnProgress(t *testing.T) {
	f := newActivityFixture(t, false, 0)
	ctx := t.Context()
	friend := f.register(activityBrowser(2))
	second := f.register(activityBrowser(3))
	require.NoError(t, f.Unlock(ctx, f.id, friend, activityBrowser(2), false))
	pre := f.summary(f.inviter)
	require.Zero(t, pre.Invited)
	require.Equal(t, 2, pre.Pending)
	require.Zero(t, pre.Waiting)
	require.Zero(t, pre.Granted)
	require.Zero(t, pre.Usable)
	require.Nil(t, pre.NextExpiry)
	review := f.summary(friend)
	require.True(t, review.NewcomerApplied)
	require.Equal(t, "review", review.State)
	require.Zero(t, review.Pending)
	require.Zero(t, review.Usable)
	require.False(t, f.summary(second).NewcomerApplied)
	require.NoError(t, f.decide(friend, "approve"))
	locked := f.summary(f.inviter)
	require.Equal(t, 1, locked.Invited)
	require.Equal(t, 1, locked.Pending)
	require.True(t, locked.CanUnlock)
	require.Equal(t, int64(10_000_000), locked.Waiting)
	require.Zero(t, locked.Granted)
	require.Zero(t, locked.Usable)
	require.Equal(t, int64(10_000_000), f.summary(friend).Usable)
	require.NoError(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), true))
	paid := f.summary(f.inviter)
	require.Equal(t, int64(10_000_000), paid.Granted)
	require.Equal(t, paid.Granted, paid.Usable)
	require.Zero(t, paid.Waiting)
	require.NotNil(t, paid.NextExpiry)
	list, err := f.List(ctx, f.inviter, false)
	require.NoError(t, err)
	raw, err := json.Marshal(list.Rewards)
	require.NoError(t, err)
	for _, private := range []string{f.code, "grants", "risk", "device_tag", "inviter_id", "user_id"} {
		require.NotContains(t, string(raw), private)
	}
	f.endedAgo(1)
	require.Zero(t, f.summary(f.inviter).Pending)
	require.False(t, f.summary(second).CanUnlock)
}

func (f *activityFixture) budget(issued, reserved int64) service.ActivityMetrics {
	f.t.Helper()
	m, err := f.Monitor(f.t.Context(), f.id)
	require.NoError(f.t, err)
	require.Equal(f.t, issued, m.Issued)
	require.Equal(f.t, reserved, m.Reserved)
	require.Equal(f.t, m.Budget-issued-reserved, m.Available)
	return m
}
func (f *activityFixture) decide(uid int64, decision string) error {
	return f.Decide(f.t.Context(), f.id, f.actor, service.ActivityDecision{UserID: uid, Decision: decision, Reason: "人工核对"})
}

func TestActivitySplitAwards(t *testing.T) {
	f := newActivityFixture(t, false, 0)
	ctx := t.Context()
	uid := f.register(activityBrowser(2))
	require.NoError(t, f.Join(ctx, f.id, uid, activityBrowser(2)))
	p := f.progress(uid)
	require.True(t, p.Newcomer)
	require.NotEmpty(t, p.Code)
	require.NotEqual(t, f.code, p.Code)
	// No old affiliate records exist. A newcomer can invite immediately.
	child := f.user(service.User{Email: "@QQ.COM"})
	require.NoError(t, f.RecordSignup(ctx, service.ActivitySignup{CampaignID: f.id, Code: p.Code, Client: activityBrowser(3)}, child, true))
	require.NoError(t, f.Unlock(ctx, f.id, child, activityBrowser(3), true))
	f.budget(10_000_000, 10_000_000)
	wp := f.progress(uid)
	require.Len(t, wp.Grants, 1)
	require.Equal(t, "waiting", wp.Grants[0].State)
	require.Nil(t, wp.Grants[0].GrantedAt)
	require.Nil(t, wp.Grants[0].ExpiresAt)
	require.NoError(t, f.Unlock(ctx, f.id, uid, activityBrowser(2), true))
	f.budget(30_000_000, 10_000_000)
	p = f.progress(uid)
	require.Len(t, p.Grants, 2)
	for _, lot := range p.Grants {
		require.Equal(t, "active", lot.State)
		require.Equal(t, 24*time.Hour, lot.ExpiresAt.Sub(*lot.GrantedAt))
	}
	require.NoError(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), false))
	f.budget(30_000_000, 10_000_000)
	require.NoError(t, f.decide(f.inviter, "approve"))
	f.budget(40_000_000, 0)
	require.Equal(t, 1, f.progress(f.inviter).Invited)
	require.ErrorIs(t, f.decide(f.inviter, "approve"), service.ErrActivityReview)
	var count int
	require.NoError(t, integrationDB.QueryRow("SELECT count(*) FROM user_affiliates WHERE user_id=$1 OR user_id=$2", f.inviter, uid).Scan(&count))
	require.Zero(t, count)
}

func TestActivityEligibilityAndOverride(t *testing.T) {
	f := newActivityFixture(t, true, 0)
	ctx := t.Context()
	signup := service.ActivitySignup{CampaignID: f.id, Code: f.code, Client: activityBrowser(2)}
	outsider := f.user(service.User{Email: "@example.test"})
	require.ErrorIs(t, f.RecordSignup(ctx, signup, outsider, true), service.ErrActivityAttribution)
	require.Equal(t, "none", f.progress(outsider).State)
	before := f.user(service.User{Email: "@qq.com", CreatedAt: time.Now().Add(-24 * time.Hour)})
	require.ErrorIs(t, f.RecordSignup(ctx, signup, before, true), service.ErrActivityAttribution)
	uid := f.user(service.User{Email: "@qq.com"})
	require.ErrorIs(t, f.RecordSignup(ctx, signup, uid, false), service.ErrActivityAttribution)
	bad := signup
	bad.Code = "INVALIDTOKEN"
	require.ErrorIs(t, f.RecordSignup(ctx, bad, uid, true), service.ErrActivityAttribution)
	require.ErrorIs(t, f.Unlock(ctx, f.id, uid, signup.Client, true), service.ErrActivityMissing)
	require.NoError(t, f.RecordSignup(ctx, signup, uid, true))
	require.NoError(t, f.Unlock(ctx, f.id, uid, signup.Client, true))
	f.budget(20_000_000, 0)
	dup := activityBrowser(3)
	dup.IP = signup.Client.IP
	next := f.register(dup)
	require.NoError(t, f.Unlock(ctx, f.id, next, dup, true))
	require.Equal(t, "review", f.progress(next).State)
	f.budget(20_000_000, 25_000_000)
	decision := service.ActivityDecision{Decision: "approve", UserID: next, Reason: " "}
	require.ErrorIs(t, f.Decide(ctx, f.id, f.actor, decision), service.ErrActivityInvalid)
	decision.Reason = "已核对共享网络的不同使用人"
	require.ErrorIs(t, f.Decide(ctx, f.id, f.inviter, decision), service.ErrActivityForbidden)
	require.NoError(t, f.Decide(ctx, f.id, f.actor, decision))
	f.budget(45_000_000, 0)
	inv := f.progress(f.inviter)
	require.Len(t, inv.Grants, 2)
	for _, lot := range inv.Grants {
		require.Equal(t, 32*time.Hour, lot.ExpiresAt.Sub(*lot.GrantedAt))
	}
	other := activityBrowser(4)
	other.Device = signup.Client.Device
	third := f.register(other)
	require.NoError(t, f.Unlock(ctx, f.id, third, other, true))
	report, err := f.Report(ctx, f.id, 1, "review", 0)
	require.NoError(t, err)
	require.Equal(t, 1, report.Total)
	require.Contains(t, string(report.Members), "duplicate_device")
	require.NotContains(t, string(report.Members), other.Device)
	require.Contains(t, string(report.Reviews), decision.Reason)
	data, err := json.Marshal(report.Metrics)
	require.NoError(t, err)
	for _, secret := range []string{f.code, "user_id", signup.Client.IP, signup.Client.Device, "@qq.com", decision.Reason, "reviewer_id", "device_tag", "ip_tag"} {
		require.NotContains(t, string(data), secret)
	}
	require.NoError(t, f.decide(third, "reject"))
	f.budget(45_000_000, 0)
	lot := inv.Grants[0]
	for _, action := range []string{"freeze", "unfreeze", "revoke"} {
		req := service.ActivityDecision{UserID: f.inviter, GrantID: lot.ID, Decision: action, Reason: "核对用量"}
		require.NoError(t, f.Decide(ctx, f.id, f.actor, req))
		require.ErrorIs(t, f.Decide(ctx, f.id, f.actor, req), service.ErrActivityReview)
	}
	f.budget(45_000_000, 0)
}

func TestActivityDailyBudgetCommitsOnce(t *testing.T) {
	f := newBudgetFixture(t, false, 0, 45_000_000)
	ctx := t.Context()
	users := []int64{f.register(activityBrowser(2)), f.register(activityBrowser(3)), f.register(activityBrowser(4))}
	errs := make([]error, len(users))
	var wg sync.WaitGroup
	for i, u := range users {
		wg.Go(func() { errs[i] = f.Unlock(ctx, f.id, u, activityBrowser(i+2), false) })
	}
	wg.Wait()
	var retry int
	var waiting []int64
	for i, err := range errs {
		if err == nil {
			waiting = append(waiting, users[i])
			require.NoError(t, f.Unlock(ctx, f.id, users[i], activityBrowser(i+2), true))
		} else {
			require.ErrorIs(t, err, service.ErrActivityDailyLimit)
			retry = i
		}
	}
	require.Len(t, waiting, 2)
	require.Equal(t, int64(45_000_000), f.budget(0, 45_000_000).DailyCommitted)
	require.NoError(t, f.decide(waiting[0], "approve"))
	require.Equal(t, int64(45_000_000), f.budget(10_000_000, 35_000_000).DailyCommitted)
	require.Equal(t, "pending", f.progress(users[retry]).State)
	// Move the first commitments to yesterday. Processing existing holds
	// must not use the new day's capacity.
	_, err := integrationDB.Exec("UPDATE activity_daily_budgets SET day=day-1 WHERE campaign_id=$1", f.id)
	require.NoError(t, err)
	require.NoError(t, f.decide(waiting[1], "approve"))
	require.NoError(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), true))
	require.Zero(t, f.budget(45_000_000, 0).DailyCommitted)
	require.NoError(t, f.Unlock(ctx, f.id, users[retry], activityBrowser(retry+2), true))
	require.Equal(t, int64(25_000_000), f.budget(70_000_000, 0).DailyCommitted)
}

func TestActivityConcurrentUnlockAndCap(t *testing.T) {
	f := newActivityFixture(t, true, 0)
	ctx := t.Context()
	users := make([]int64, 49)
	for i := range users {
		users[i] = f.register(activityBrowser(2 + i))
	}
	var wg sync.WaitGroup
	errs := make([]error, len(users)*2)
	// Exercise duplicate submissions concurrently without requiring 98 free
	// connections on a shared test database.
	slots := make(chan struct{}, 16)
	for n := range errs {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			i := n / 2
			errs[n] = f.Unlock(ctx, f.id, users[i], activityBrowser(i+2), true)
		})
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	f.budget(990_000_000, 0)
	report, err := f.Report(ctx, f.id, 1, "", 0)
	require.NoError(t, err)
	require.JSONEq(t, fmt.Sprintf(`[{"inviter_id":%d,"registrations":49,"approved":49,"recent":49,"in_review":0,"related":0}]`, f.inviter), string(report.LargeInvites))
	p := f.progress(f.inviter)
	require.Equal(t, 49, p.Invited)
	require.Len(t, p.Grants, 48)
	require.Equal(t, int64(500_000_000), f.summary(f.inviter).Usable)
	for _, lot := range p.Grants {
		require.Equal(t, 72, lot.Hours)
	}
	for _, uid := range users {
		require.Len(t, f.progress(uid).Grants, 1)
	}
}

func TestActivityReviewOutOfOrderAndLastBudget(t *testing.T) {
	f := newActivityFixture(t, false, 45_000_000)
	ctx := t.Context()
	a := f.register(activityBrowser(2))
	b := f.register(activityBrowser(3))
	c := f.register(activityBrowser(4))
	require.NoError(t, f.Unlock(ctx, f.id, a, activityBrowser(2), false))
	require.NoError(t, f.Unlock(ctx, f.id, b, activityBrowser(3), false))
	require.ErrorIs(t, f.Unlock(ctx, f.id, c, activityBrowser(4), true), service.ErrActivityEmpty)
	f.budget(0, 45_000_000)
	require.NoError(t, f.decide(b, "approve"))
	f.budget(10_000_000, 35_000_000)
	require.NoError(t, f.decide(a, "reject"))
	f.budget(10_000_000, 10_000_000)
	require.NoError(t, f.Unlock(ctx, f.id, c, activityBrowser(4), true))
	f.budget(20_000_000, 25_000_000)
	require.NoError(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), true))
	f.budget(45_000_000, 0)
	require.Empty(t, f.progress(a).Grants)
	require.Len(t, f.progress(f.inviter).Grants, 2)
}

func TestActivityConcurrentBudget(t *testing.T) {
	f := newActivityFixture(t, true, 30_000_000)
	ctx := t.Context()
	ids := []int64{f.register(activityBrowser(2)), f.register(activityBrowser(3))}
	var errs [2]error
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = f.Unlock(ctx, f.id, ids[i], activityBrowser(i+2), true)
		}()
	}
	wg.Wait()
	require.ElementsMatch(t, []error{nil, service.ErrActivityEmpty}, errs[:])
	f.budget(20_000_000, 0)
	require.Equal(t, 1, len(f.progress(ids[0]).Grants)+len(f.progress(ids[1]).Grants))
}

func (f *activityFixture) endedAgo(hours int) {
	f.t.Helper()
	_, err := integrationDB.Exec("UPDATE activity_campaigns SET starts_at=now()-interval '90 days',ends_at=now()-$2::integer*interval '1 hour' WHERE id=$1", f.id, hours)
	require.NoError(f.t, err)
}

func TestActivityEarlyEndKeepsGraceReviewsAndExpiry(t *testing.T) {
	f := newActivityFixture(t, false, 0)
	ctx := t.Context()
	paid, review, unclaimed := f.register(activityBrowser(2)), f.register(activityBrowser(3)), f.register(activityBrowser(4))
	require.NoError(t, f.Unlock(ctx, f.id, paid, activityBrowser(2), true))
	require.NoError(t, f.Unlock(ctx, f.id, review, activityBrowser(3), false))
	lot := f.progress(paid).Grants[0]
	f.budget(10_000_000, 35_000_000)
	early := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	scheduled, err := f.Change(ctx, f.actor, f.id, service.ActivityChange{Revision: 2, Action: "shorten", Config: service.ActivityConfig{EndsAt: early}})
	require.NoError(t, err)
	require.True(t, f.progress(f.inviter).Deadline.Equal(early.Add(48*time.Hour)))
	require.Equal(t, "active", scheduled.Phase)
	hidden, err := f.Change(ctx, f.actor, f.id, service.ActivityChange{Revision: scheduled.Revision, Action: "hide"})
	require.NoError(t, err)
	paused, err := f.Change(ctx, f.actor, f.id, service.ActivityChange{Revision: hidden.Revision, Action: "pause"})
	require.NoError(t, err)
	ended, err := f.Change(ctx, f.actor, f.id, service.ActivityChange{Revision: paused.Revision, Action: "end_now"})
	require.NoError(t, err)
	require.Equal(t, "ended", ended.Phase)
	require.True(t, ended.Hidden)
	require.WithinDuration(t, time.Now(), ended.EndsAt, 2*time.Second)
	require.Equal(t, lot, f.progress(paid).Grants[0])
	require.False(t, f.progress(unclaimed).CanUnlock)
	require.ErrorIs(t, f.Unlock(ctx, f.id, unclaimed, activityBrowser(4), true), service.ErrActivityUnavailable)
	p := f.progress(f.inviter)
	require.True(t, p.CanUnlock)
	require.True(t, p.Deadline.Equal(ended.EndsAt.Add(48*time.Hour)))
	require.Equal(t, 1, f.summary(f.inviter).Pending)
	require.Equal(t, int64(10_000_000), f.summary(paid).Usable)
	require.NoError(t, f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), false))
	require.NoError(t, f.decide(review, "approve"))
	require.NoError(t, f.decide(f.inviter, "approve"))
	f.budget(45_000_000, 0)
	require.Equal(t, lot, f.progress(paid).Grants[0])
}

func TestActivityInviterGrace(t *testing.T) {
	for _, hours := range []int{47, 48} {
		t.Run(fmt.Sprint(hours), func(t *testing.T) {
			f := newActivityFixture(t, false, 0)
			ctx := t.Context()
			a := f.register(activityBrowser(2))
			b := f.register(activityBrowser(3))
			require.NoError(t, f.Unlock(ctx, f.id, a, activityBrowser(2), true))
			require.NoError(t, f.Unlock(ctx, f.id, b, activityBrowser(3), false))
			f.budget(10_000_000, 35_000_000)
			f.endedAgo(hours)
			s := f.summary(f.inviter)
			require.Equal(t, hours < 48, s.CanUnlock)
			err := f.Unlock(ctx, f.id, f.inviter, activityBrowser(1), false)
			if hours >= 48 {
				require.Zero(t, s.Waiting)
				require.Equal(t, "lapsed", f.progress(f.inviter).Grants[0].State)
				require.ErrorIs(t, err, service.ErrActivityUnavailable)
				require.NoError(t, f.Expire(ctx))
				f.budget(10_000_000, 25_000_000)
				require.Equal(t, "lapsed", f.progress(f.inviter).Grants[0].State)
				require.NoError(t, f.decide(b, "approve"))
				f.budget(20_000_000, 0)
			} else {
				require.NoError(t, err)
				f.endedAgo(100)
				require.NoError(t, f.Expire(ctx))
				require.Equal(t, int64(10_000_000), f.summary(f.inviter).Waiting)
				f.budget(10_000_000, 35_000_000)
				require.NoError(t, f.decide(b, "approve"))
				require.NoError(t, f.decide(f.inviter, "approve"))
				f.budget(45_000_000, 0)
			}
			require.NoError(t, f.Expire(ctx))
		})
	}
}

func TestActivityApprovalRollback(t *testing.T) {
	f := newActivityFixture(t, true, 0)
	ctx := t.Context()
	uid := f.register(activityBrowser(2))
	require.NoError(t, f.Unlock(ctx, f.id, uid, activityBrowser(2), false))
	// A missing reviewer fails the audit FK after the award statements.
	err := f.Decide(ctx, f.id, 1<<59, service.ActivityDecision{Decision: "approve", UserID: uid, Reason: "审核"})
	require.Error(t, err)
	f.budget(0, 20_000_000)
	require.Empty(t, f.progress(uid).Grants)
	require.Equal(t, "review", f.progress(uid).State)
	require.NoError(t, f.decide(uid, "approve"))
	f.budget(20_000_000, 0)
}

func TestActivityReviewInactiveApplicant(t *testing.T) {
	f := newActivityFixture(t, true, 0)
	ctx := t.Context()
	for _, change := range []string{"status='disabled'", "deleted_at=now()"} {
		uid := f.register(activityBrowser(2))
		require.NoError(t, f.Unlock(ctx, f.id, uid, activityBrowser(2), false))
		f.budget(0, 20_000_000)
		_, err := integrationDB.Exec("UPDATE users SET "+change+" WHERE id=$1", uid)
		require.NoError(t, err)
		require.ErrorIs(t, f.decide(uid, "approve"), service.ErrActivityMissing)
		require.ErrorIs(t, f.Unlock(ctx, f.id, uid, activityBrowser(2), true), service.ErrActivityMissing)
		f.budget(0, 20_000_000)
		require.NoError(t, f.decide(uid, "reject"))
		require.ErrorIs(t, f.decide(uid, "reject"), service.ErrActivityReview)
		require.Equal(t, "rejected", f.progress(uid).State)
		require.Empty(t, f.progress(uid).Grants)
		f.budget(0, 0)
	}
}
