package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestActivityFirstPartyCookie(t *testing.T) {
	cfg := &config.Config{}
	cfg.JWT.Secret = "test-only-secret"
	var got service.ActivityClient
	r := gin.New()
	require.NoError(t, r.SetTrustedProxies(nil))
	r.GET("/", func(c *gin.Context) { got = activityClient(c, cfg, c.Query("issue") == "1") })
	check := func(path string, cookie *http.Cookie) *http.Response {
		t.Helper()
		req := httptest.NewRequest("GET", "https://example.test/"+path, nil)
		req.RemoteAddr = "192.0.2.10:9090"
		req.Header.Set("X-Forwarded-For", "198.51.100.10")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, "192.0.2.10", got.IP)
		return w.Result()
	}
	require.Empty(t, check("", nil).Cookies())
	require.Empty(t, got.Device)
	cookies := check("?issue=1", nil).Cookies()
	require.Len(t, cookies, 1)
	cookie := cookies[0]
	require.True(t, cookie.Secure && cookie.HttpOnly)
	require.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	require.Equal(t, "/api/v1", cookie.Path)
	original := got.Device
	require.Len(t, original, 32)
	require.Empty(t, check("", cookie).Cookies())
	require.Equal(t, original, got.Device)
	cookie.Value = "00000000000000000000000000000000" + cookie.Value[32:]
	require.Empty(t, check("", cookie).Cookies())
	require.Empty(t, got.Device)
}
