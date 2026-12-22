//go:build unit

package handler

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/deployment"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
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
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/user/wallet-activity", nil)
	events := make(chan time.Time, 3)
	now := time.Now()
	events <- now.Add(-time.Minute)
	events <- now
	events <- now
	close(events)
	streamWalletActivity(c, time.Second, events, nil)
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
