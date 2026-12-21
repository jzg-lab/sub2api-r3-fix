package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTeamBillingIsolatedFromPersonalFunding(t *testing.T) {
	p := &postUsageBillingParams{
		Cost: &CostBreakdown{TotalCost: 8, ActualCost: 1.005},
		User: &User{ID: 1}, Account: &Account{ID: 2},
		APIKey:       &APIKey{ID: 3, BillingSource: APIKeyBillingTeam},
		Subscription: &UserSubscription{ID: 4}, IsSubscriptionBill: true,
	}
	cmd := buildUsageBillingCommand("team", &UsageLog{SubscriptionID: &p.Subscription.ID}, p)
	require.NotNil(t, cmd)
	require.Nil(t, cmd.SubscriptionID)
	require.Zero(t, cmd.SubscriptionCost)
	require.Zero(t, cmd.BalanceCost)
	require.Equal(t, 1.005, cmd.TeamCost)
	require.Equal(t, cmd.TeamCost, cmd.APIKeyQuotaCost)
	_, err := applyUsageBilling(t.Context(), "team", nil, p, &billingDeps{}, nil)
	require.ErrorIs(t, err, ErrBillingServiceUnavailable)
	p.APIKey.BillingSource = APIKeyBillingSubscription
	personal := buildUsageBillingCommand("team", nil, p)
	require.Zero(t, personal.TeamCost)
	require.Equal(t, 1.005, personal.SubscriptionCost)
	p.Subscription = nil
	p.IsSubscriptionBill = false
	p.APIKey.BillingSource = APIKeyBillingBalance
	personal = buildUsageBillingCommand("team", nil, p)
	require.Zero(t, personal.TeamCost)
	require.Equal(t, 1.005, personal.BalanceCost)
	require.NotEqual(t, cmd.RequestFingerprint, personal.RequestFingerprint)
}

func TestTeamRoles(t *testing.T) {
	a := teamAccess{TeamActor: TeamActor{UserID: 1}, owner: 1, role: "owner"}
	require.True(t, a.owns())
	require.False(t, a.canManage("owner", 1))
	require.True(t, a.canManage("admin", 2))
	a = teamAccess{TeamActor: TeamActor{UserID: 2}, owner: 1, role: "admin"}
	require.True(t, a.canManage("member", 3))
	require.False(t, a.canManage("admin", 4))
	require.False(t, a.canManage("owner", 1))
	a.role = "member"
	require.False(t, a.canManage("member", 3))
	a.Platform = true
	require.True(t, a.canManage("admin", 2))
	require.False(t, a.owns())
	require.False(t, a.canManage("owner", 1))
}
