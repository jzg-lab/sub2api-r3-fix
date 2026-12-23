//go:build unit

package service

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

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
		func(c *ActivityConfig) { c.Concurrency++ },
		func(c *ActivityConfig) { c.TPM-- },
		func(c *ActivityConfig) { c.Burst++ },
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
		func(c *ActivityConfig) { c.Concurrency = 0 },
		func(c *ActivityConfig) { c.Burst = c.TPM - 1 },
		func(c *ActivityConfig) { c.Rules.Inviter = nil },
	} {
		cfg := ActivityTemplate()
		cfg.StartsAt = time.Now()
		cfg.EndsAt = cfg.StartsAt.Add(time.Hour)
		mutate(&cfg)
		require.ErrorIs(t, cfg.validate(), ErrActivityInvalid)
	}
}
