//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type activityRepo struct {
	UsageBillingRepository
	result UsageBillingApplyResult
	err    error
}

func (r activityRepo) Apply(context.Context, *UsageBillingCommand) (*UsageBillingApplyResult, error) {
	return &r.result, r.err
}

func (r activityRepo) CaptureBatchImageBalance(context.Context, *BatchImageBalanceHoldCommand) (*BatchImageBalanceHoldResult, error) {
	return &BatchImageBalanceHoldResult{Applied: r.result.Applied, NewBalance: r.result.NewBalance}, r.err
}

func TestWalletActivityCommittedSpendOnly(t *testing.T) {
	const uid = 709087
	updates, stop := SubscribeWalletActivity(uid)
	defer stop()
	other, closeOther := SubscribeWalletActivity(uid + 1)
	defer closeOther()
	balance := 20.0
	deps := &billingDeps{deferredService: &DeferredService{}, billingCacheService: &BillingCacheService{}}
	for _, name := range []string{"personal", "team", "subscription", "free", "duplicate", "failed", "no deduction"} {
		t.Run(name, func(t *testing.T) {
			repo := activityRepo{result: UsageBillingApplyResult{Applied: true, NewBalance: &balance}}
			p := &postUsageBillingParams{Cost: &CostBreakdown{ActualCost: 1, TotalCost: 1}, User: &User{ID: uid}, APIKey: &APIKey{ID: 1}, Account: &Account{ID: 42}}
			switch name {
			case "team":
				p.APIKey.BillingSource = APIKeyBillingTeam
			case "subscription":
				p.IsSubscriptionBill = true
				p.Subscription = &UserSubscription{ID: 5}
			case "free":
				p.Cost.ActualCost = 0
			case "duplicate":
				repo.result.Applied = false
			case "failed":
				repo.err = errors.New("rolled back")
			case "no deduction":
				repo.result.NewBalance = nil
			}
			_, err := applyUsageBilling(t.Context(), "test", nil, p, deps, repo)
			require.ErrorIs(t, err, repo.err)
			select {
			case <-updates:
				require.Equal(t, "personal", name)
			default:
				require.NotEqual(t, "personal", name)
			}
			require.Empty(t, other)
		})
	}
}

func TestWalletActivityBatchCapture(t *testing.T) {
	const uid = 709089
	ch, stop := SubscribeWalletActivity(uid)
	defer stop()
	id := int64(7)
	job := &BatchImageJob{BatchID: "test", UserID: uid, APIKeyID: &id, EstimatedCost: 4}
	after := 20.0
	repo := activityRepo{result: UsageBillingApplyResult{Applied: true, NewBalance: &after}}
	require.NoError(t, captureBatchImageBalanceHold(t.Context(), repo, job, 0, "test"))
	require.Empty(t, ch)
	require.NoError(t, captureBatchImageBalanceHold(t.Context(), repo, job, 2, "test"))
	require.Len(t, ch, 1)
	<-ch
	repo.result.Applied = false
	require.NoError(t, captureBatchImageBalanceHold(t.Context(), repo, job, 2, "test"))
	require.Empty(t, ch)
}

func TestWalletActivityBoundedAndNoReplay(t *testing.T) {
	const uid = 709090
	notifyWalletSpend(uid)
	for i := 0; i < 4; i++ {
		ch, stop := SubscribeWalletActivity(uid)
		require.NotNil(t, ch)
		defer stop()
		require.Empty(t, ch)
	}
	ch, stop := SubscribeWalletActivity(uid)
	require.Nil(t, ch)
	require.Nil(t, stop)
	for i := 0; i < 500; i++ {
		notifyWalletSpend(uid)
	}
}
