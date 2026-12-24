//go:build unit

package handler

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/deployment"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestWalletActivityRequiresSignedInUser(t *testing.T) {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/user/wallet-activity?user_id=9", nil)
	h := &UsageHandler{}
	h.WalletActivity(c)
	c.Writer.WriteHeaderNow()
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestWalletActivityNoReplayOrSyncEvents(t *testing.T) {
	t.Setenv("DEPLOYMENT_SOCKET", "")
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	ctx, cancel := context.WithCancel(t.Context())
	c.Request = httptest.NewRequestWithContext(ctx, http.MethodGet, "/user/wallet-activity?user_id=9", nil)
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 709091})
	cancel()
	(&UsageHandler{}).WalletActivity(c)
	require.Equal(t, ": ready\n\n", rec.Body.String())
	require.Equal(t, "text/event-stream", rec.Header().Get("Content-Type"))
	require.Contains(t, rec.Header().Get("Cache-Control"), "no-store")
	require.Equal(t, "no", rec.Header().Get("X-Accel-Buffering"))
}

func TestWalletActivityStopsAtExpiryOrHandoff(t *testing.T) {
	for _, managed := range []string{"", "managed"} {
		t.Setenv("DEPLOYMENT_SOCKET", managed)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/user/wallet-activity", nil)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 709092})
		if managed == "" {
			c.Set(middleware.ContextKeyTokenExpiry, time.Now().Add(-time.Minute))
		}
		(&UsageHandler{}).WalletActivity(c)
		c.Writer.WriteHeaderNow()
		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Empty(t, rec.Body.String())
	}
}

func TestWalletActivitySendsOnlyRecentCoalescedCharges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/user/wallet-activity?balance=1", nil)
		events := make(chan service.WalletActivity, 1)
		paused := make(chan struct{})
		go streamWalletActivity(c, 5*time.Second, events, paused)
		defer close(paused)
		events <- service.WalletActivity{At: time.Now().Add(-time.Minute)}
		events <- service.WalletActivity{At: time.Now()}
		events <- service.WalletActivity{At: time.Now(), Wallet: &service.WalletSnapshot{Balance: -1.25, FrozenBalance: 3, UpdatedUS: 42}}
		time.Sleep(1999 * time.Millisecond)
		synctest.Wait()
		require.Equal(t, ": ready\n\ndata: spend\n\n", rec.Body.String())
		time.Sleep(2 * time.Millisecond)
		synctest.Wait()
		require.Equal(t, ": ready\n\ndata: spend\n\ndata: "+`{"balance":-1.25,"frozen_balance":3,"wallet_updated_us":42}`+"\n\n", rec.Body.String())
		close(events)
	})
}

func TestWalletActivityLegacyClientGetsNoAmounts(t *testing.T) {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/user/wallet-activity", nil)
	events := make(chan service.WalletActivity, 1)
	events <- service.WalletActivity{At: time.Now(), Wallet: &service.WalletSnapshot{Balance: 25, UpdatedUS: 12}}
	streamWalletActivity(c, 50*time.Millisecond, events, nil)
	require.Equal(t, ": ready\n\ndata: spend\n\n", rec.Body.String())
}

func TestWalletActivityRetiresOnHandoff(t *testing.T) {
	t.Setenv("DEPLOYMENT_SOCKET", "managed")
	deployment.Background.SetOpen(true)
	defer deployment.Background.SetOpen(false)
	router := gin.New()
	router.GET("/wallet-activity", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 709093})
		(&UsageHandler{}).WalletActivity(c)
	})
	srv := httptest.NewServer(router)
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 3 * time.Second
	for range 2 {
		deployment.Background.SetOpen(true)
		resp, err := client.Get(srv.URL + "/wallet-activity")
		require.NoError(t, err)
		reader := bufio.NewReader(resp.Body)
		line, err := reader.ReadString('\n')
		require.NoError(t, err)
		require.Equal(t, ": ready\n", line)
		deployment.Background.SetOpen(false)
		rest, err := io.ReadAll(reader)
		require.NoError(t, resp.Body.Close())
		require.NoError(t, err)
		require.Equal(t, "\n", string(rest))
	}
}
