//go:build unit

package handler

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestActivityDoesNotReserveWallet(t *testing.T) {
	k := &service.APIKey{BillingSource: service.APIKeyBillingActivity, Group: &service.Group{AllowLive: true, Platform: service.PlatformOpenAI}}
	require.False(t, liveEnabledForAPIKey(k))
	for _, kind := range []service.InflightEstimateKind{service.InflightEstimateToken, service.InflightEstimatePerRequest, service.InflightEstimateVideo, service.InflightEstimateAudio, service.InflightEstimateImage} {
		_, done, err := reserveInflightBalanceCtx(t.Context(), nil, nil, k, nil, service.InflightEstimateRequest{Kind: kind})
		done()
		if kind == service.InflightEstimateToken {
			require.NoError(t, err)
		} else {
			require.ErrorIs(t, err, service.ErrActivityTokenUsageRequired)
		}
	}
}
