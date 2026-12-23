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

func TestActivityChallengePolicy(t *testing.T) {
	ctx := t.Context()
	s := newAuthServiceForCaptchaTest(map[string]string{}, false, nil, nil)
	passed, err := s.VerifyActivityCaptcha(ctx, CaptchaProof{}, "192.0.2.1")
	require.NoError(t, err)
	require.False(t, passed)
	verifier := &tencentCaptchaVerifierStub{response: &TencentCaptchaVerifyResponse{CaptchaCode: 1}}
	s = newAuthServiceForCaptchaTest(tencentCaptchaSettings(), false, nil, verifier)
	passed, err = s.VerifyActivityCaptcha(ctx, CaptchaProof{}, "192.0.2.1")
	require.Error(t, err)
	require.False(t, passed)
	passed, err = s.VerifyActivityCaptcha(ctx, CaptchaProof{TencentTicket: "ticket", TencentRandstr: "rand"}, "192.0.2.1")
	require.NoError(t, err)
	require.True(t, passed)
	require.Equal(t, 1, verifier.calls)
}

func TestActivityClockAndImmutablePublication(t *testing.T) {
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
	for _, mutate := range []func(*ActivityConfig){
		func(c *ActivityConfig) { c.Title += "!" },
		func(c *ActivityConfig) { c.Description += "!" },
		func(c *ActivityConfig) { c.Theme = "jade" },
		func(c *ActivityConfig) { c.Budget-- },
		func(c *ActivityConfig) { c.GroupID++ },
		func(c *ActivityConfig) { c.EndsAt = c.EndsAt.Add(-time.Minute) },
		func(c *ActivityConfig) { c.StartsAt = c.StartsAt.Add(-time.Hour) },
		func(c *ActivityConfig) { c.Rules.Inviter[0].Tokens++ },
		func(c *ActivityConfig) { c.Rules.Newcomer.Hours++ },
	} {
		changed := cfg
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

func TestActivityRejectsUnusableSettings(t *testing.T) {
	for _, mutate := range []func(*ActivityConfig){
		func(c *ActivityConfig) { c.Title = "  " },
		func(c *ActivityConfig) { c.Theme = "custom" },
		func(c *ActivityConfig) { c.StartsAt = c.EndsAt },
		func(c *ActivityConfig) { c.Budget = 29_999_999 },
		func(c *ActivityConfig) { c.Budget = 1 << 53 },
		func(c *ActivityConfig) { c.Rules.Inviter = nil },
	} {
		cfg := ActivityTemplate()
		cfg.StartsAt = time.Now()
		cfg.EndsAt = cfg.StartsAt.Add(time.Hour)
		mutate(&cfg)
		require.ErrorIs(t, cfg.validate(), ErrActivityInvalid)
	}
}
