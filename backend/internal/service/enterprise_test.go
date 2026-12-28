//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnterprisePriceScope(t *testing.T) {
	groups := []Group{{ID: 10, Platform: "anthropic", RateMultiplier: 0.5}, {ID: 20, Platform: "anthropic", RateMultiplier: 1}}
	plaza := newPlazaService([]Channel{
		plazaPricedChannel(1, "shared", []int64{10, 20}, "anthropic", "claude-sonnet"),
		plazaPricedChannel(2, "private", []int64{20}, "anthropic", "claude-opus"),
	}, groups, nil)
	got, err := plaza.ListGroupsFor(t.Context(), map[int64]struct{}{10: {}})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.EqualValues(t, 10, got[0].ID)
	require.Len(t, got[0].Models, 1)
	require.Equal(t, "claude-sonnet", got[0].Models[0].Name)
	require.Equal(t, 3e-6, *got[0].Models[0].Pricing.InputPrice)
	got, err = plaza.ListGroupsFor(t.Context(), map[int64]struct{}{})
	require.NoError(t, err)
	require.Empty(t, got)
	got, err = plaza.ListGroups(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestEnterpriseSnapshotAndCreditRules(t *testing.T) {
	id := int64(42)
	s := &APIKeyService{}
	u := &User{ID: 1, Enterprise: true, RestrictPublicGroups: true, AllowedGroups: []int64{id}}
	k := &APIKey{ID: 2, UserID: 1, User: u, GroupID: &id, Group: &Group{ID: id, Status: StatusActive}, BillingSource: APIKeyBillingBalance}
	snapshot := s.snapshotFromAPIKey(t.Context(), k)
	restored := s.snapshotToAPIKey("key", snapshot)
	require.True(t, restored.User.Enterprise)
	require.False(t, restored.User.CanBindGroup(9, false))
	_, _, err := s.validateAPIKeyGroupRoutes(t.Context(), u, nil, nil)
	require.ErrorIs(t, err, ErrGroupNotAllowed)
	var subscriptions *SubscriptionService
	sub, err := subscriptions.ResolveSubscriptionForUsage(t.Context(), k)
	require.NoError(t, err)
	require.Nil(t, sub)
	k.BillingSource = APIKeyBillingSubscription
	_, err = subscriptions.ResolveSubscriptionForUsage(t.Context(), k)
	require.ErrorIs(t, err, ErrEnterpriseBalanceOnly)
	k.BillingSource = APIKeyBillingBalance
	rate := 25.0
	quote := quoteRechargeBonus(&PaymentConfig{BalanceRechargeMultiplier: 10, RechargeBonusTiers: []RechargeBonusTier{{BonusPercent: rate}}}, 100, "CNY")
	require.Equal(t, 1250.0, quote.Credited)
	require.Equal(t, 250.0, quote.Bonus)
	require.Equal(t, 100.0, quote.PayBase)
	log := &UsageLog{GroupID: &id}
	k.EnterpriseRefs = &EnterpriseRefs{Project: "agent-1"}
	cmd := buildUsageBillingCommand("a", log, &postUsageBillingParams{User: u, APIKey: k, Account: &Account{ID: 5}, Cost: &CostBreakdown{ActualCost: 1.25, TotalCost: 2.5}})
	require.Equal(t, 1.25, cmd.BalanceCost)
	require.Equal(t, "agent-1", cmd.EnterpriseUsage.EnterpriseRefs.Project)
	u.Enterprise = false
	cmd = buildUsageBillingCommand("b", &UsageLog{}, &postUsageBillingParams{User: u, APIKey: k, Account: &Account{ID: 5}, Cost: &CostBreakdown{ActualCost: 1.25, TotalCost: 2.5}})
	require.Nil(t, cmd.EnterpriseUsage)
	require.Equal(t, 1.25, cmd.BalanceCost)
	batch, err := buildBatchImageHoldCommand(&BatchImageJob{UserID: 1, APIKeyID: &k.ID, Model: "image", SuccessCount: 3, BillingSnapshot: &BatchImageBillingSnapshot{Enterprise: true, GroupID: id}}, "capture", 2, "")
	require.NoError(t, err)
	require.Nil(t, batch.BillingSnapshot)
	require.Equal(t, 3, batch.EnterpriseUsage.ImageCount)
	require.Equal(t, id, *batch.EnterpriseUsage.GroupID)
}
