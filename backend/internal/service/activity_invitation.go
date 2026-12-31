package service

import (
	"errors"
	"math"
	"time"
)

// Each step describes one approved invitation, not the cumulative reward.
type ActivityInvitationStep struct {
	Tokens int64 `json:"tokens"`
	Hours  int   `json:"hours"`
}

type ActivityInvitationRules struct {
	Newcomer ActivityInvitationStep   `json:"newcomer"`
	Inviter  []ActivityInvitationStep `json:"inviter"`
}

func NewYearInvitationRules() ActivityInvitationRules {
	const base = 50_000_000
	rules := ActivityInvitationRules{Newcomer: ActivityInvitationStep{Tokens: base, Hours: 24}}
	for i, hours := range []int{24, 32, 40, 48, 54, 60, 66, 72, 72, 72, 72, 72, 72, 72, 72} {
		tokens := int64(base)
		switch i + 1 {
		case 5, 10:
			tokens = 2 * base
		case 15:
			tokens = 4 * base
		}
		rules.Inviter = append(rules.Inviter, ActivityInvitationStep{Tokens: tokens, Hours: hours})
	}
	return rules
}

func (s ActivityInvitationStep) valid() bool {
	return s.Tokens > 0 && s.Hours > 0 && s.Hours <= int(math.MaxInt64/int64(time.Hour))
}

func (r ActivityInvitationRules) Validate() error {
	if !r.Newcomer.valid() || len(r.Inviter) == 0 {
		return errors.New("missing or invalid activity invitation rewards")
	}
	var total int64
	for i, step := range r.Inviter {
		if !step.valid() || (i > 0 && step.Hours < r.Inviter[i-1].Hours) {
			return errors.New("invalid invitation step or decreasing validity")
		}
		if step.Tokens > math.MaxInt64-total || step.Tokens > math.MaxInt64-r.Newcomer.Tokens {
			return errors.New("activity invitation token total overflows")
		}
		total += step.Tokens
	}
	return nil
}

var ErrActivityPoolInsufficient = errors.New("activity pool cannot cover the invitation rewards")

// Quote is a calculation only. The caller must check eligibility and lock the
// approved count and remaining pool in the same transaction as the grants.
type ActivityInvitationQuote struct {
	Newcomer ActivityInvitationStep
	Inviter  ActivityInvitationStep // Zero after the last step.
}

func (r ActivityInvitationRules) Quote(approvedBefore int, remainingTokens int64) (ActivityInvitationQuote, error) {
	if err := r.Validate(); err != nil {
		return ActivityInvitationQuote{}, err
	}
	if approvedBefore < 0 || remainingTokens < 0 {
		return ActivityInvitationQuote{}, errors.New("negative invitation count or pool")
	}
	q := ActivityInvitationQuote{Newcomer: r.Newcomer}
	if approvedBefore < len(r.Inviter) {
		q.Inviter = r.Inviter[approvedBefore]
	}
	if remainingTokens < q.Newcomer.Tokens+q.Inviter.Tokens {
		return ActivityInvitationQuote{}, ErrActivityPoolInsufficient
	}
	return q, nil
}

// ExpiresAt uses the original grant time even when a later step extends a lot.
func (s ActivityInvitationStep) ExpiresAt(grantedAt time.Time) time.Time {
	return grantedAt.Add(time.Duration(s.Hours) * time.Hour)
}

// ExtendExpiry applies only to active inviter grants from the same campaign.
func (q ActivityInvitationQuote) ExtendExpiry(grantedAt, expiresAt, now time.Time) time.Time {
	if q.Inviter.Tokens == 0 || now.Before(grantedAt) || !now.Before(expiresAt) {
		return expiresAt
	}
	if next := q.Inviter.ExpiresAt(grantedAt); next.After(expiresAt) {
		return next
	}
	return expiresAt
}
