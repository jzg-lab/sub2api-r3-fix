//go:build unit

package service

import (
	"context"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGrokCredentialTimeExcludesModelLatency(t *testing.T) {
	for _, gap := range []time.Duration{time.Second, 16710 * time.Millisecond, 63429 * time.Millisecond} {
		t.Run(gap.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				first, second := expiredGrokOAuthAccountForCredentialTest(7101), expiredGrokOAuthAccountForCredentialTest(7102)
				repo := &tokenRefreshAccountRepo{}
				repo.accountsByID = map[int64]*Account{first.ID: first, second.ID: second}
				for _, a := range repo.accountsByID {
					a.Credentials["access_token"] = "synthetic-access"
					a.Credentials["expires_at"] = time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
				}
				provider := NewGrokTokenProvider(repo, &grokTokenCacheForProviderTest{token: "synthetic-access"})
				svc := &OpenAIGatewayService{accountRepo: repo, grokTokenProvider: provider}
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				_, _, err := svc.getRequestCredential(context.Background(), c, first)
				require.NoError(t, err)
				// The first model call fails before any output. No credential work during this gap.
				time.Sleep(gap)
				_, _, err = svc.getRequestCredential(context.Background(), c, second)
				require.NoError(t, err)
				require.Zero(t, repo.setErrorCalls)
				require.Zero(t, repo.setTempUnschedCalls)
			})
		})
	}
}

func TestGrokCredentialTimeStillBoundsCumulativeAcquisition(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx, done, expired := grokCredentialAcquisitionContext(context.Background(), c)
		require.False(t, expired)
		time.Sleep(9 * time.Second)
		require.NoError(t, ctx.Err())
		done()
		time.Sleep(time.Minute)
		done() // A second release must not charge model time.
		ctx, done, expired = grokCredentialAcquisitionContext(context.Background(), c)
		require.False(t, expired)
		defer done()
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		require.Equal(t, 6*time.Second, time.Until(deadline))
		time.Sleep(7 * time.Second)
		require.ErrorIs(t, ctx.Err(), context.DeadlineExceeded)
		done()
		_, _, expired = grokCredentialAcquisitionContext(context.Background(), c)
		require.True(t, expired)
	})
}

type grokLateTokenCache struct {
	grokTokenCacheForProviderTest
}

func (c *grokLateTokenCache) GetAccessToken(ctx context.Context, _ string) (string, error) {
	<-ctx.Done()
	return c.token, nil
}

func TestGrokCredentialLateTokenCannotBypassDeadline(t *testing.T) {
	for _, parentTimeout := range []time.Duration{time.Second, time.Minute} {
		t.Run(parentTimeout.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				account := expiredGrokOAuthAccountForCredentialTest(7103)
				account.Credentials["expires_at"] = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
				cache := &grokLateTokenCache{}
				cache.token = account.GetGrokAccessToken()
				svc := &OpenAIGatewayService{grokTokenProvider: NewGrokTokenProvider(nil, cache)}
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				ctx, cancel := context.WithTimeout(context.Background(), parentTimeout)
				defer cancel()
				token, kind, err := svc.getRequestCredential(ctx, c, account)
				require.Empty(t, token)
				require.Empty(t, kind)
				require.False(t, svc.isOpenAIAccountRuntimeBlocked(account))
				if parentTimeout < grokCredentialFailoverBudget {
					require.ErrorIs(t, err, context.DeadlineExceeded)
					_, recorded := c.Get(OpsUpstreamErrorsKey)
					require.False(t, recorded)
					return
				}
				var failover *UpstreamFailoverError
				require.ErrorAs(t, err, &failover)
				require.Equal(t, GrokCredentialReasonFailoverTimeout, failover.Reason)
				require.Equal(t, NextAccountStop, failover.NextAccountAction)
				require.Contains(t, failover.ClientMessage, "timed out")
			})
		})
	}
}
