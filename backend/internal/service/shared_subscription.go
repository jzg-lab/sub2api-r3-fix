package service

import (
	"context"
	"errors"
	"sort"
	"time"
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
	return activeSubscriptionGroups(subs, user.ID, time.Now())[group.ID], nil
}

func activeSubscriptionGroups(subs []UserSubscription, userID int64, now time.Time) map[int64]bool {
	groups := make(map[int64]bool)
	for _, sub := range subs {
		if sub.UserID == userID && sub.Status == SubscriptionStatusActive && sub.DeletedAt == nil && !sub.StartsAt.After(now) && sub.ExpiresAt.After(now) {
			groups[sub.GroupID] = true
			if sub.LegacyRouteGroupID != nil {
				groups[*sub.LegacyRouteGroupID] = true
			}
		}
	}
	return groups
}

// The 287 ledger entry commits atomically with the change to per-key billing.
func (s *SubscriptionService) allowanceMigrated(ctx context.Context) (bool, error) {
	if s.allowanceCutover.Load() {
		return true, nil
	}
	rows, err := s.entClient.QueryContext(ctx, "SELECT 1 FROM schema_migrations WHERE filename='287_migrate_platform_subscription_allowances.sql'")
	if err != nil {
		return false, ErrBillingServiceUnavailable.WithCause(err)
	}
	defer func() { _ = rows.Close() }()
	applied := rows.Next()
	if err := rows.Err(); err != nil {
		return false, ErrBillingServiceUnavailable.WithCause(err)
	}
	if applied {
		s.allowanceCutover.Store(true)
	}
	return applied, nil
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
	useSubscription := key.EffectiveBillingSource() == APIKeyBillingSubscription
	// While r17.17 still owns connections all slots must honor its billing contract.
	// The migration ledger changes in the same transaction as the route split.
	priorPolicy := false
	if requestGroup != nil && s != nil && s.entClient != nil {
		applied, err := s.allowanceMigrated(ctx)
		if err != nil {
			return nil, err
		}
		if !applied {
			priorPolicy = true
			useSubscription = true
		}
	}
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
	legacyAccess := false
	active := make([]UserSubscription, 0, len(subs))
	for _, sub := range subs {
		if sub.UserID == user.ID && sub.Status == SubscriptionStatusActive && sub.DeletedAt == nil &&
			!sub.StartsAt.After(now) && sub.ExpiresAt.After(now) {
			active = append(active, sub)
			legacyAccess = legacyAccess || (requestGroup != nil && (sub.GroupID == requestGroup.ID || (sub.LegacyRouteGroupID != nil && *sub.LegacyRouteGroupID == requestGroup.ID)))
		}
	}
	if !canAccessGroup && !legacyAccess {
		if priorPolicy && len(active) == 0 {
			return nil, ErrSubscriptionNotFound
		}
		return nil, ErrGroupNotAllowed
	}
	if !useSubscription {
		return nil, nil
	}
	if len(active) == 0 {
		if priorPolicy {
			return nil, nil
		}
		return nil, ErrSubscriptionNotFound
	}
	sort.Slice(active, func(i, j int) bool {
		if active[i].ExpiresAt.Equal(active[j].ExpiresAt) {
			return active[i].ID < active[j].ID
		}
		return active[i].ExpiresAt.Before(active[j].ExpiresAt)
	})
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
		if exhausted == nil {
			exhausted = checkErr
			firstExhausted = sub
		}
	}
	// Read-only usage endpoints may display the exhausted allowance; callers must honor the error.
	return firstExhausted, exhausted
}
