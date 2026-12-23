package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"net/netip"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var sharedCarrierSpace = netip.MustParsePrefix("100.64.0.0/10")

// Keep the trusted network signal out of the auth cache and independent of
// the compatibility headers used by older usage logs.
func withCallSource(c *gin.Context, cfg *config.Config, key *service.APIKey) *service.APIKey {
	if key == nil || cfg == nil || cfg.JWT.Secret == "" {
		return key
	}
	for _, proxy := range cfg.Server.TrustedProxies {
		if proxy == "0.0.0.0/0" || proxy == "::/0" {
			return key
		}
	}
	addr, err := netip.ParseAddr(ip.GetTrustedClientIP(c))
	addr = addr.Unmap()
	if err != nil || !addr.IsGlobalUnicast() || addr.IsPrivate() || sharedCarrierSpace.Contains(addr) {
		return key
	}
	mac := hmac.New(sha256.New, []byte(cfg.JWT.Secret))
	_, _ = mac.Write([]byte("usage/call-source/v1/"))
	_, _ = mac.Write(addr.AsSlice())
	requestKey := *key
	requestKey.CallSource = mac.Sum(nil)[:16]
	return &requestKey
}
