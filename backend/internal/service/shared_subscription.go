package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// QuotaGroup keeps the purchased allowance separate from the group pricing a request.
func (s *UserSubscription) QuotaGroup(requestGroup *Group) *Group {
	if s != nil && s.Group != nil {
		return s.Group
	}
	return requestGroup
}

func canBindSubscriptionGroup(user *User, group *Group, subscribedGroups map[int64]bool) bool {
	return subscribedGroups[group.ID] || user.CanBindGroup(group.ID, group.IsExclusive)
}

// A route grant is sufficient for either funding source. Only consult subscriptions
// when a private legacy route may have been granted by a previous purchase.
func canBindAPIKeyGroup(ctx context.Context, repo UserSubscriptionRepository, user *User, group *Group) (bool, error) {
	if user.Enterprise {
		return user.EnterpriseGroupAllowed(group), nil
	}
	if group.IsSubscriptionTemplate() {
		return false, nil
	}
	if user.CanBindGroup(group.ID, group.IsExclusive) {
		return true, nil
	}
	if !group.UsesSubscriptionGroupAccess() {
		return false, nil
	}
	if repo == nil {
		return false, ErrBillingServiceUnavailable
	}
	subs, err := repo.ListActiveByUserID(ctx, user.ID)
	if err != nil {
		return false, err
	}
	now := time.Now()
	for i := range subs {
		if subs[i].activeForUser(user.ID, now) && subs[i].grantsGroup(group.ID) {
			return true, nil
		}
	}
	return false, nil
}

func (s *UserSubscription) activeForUser(userID int64, now time.Time) bool {
	return s.UserID == userID && s.Status == SubscriptionStatusActive && s.DeletedAt == nil &&
		!s.StartsAt.After(now) && s.ExpiresAt.After(now)
}

func (s *UserSubscription) grantsGroup(id int64) bool {
	return s.GroupID == id || (s.LegacyRouteGroupID != nil && *s.LegacyRouteGroupID == id)
}

func activeSubscriptionGroups(subs []UserSubscription, userID int64, now time.Time) map[int64]bool {
	groups := make(map[int64]bool)
	for i := range subs {
		sub := &subs[i]
		if sub.activeForUser(userID, now) {
			groups[sub.GroupID] = true
			if sub.LegacyRouteGroupID != nil {
				groups[*sub.LegacyRouteGroupID] = true
			}
		}
	}
	return groups
}

// ResolveBillingSubscription selects the allowance for a request using the key's billing source.
func (s *SubscriptionService) ResolveBillingSubscription(ctx context.Context, key *APIKey) (*UserSubscription, error) {
	return s.resolveSharedSubscription(ctx, key, true, 0)
}

// Batch jobs must fit their complete hold in one allowance before submission.
func (s *SubscriptionService) ResolveBillingSubscriptionForCost(ctx context.Context, key *APIKey, cost float64) (*UserSubscription, error) {
	return s.resolveSharedSubscription(ctx, key, true, cost)
}

// ResolveSubscriptionForUsage does not activate or reset persisted usage windows.
func (s *SubscriptionService) ResolveSubscriptionForUsage(ctx context.Context, key *APIKey) (*UserSubscription, error) {
	return s.resolveSharedSubscription(ctx, key, false, 0)
}

