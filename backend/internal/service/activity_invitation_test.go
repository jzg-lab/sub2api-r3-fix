//go:build unit

package service

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestActivityInvitationNewYearLadder(t *testing.T) {
	rules := NewYearInvitationRules()
	const million = 1_000_000
	totals := []int64{20, 40, 60, 90, 120, 160, 200, 240, 280, 340,
		360, 380, 400, 420, 440, 460, 480, 500, 520, 560,
		580, 600, 620, 640, 660, 680, 700, 720, 740, 780,
		800, 820, 840, 860, 880, 900, 920, 940, 960, 1000}
	hours := []int{24, 32, 40, 48, 54, 60, 66, 72}
	var earned int64
	pool := int64(1800 * million)
	for i, total := range totals {
		q, err := rules.Quote(i, pool)
		require.NoError(t, err)
		require.Equal(t, ActivityInvitationStep{Tokens: 20 * million, Hours: 24}, q.Newcomer)
		require.Equal(t, hours[min(i, 7)], q.Inviter.Hours)
		earned += q.Inviter.Tokens
		require.Equal(t, total*million, earned)
		pool -= q.Inviter.Tokens + q.Newcomer.Tokens
	}
	require.Len(t, rules.Inviter, 40)
	require.Zero(t, pool)
	require.Equal(t, int64(1000*million), earned)
	q, err := rules.Quote(40, 20*million)
	require.NoError(t, err)
	require.Zero(t, q.Inviter)
	require.Equal(t, rules.Newcomer, q.Newcomer)
}

func TestActivityInvitationPoolAllOrNothing(t *testing.T) {
	rules := NewYearInvitationRules()
	for _, tt := range []struct {
		before int
		need   int64
	}{{0, 40_000_000}, {3, 50_000_000}, {5, 60_000_000}, {9, 80_000_000}, {10, 40_000_000}, {19, 60_000_000}, {29, 60_000_000}, {39, 60_000_000}, {40, 20_000_000}} {
		q, err := rules.Quote(tt.before, tt.need-1)
		require.ErrorIs(t, err, ErrActivityPoolInsufficient)
		require.Zero(t, q)
		q, err = rules.Quote(tt.before, tt.need)
		require.NoError(t, err)
		require.Equal(t, tt.need, q.Inviter.Tokens+q.Newcomer.Tokens)
	}
}

func TestActivityInvitationExpiry(t *testing.T) {
	start := time.Date(2027, 1, 1, 10, 0, 0, 0, time.FixedZone("CST", 8*3600))
	rules := NewYearInvitationRules()
	second, err := rules.Quote(1, math.MaxInt64)
	require.NoError(t, err)
	now := start.Add(5 * time.Hour)
	firstEnd := start.Add(24 * time.Hour)
	extended := second.ExtendExpiry(start, firstEnd, now)
	require.Equal(t, start.Add(32*time.Hour), extended)
	require.Equal(t, extended, second.ExtendExpiry(start, extended, now))
	require.Equal(t, now.Add(32*time.Hour), second.Inviter.ExpiresAt(now))
	require.Equal(t, now.Add(24*time.Hour), second.Newcomer.ExpiresAt(now))
	require.Equal(t, firstEnd, second.ExtendExpiry(start, firstEnd, firstEnd))
	require.Equal(t, firstEnd, second.ExtendExpiry(start, firstEnd, firstEnd.Add(time.Hour)))

	last, err := rules.Quote(7, math.MaxInt64)
	require.NoError(t, err)
	capped := last.ExtendExpiry(start, extended, extended.Add(-time.Second))
	require.Equal(t, start.Add(72*time.Hour), capped)
	require.Equal(t, capped, second.ExtendExpiry(start, capped, now))
	afterCap, err := rules.Quote(40, math.MaxInt64)
	require.NoError(t, err)
	require.Equal(t, firstEnd, afterCap.ExtendExpiry(start, firstEnd, now))
}

func TestActivityInvitationCustomRules(t *testing.T) {
	rules := ActivityInvitationRules{
		Newcomer: ActivityInvitationStep{Tokens: 40, Hours: 3},
		Inviter:  []ActivityInvitationStep{{Tokens: 60, Hours: 4}},
	}
	q, err := rules.Quote(0, 100)
	require.NoError(t, err)
	require.Equal(t, rules.Inviter[0], q.Inviter)
	require.Equal(t, rules.Newcomer, q.Newcomer)
	_, err = rules.Quote(-1, 100)
	require.Error(t, err)
	_, err = rules.Quote(0, -1)
	require.Error(t, err)
}

func TestActivityInvitationInvalidRules(t *testing.T) {
	for _, change := range []func(*ActivityInvitationRules){
		func(r *ActivityInvitationRules) { r.Inviter = nil },
		func(r *ActivityInvitationRules) { r.Newcomer.Tokens = 0 },
		func(r *ActivityInvitationRules) { r.Newcomer.Hours = -1 },
		func(r *ActivityInvitationRules) { r.Inviter[0].Hours = math.MaxInt },
		func(r *ActivityInvitationRules) { r.Inviter[0].Tokens = -1 },
		func(r *ActivityInvitationRules) { r.Inviter[1].Hours = 23 },
		func(r *ActivityInvitationRules) { r.Inviter[0].Tokens = math.MaxInt64 - r.Newcomer.Tokens },
		func(r *ActivityInvitationRules) { r.Newcomer.Tokens = math.MaxInt64 },
	} {
		rules := NewYearInvitationRules()
		change(&rules)
		q, err := rules.Quote(0, math.MaxInt64)
		require.Error(t, err)
		require.Zero(t, q)
	}
	require.NoError(t, NewYearInvitationRules().Validate())
}
