//go:build unit

package service

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestActivityCampaignScopedEvidence(t *testing.T) {
	cfg := &config.Config{}
	cfg.JWT.Secret = "synthetic-activity-test"
	s := NewActivityService(nil, cfg)
	c := ActivityClient{IP: "::ffff:192.0.2.1", Device: "client"}
	a := s.evidence(1, c, "NAME@qq.com")
	require.NotEmpty(t, a.ip)
	require.NotEqual(t, c.Device, a.device)
	require.NotEqual(t, "name@qq.com", a.email)
	c.IP = "192.0.2.1"
	require.Equal(t, a, s.evidence(1, c, "name@qq.com"))
	b := s.evidence(2, c, "name@qq.com")
	require.NotEqual(t, a.ip, b.ip)
	require.NotEqual(t, a.email, b.email)
	require.NotEqual(t, a.device, b.device)
	require.Equal(t, s.evidence(1, ActivityClient{IP: "2001:db8::1"}, "").ip, s.evidence(1, ActivityClient{IP: "2001:db8::2"}, "").ip)
	require.Empty(t, s.evidence(1, ActivityClient{IP: "invalid"}, "").ip)
}

func TestActivityAliyunOnly(t *testing.T) {
	ctx := t.Context()
	settings := aliyunEnabledSettings()
	settings[SettingKeyAliyunCaptchaEnabled] = "false"
	spy := &aliyunVerifierSpy{}
	svc := newAliyunAuthServiceForTest(&config.Config{}, settings, spy)
	require.NoError(t, svc.VerifyCaptcha(ctx, CaptchaProof{}, "192.0.2.1"))
	passed, err := svc.VerifyActivityCaptcha(ctx, CaptchaProof{}, "192.0.2.1", true)
	require.ErrorIs(t, err, ErrAliyunCaptchaVerificationFailed)
	require.False(t, passed)
	require.Zero(t, spy.called)
	proof := CaptchaProof{TurnstileToken: "test-proof"}
	passed, err = svc.VerifyActivityCaptcha(ctx, proof, "192.0.2.1", true)
	require.NoError(t, err)
	require.True(t, passed)
	require.Equal(t, 1, spy.called)
	require.Equal(t, "scene-1", spy.lastCred.SceneID)
	delete(settings, SettingKeyAliyunCaptchaAccessKeySecret)
	passed, err = svc.VerifyActivityCaptcha(ctx, proof, "192.0.2.1", true)
	require.ErrorIs(t, err, ErrAliyunCaptchaNotConfigured)
	require.False(t, passed)
	require.Equal(t, 1, spy.called)
}

func TestActivityChallengePolicy(t *testing.T) {
	ctx := t.Context()
	s := newAuthServiceForCaptchaTest(map[string]string{}, false, nil, nil)
	passed, err := s.VerifyActivityCaptcha(ctx, CaptchaProof{}, "192.0.2.1", false)
	require.NoError(t, err)
	require.False(t, passed)
	verifier := &tencentCaptchaVerifierStub{response: &TencentCaptchaVerifyResponse{CaptchaCode: 1}}
	s = newAuthServiceForCaptchaTest(tencentCaptchaSettings(), false, nil, verifier)
	passed, err = s.VerifyActivityCaptcha(ctx, CaptchaProof{}, "192.0.2.1", false)
	require.Error(t, err)
	require.False(t, passed)
	passed, err = s.VerifyActivityCaptcha(ctx, CaptchaProof{TencentTicket: "ticket", TencentRandstr: "rand"}, "192.0.2.1", false)
	require.NoError(t, err)
	require.True(t, passed)
	require.Equal(t, 1, verifier.calls)
}