func (s *SubscriptionService) resolveSharedSubscription(ctx context.Context, key *APIKey, maintain bool, cost float64) (*UserSubscription, error) {
	if key == nil || key.User == nil {
		return nil, ErrBillingServiceUnavailable
	}
	user, requestGroup := key.User, key.Group
	if user.Enterprise {
		if key.IsTeam() || key.EffectiveBillingSource() != APIKeyBillingBalance {
			return nil, ErrEnterpriseBalanceOnly
		}
		if !user.EnterpriseGroupAllowed(requestGroup) {
			return nil, ErrGroupNotAllowed
		}
		return nil, nil
	}
	if key.IsActivity() {
		if !key.ActivityGroupAllowed() {
			return nil, ErrGroupNotAllowed
		}
		return nil, nil
	}
	if key.IsTeam() {
		if requestGroup == nil || requestGroup.UsesSubscriptionGroupAccess() || requestGroup.IsSubscriptionTemplate() || !user.CanBindGroup(requestGroup.ID, requestGroup.IsExclusive) {
			return nil, ErrGroupNotAllowed
		}
		return nil, nil
	}
	useSubscription := key.EffectiveBillingSource() == APIKeyBillingSubscription
	if (requestGroup == nil && useSubscription) || (requestGroup != nil && requestGroup.IsSubscriptionTemplate()) {
		return nil, ErrGroupNotAllowed
	}
	canAccessGroup := requestGroup == nil || user.CanBindGroup(requestGroup.ID, requestGroup.IsExclusive)
	if !canAccessGroup && !requestGroup.UsesSubscriptionGroupAccess() {
		return nil, ErrGroupNotAllowed
	}
	if !useSubscription && canAccessGroup {
		return nil, nil
	}
	if s == nil || s.userSubRepo == nil {
		return nil, ErrBillingServiceUnavailable
	}
	subs, err := s.userSubRepo.ListActiveByUserID(ctx, user.ID)
	if err != nil {
		return nil, ErrBillingServiceUnavailable.WithCause(err)
	}
	now := s.now()
	// Compact the fresh repository result in place. Any active subscription can grant route access.
	active := subs[:0]
	for i := range subs {
		sub := &subs[i]
		if !sub.activeForUser(user.ID, now) {
			continue
		}
		canAccessGroup = canAccessGroup || sub.grantsGroup(requestGroup.ID)
		if useSubscription && (key.BillingSubscriptionID == nil || *key.BillingSubscriptionID == sub.ID) {
			active = append(active, *sub)
		}
	}
	if !canAccessGroup {
		return nil, ErrGroupNotAllowed
	}
	if !useSubscription {
		return nil, nil
	}
	if len(active) == 0 {
		return nil, ErrSubscriptionNotFound
	}
	if len(active) > 1 {
		sort.Slice(active, func(i, j int) bool {
			if active[i].ExpiresAt.Equal(active[j].ExpiresAt) {
				return active[i].ID < active[j].ID
			}
			return active[i].ExpiresAt.Before(active[j].ExpiresAt)
		})
	}
	var exhausted error
	var firstExhausted *UserSubscription
	for i := range active {
		sub := &active[i]
		if sub.Group == nil && s.groupRepo != nil {
			sub.Group, err = s.groupRepo.GetByID(ctx, sub.GroupID)
			if err != nil {
				return nil, ErrBillingServiceUnavailable.WithCause(err)
			}
		}
		if sub.Group == nil || sub.Group.ID != sub.GroupID {
			return nil, ErrBillingServiceUnavailable
		}
		quotaGroup := sub.Group
		maintenance, checkErr := s.ValidateAndCheckLimits(sub, quotaGroup)
		if maintenance && maintain {
			sub, err = s.EnsureWindowMaintenance(ctx, sub)
			if err != nil {
				return nil, ErrBillingServiceUnavailable.WithCause(err)
			}
			if sub.Group == nil {
				sub.Group = quotaGroup
			}
			_, checkErr = s.ValidateAndCheckLimits(sub, quotaGroup)
		}
		if checkErr == nil && maintain && s.billingCacheService != nil {
			checkErr = s.billingCacheService.checkSubscriptionEligibility(ctx, user.ID, quotaGroup, sub)
		}
		if checkErr == nil && cost > 0 {
			checkErr = s.CheckUsageLimits(ctx, sub, quotaGroup, cost)
		}
		if checkErr == nil {
			return sub, nil
		}
		if !errors.Is(checkErr, ErrDailyLimitExceeded) && !errors.Is(checkErr, ErrWeeklyLimitExceeded) && !errors.Is(checkErr, ErrMonthlyLimitExceeded) {
			return nil, checkErr
		}
		if key.BillingSubscriptionID != nil {
			return sub, selectedSubscriptionLimitError(sub, checkErr)
		}
		if exhausted == nil {
			exhausted = checkErr
			firstExhausted = sub
		}
	}
	// Read-only usage endpoints may display the exhausted allowance; callers must honor the error.
	return firstExhausted, exhausted
}

func selectedSubscriptionLimitError(sub *UserSubscription, limitErr error) error {
	detail := infraerrors.Clone(infraerrors.FromError(limitErr))
	detail.Message = fmt.Sprintf("%s (#%d): %s", sub.Group.Name, sub.ID, detail.Message)
	var reset *time.Time
	switch {
	case errors.Is(limitErr, ErrDailyLimitExceeded):
		reset = sub.DailyResetTime()
	case errors.Is(limitErr, ErrWeeklyLimitExceeded):
		reset = sub.WeeklyResetTime()
	case errors.Is(limitErr, ErrMonthlyLimitExceeded):
		reset = sub.MonthlyResetTime()
	}
	if reset != nil && reset.Before(sub.ExpiresAt) {
		detail.Message += "; resets at " + reset.Format(time.RFC3339)
	} else if reset != nil {
		detail.Message += "; subscription expires at " + sub.ExpiresAt.Format(time.RFC3339)
	}
	return detail
}
