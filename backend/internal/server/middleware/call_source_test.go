package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCallSourceUsesOnlyTrustedPublicAddresses(t *testing.T) {
	cfg := &config.Config{}
	cfg.JWT.Secret = "test-site"
	key := &service.APIKey{ID: 1}
	source := func(peer, forwarded string) []byte {
		c, r := gin.CreateTestContext(httptest.NewRecorder())
		require.NoError(t, r.SetTrustedProxies(cfg.Server.TrustedProxies))
		c.Request = httptest.NewRequest("GET", "/", nil)
		c.Request.RemoteAddr = peer
		c.Request.Header.Set("X-Forwarded-For", forwarded)
		c.Request.Header.Set("X-Real-IP", "1.1.1.1")
		ip.SetLegacyForwardedIPTrust(c, true)
		out := withCallSource(c, cfg, key)
		require.Empty(t, key.CallSource)
		return out.CallSource
	}
	for _, peer := range []string{"", "127.0.0.1:80", "[::1]:80", "10.1.1.2:80", "100.64.1.2:80", "[fd00::1]:80"} {
		require.Empty(t, source(peer, "9.9.9.9"))
	}
	tag := source("8.8.8.8:80", "9.9.9.9")
	require.Len(t, tag, 16)
	require.Equal(t, tag, source("[::ffff:8.8.8.8]:81", ""))
	require.NotEqual(t, tag, source("8.8.4.4:80", "8.8.8.8"))
	cfg.Server.TrustedProxies = []string{"10.0.0.0/8"}
	require.Equal(t, tag, source("10.0.0.1:80", "9.9.9.9, 8.8.8.8"))
	cfg.JWT.Secret = "another-site"
	require.NotEqual(t, tag, source("8.8.8.8:80", ""))
	cfg.Server.TrustedProxies = []string{"0.0.0.0/0"}
	require.Empty(t, source("8.8.8.8:80", "9.9.9.9"))
}