func TestActivityInvitationCopy(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	cfg := ActivityTemplate()
	cfg.StartsAt, cfg.EndsAt, cfg.GroupID = now, now.Add(time.Hour), 1
	a := Activity{State: "published", ActivityConfig: cfg}
	save := func(fields map[string]string) error {
		cfg.Invitation = fields
		return a.apply(ActivityChange{Revision: a.Revision, Action: "save", Config: cfg}, now)
	}
	require.NoError(t, save(map[string]string{"title": " 元旦 ", "models": " ", "headline": "新年快乐"}))
	require.NoError(t, save(nil))
	require.Equal(t, map[string]string{"title": "元旦", "headline": "新年快乐"}, a.Invitation)
	for _, bad := range []map[string]string{{"url": "link"}, {"ends": "later"}, {"title": "first\nsecond"}, {"headline": "012345678901234567890"}} {
		require.ErrorIs(t, save(bad), ErrActivityInvalid)
	}
	require.Equal(t, int64(2), a.Revision)
	require.NoError(t, save(map[string]string{}))
	require.Empty(t, a.Invitation)
	require.Equal(t, cfg.Rules, a.Rules)
	require.Nil(t, a.MeteringChangedAt)
}

func TestActivityClockAndLiveAdjustments(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	cfg := ActivityTemplate()
	cfg.StartsAt, cfg.EndsAt = now, now.Add(24*time.Hour)
	a := Activity{State: "draft"}
	require.NoError(t, a.apply(ActivityChange{Config: cfg, Action: "save"}, now))
	require.Equal(t, "draft", a.phaseAt(now.Add(48*time.Hour)))
	require.ErrorIs(t, a.apply(ActivityChange{Revision: 1, Action: "publish", Config: cfg}, now), ErrActivityGroup)
	cfg.GroupID = 123
	require.NoError(t, a.apply(ActivityChange{Revision: 1, Action: "publish", Config: cfg}, now.Add(-time.Hour)))
	require.Equal(t, "upcoming", a.Phase)
	require.Equal(t, "active", a.phaseAt(now))
	require.Equal(t, "ended", a.phaseAt(cfg.EndsAt))
	require.ErrorIs(t, a.apply(ActivityChange{Action: "pause"}, now), ErrActivityStale)
	changed := cfg
	changed.Title, changed.Description, changed.Theme = "edited", "new", "jade"
	changed.Metering = &ActivityTokenRates{CacheThreshold: 8000, BelowRate: 15000, HitRate: 7500}
	changed.DailyBudget, changed.Budget, changed.PreviewUserID, changed.GroupID = 250_000_000, cfg.Budget-1, 2, 124
	live := a
	require.NoError(t, live.apply(ActivityChange{Revision: 2, Action: "save", Config: changed}, now))
	require.Equal(t, &now, live.MeteringChangedAt)
	require.Equal(t, changed.Metering, live.Metering)
	live.Issued, live.Reserved = 30_000_000, 10_000_000
	changed.DailyBudget = 0
	changed.Budget = 39_999_999
	require.Error(t, live.apply(ActivityChange{Revision: 3, Action: "save", Config: changed}, now))
	changed.Budget = 40_000_000
	changed.Rules = NewYearInvitationRules()
	changed.Rules.Newcomer.Hours = 48
	changed.Rules.Inviter[0].Hours = 33
	require.ErrorIs(t, live.apply(ActivityChange{Revision: 3, Action: "save", Config: changed}, now), ErrActivityInvalid)
	changed.Rules.Inviter[0].Hours = 30
	changed.GroupID++
	require.ErrorIs(t, live.apply(ActivityChange{Revision: 3, Action: "save", Config: changed}, now), ErrActivityLocked)
	changed.GroupID--
	require.NoError(t, live.apply(ActivityChange{Revision: 3, Action: "save", Config: changed}, now.Add(time.Second)))
	require.Equal(t, &now, live.MeteringChangedAt)
	require.Equal(t, changed.Rules, live.Rules)
	for _, mutate := range []func(*ActivityConfig){
		func(c *ActivityConfig) { c.ClaimAliyun = false },
		func(c *ActivityConfig) { c.EndsAt = c.EndsAt.Add(-time.Minute) },
		func(c *ActivityConfig) { c.StartsAt = c.StartsAt.Add(-time.Hour) },
		func(c *ActivityConfig) { c.Rules.Inviter[0].Tokens++ },
		func(c *ActivityConfig) { c.Rules.Newcomer.Tokens++ },
		func(c *ActivityConfig) { c.Rules.Inviter = c.Rules.Inviter[:1] },
	} {
		changed := cfg
		changed.Metering = ActivityTemplate().Metering
		changed.Rules = NewYearInvitationRules()
		mutate(&changed)
		require.ErrorIs(t, a.apply(ActivityChange{Revision: 2, Action: "save", Config: changed}, now), ErrActivityLocked)
		require.Equal(t, int64(2), a.Revision)
	}
	require.NoError(t, a.apply(ActivityChange{Revision: 2, Action: "pause"}, now))
	require.Equal(t, "paused", a.Phase)
	require.Equal(t, "ended", a.phaseAt(cfg.EndsAt))
	cfg.Budget += 10
	cfg.EndsAt = cfg.EndsAt.Add(time.Hour)
	require.NoError(t, a.apply(ActivityChange{Revision: 3, Action: "save", Config: cfg}, now))
	require.Equal(t, "paused", a.Phase)
	require.NoError(t, a.apply(ActivityChange{Revision: 4, Action: "resume"}, now))
	require.Equal(t, "active", a.Phase)
	a.Issued = a.Budget
	require.Equal(t, "exhausted", a.phaseAt(now))
	require.ErrorIs(t, a.apply(ActivityChange{Revision: 5, Action: "save", Config: cfg}, cfg.EndsAt), ErrActivityLocked)
}

func TestActivityDailyLimitOptionalAndEditable(t *testing.T) {
	c := ActivityTemplate()
	require.Zero(t, c.DailyBudget)
	now := time.Now()
	c.GroupID, c.StartsAt, c.EndsAt = 1, now, now.Add(time.Hour)
	for _, limit := range []int64{-1, 249_999_999, c.Budget + 1} {
		c.DailyBudget = limit
		require.ErrorIs(t, c.validate(false), ErrActivityInvalid)
	}
	c.DailyBudget = 250_000_000
	a := Activity{State: "draft"}
	require.NoError(t, a.apply(ActivityChange{Action: "publish", Config: c}, now))
	c.DailyBudget = 0
	require.NoError(t, a.apply(ActivityChange{Action: "save", Revision: a.Revision, Config: c}, now))
	require.Zero(t, a.DailyBudget)
}

func TestActivityVisibilityIndependentOfPublicationAndClock(t *testing.T) {
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	c := ActivityTemplate()
	c.GroupID, c.StartsAt, c.EndsAt = 123, start, start.Add(24*time.Hour)
	a := Activity{State: "draft"}
	change := func(action string, now time.Time) error {
		return a.apply(ActivityChange{Action: action, Config: c, Revision: a.Revision}, now)
	}
	before := start.Add(-time.Minute)
	require.NoError(t, change("save", before))
	require.True(t, a.Hidden)
	require.ErrorIs(t, change("show", before), ErrActivityLocked)
	require.NoError(t, change("publish_hidden", before))
	require.True(t, a.Hidden)
	require.Equal(t, "upcoming", a.Phase)
	require.NoError(t, change("show", before))
	require.False(t, a.Hidden)
	require.Equal(t, "upcoming", a.Phase)
	require.ErrorIs(t, change("show", before), ErrActivityLocked)
	require.NoError(t, change("hide", before))
	require.Equal(t, "active", a.phaseAt(start))
	require.True(t, a.Hidden)
	require.ErrorIs(t, change("publish", start), ErrActivityLocked)
	c.StartsAt = start.Add(time.Hour)
	require.ErrorIs(t, change("save", start), ErrActivityLocked)
	c.StartsAt = start
	require.NoError(t, change("pause", start))
	require.NoError(t, change("show", start))
	require.Equal(t, "paused", a.Phase)
	require.NoError(t, change("hide", start))
	require.NoError(t, change("resume", start))
	require.True(t, a.Hidden)
	require.NoError(t, change("show", c.EndsAt))
	require.Equal(t, "ended", a.Phase)
	require.Equal(t, ActivityTemplate().Title, a.Title)
	require.ErrorIs(t, change("resume", c.EndsAt), ErrActivityLocked)
}

func TestActivityEarlyClosureNeedsAnExplicitAction(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	c := ActivityTemplate()
	c.GroupID, c.StartsAt, c.EndsAt = 123, now.Add(-time.Hour), now.Add(24*time.Hour)
	a := Activity{State: "published", Hidden: true, ActivityConfig: c, Revision: 7}
	shorten := func(at time.Time) error {
		return a.apply(ActivityChange{Action: "shorten", Revision: a.Revision, Config: ActivityConfig{EndsAt: at}}, now)
	}
	for _, invalid := range []time.Time{now.Add(-time.Minute), now, c.EndsAt, c.EndsAt.Add(time.Hour)} {
		require.ErrorIs(t, shorten(invalid), ErrActivityInvalid)
	}
	require.Equal(t, int64(7), a.Revision)
	require.NoError(t, shorten(now.Add(time.Hour)))
	require.Equal(t, "active", a.Phase)
	require.Equal(t, "ended", a.phaseAt(now.Add(time.Hour)))
	require.True(t, a.Hidden)
	require.Equal(t, c.ActivitySettings, a.ActivitySettings)
	require.ErrorIs(t, a.apply(ActivityChange{Action: "end_now", Revision: 7}, now), ErrActivityStale)
	require.NoError(t, a.apply(ActivityChange{Action: "end_now", Revision: 8}, now))
	require.Equal(t, "ended", a.Phase)
	require.True(t, a.EndsAt.Equal(now))
	require.True(t, a.Hidden)
	require.ErrorIs(t, a.apply(ActivityChange{Action: "save", Config: c, Revision: 9}, now), ErrActivityLocked)
	require.ErrorIs(t, shorten(now.Add(time.Hour)), ErrActivityLocked)
	a = Activity{State: "draft", ActivityConfig: c}
	require.ErrorIs(t, shorten(now.Add(time.Hour)), ErrActivityLocked)
	a.State, a.StartsAt = "published", now.Add(time.Hour)
	require.ErrorIs(t, shorten(a.StartsAt), ErrActivityInvalid)
	require.ErrorIs(t, a.apply(ActivityChange{Action: "end_now"}, now), ErrActivityInvalid)
	require.NoError(t, shorten(now.Add(2*time.Hour)))
	require.Equal(t, "upcoming", a.Phase)
}

func TestActivityRejectsUnusableSettings(t *testing.T) {
	for _, mutate := range []func(*ActivityConfig){
		func(c *ActivityConfig) { c.Title = "  " },
		func(c *ActivityConfig) { c.Theme = "custom" },
		func(c *ActivityConfig) { c.StartsAt = c.EndsAt },
		func(c *ActivityConfig) { c.Budget = 59_999_999 },
		func(c *ActivityConfig) { c.Budget = 1 << 53 },
		func(c *ActivityConfig) { c.Rules.Inviter = nil },
	} {
		cfg := ActivityTemplate()
		cfg.StartsAt = time.Now()
		cfg.EndsAt = cfg.StartsAt.Add(time.Hour)
		mutate(&cfg)
		require.ErrorIs(t, cfg.validate(false), ErrActivityInvalid)
	}
}

func TestActivityUsageFunding(t *testing.T) {
	group := &Group{ID: 42, Status: StatusActive, SubscriptionType: SubscriptionTypeStandard, IsExclusive: true}
	k := &APIKey{ID: 24, UserID: 7, Group: group, GroupID: &group.ID, BillingSource: APIKeyBillingActivity,
		Activity: &ActivityAllowance{CampaignID: 1, GroupID: group.ID, AdmittedAt: time.Now(), Remaining: 1000}}
	p := &postUsageBillingParams{APIKey: k, User: &User{ID: k.UserID}, Account: &Account{ID: 5, Type: AccountTypeAPIKey, Extra: map[string]any{"quota_daily_limit": 1.0}}, AccountRateMultiplier: 2, Cost: &CostBreakdown{ActualCost: 9, TotalCost: 3}}
	log := &UsageLog{InputTokens: 125, OutputTokens: 17, CacheReadTokens: 31, CacheCreationTokens: 4, GroupID: &group.ID, ActualCost: 9, TotalCost: 3}
	cmd := buildUsageBillingCommand("activity-test", log, p)
	require.NotNil(t, cmd)
	require.Equal(t, k.Activity, cmd.Activity)
	require.Equal(t, BillingTypeActivity, cmd.BillingType)
	require.Equal(t, BillingTypeActivity, log.BillingType)
	require.Equal(t, 177, cmd.InputTokens+cmd.OutputTokens+cmd.CacheReadTokens+cmd.CacheCreationTokens)
	require.Zero(t, log.ActualCost)
	require.Equal(t, 3.0, log.TotalCost)
	require.Zero(t, cmd.BalanceCost)
	require.Zero(t, cmd.TeamCost)
	require.Zero(t, cmd.SubscriptionCost)
	require.Nil(t, cmd.SubscriptionID)
	require.Equal(t, 6.0, cmd.AccountQuotaCost)
	fp := cmd.RequestFingerprint
	k.Activity.AdmittedAt = time.Now().Add(time.Minute)
	k.Activity.Remaining = 900
	require.Equal(t, fp, buildUsageBillingCommand("activity-test", log, p).RequestFingerprint)
	k.Activity.CampaignID++
	require.NotEqual(t, fp, buildUsageBillingCommand("activity-test", log, p).RequestFingerprint)
	// Free user pricing still spends tokens.
	p.Cost.ActualCost = 0
	require.Equal(t, BillingTypeActivity, buildUsageBillingCommand("zero-price", log, p).BillingType)
	p.Cost.ActualCost = 9
	_, err := applyUsageBilling(t.Context(), "test", log, p, &billingDeps{}, nil)
	require.ErrorIs(t, err, ErrBillingServiceUnavailable)
	require.Nil(t, buildUsageBillingCommand("test", nil, p))
	p.IsSubscriptionBill = true
	require.Nil(t, buildUsageBillingCommand("test", log, p))
	p.IsSubscriptionBill = false
	k.RouteGroupIDs = []int64{group.ID, 55}
	require.Nil(t, buildUsageBillingCommand("test", log, p))
	k.RouteGroupIDs = nil
	k.Activity.GroupID++
	require.Nil(t, buildUsageBillingCommand("test", log, p))
	k.Activity = nil
	require.Nil(t, buildUsageBillingCommand("test", log, p))
	_, err = applyUsageBilling(t.Context(), "test", log, p, &billingDeps{}, nil)
	require.ErrorIs(t, err, ErrBillingServiceUnavailable)
}

func TestActivityUpcomingMayEditRulesUntilOriginalStart(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	c := ActivityTemplate()
	c.GroupID, c.StartsAt, c.EndsAt = 1, now.Add(time.Hour), now.Add(24*time.Hour)
	a := Activity{State: "paused", Hidden: true, ActivityConfig: c}
	c.Rules = NewYearInvitationRules()
	c.Rules.Inviter[0].Tokens++
	c.StartsAt = now.Add(-time.Minute)
	save := func() error { return a.apply(ActivityChange{Action: "save", Config: c, Revision: a.Revision}, now) }
	require.ErrorIs(t, save(), ErrActivityLocked)
	c.StartsAt, c.EndsAt = now.Add(2*time.Hour), now.Add(4*time.Hour)
	c.GroupID = 0
	require.ErrorIs(t, save(), ErrActivityGroup)
	c.GroupID = 2
	require.NoError(t, save())
	require.True(t, a.Hidden)
	require.Equal(t, "paused", a.State)
	require.Equal(t, c, a.ActivityConfig)
	now = c.StartsAt
	c.StartsAt = now.Add(time.Minute)
	require.ErrorIs(t, save(), ErrActivityLocked)
}

func TestActivityUpcomingCaptchaConfiguration(t *testing.T) {
	now := time.Now().UTC()
	c := ActivityTemplate()
	c.StartsAt, c.EndsAt, c.GroupID = now.Add(time.Hour), now.Add(2*time.Hour), 1
	a := Activity{State: "published", ActivityConfig: c}
	a.ClaimAliyun = false
	change := ActivityChange{Action: "save", Config: c, AliyunConfigError: ErrAliyunCaptchaNotConfigured}
	require.ErrorIs(t, a.apply(change, now), ErrAliyunCaptchaNotConfigured)
	a.State = "draft"
	require.NoError(t, a.apply(change, now))
}
