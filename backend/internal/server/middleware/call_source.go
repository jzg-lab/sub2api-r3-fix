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
	if key == nil {
		return nil
	}
	source := TrustedSourceTag(cfg, ip.GetTrustedClientIP(c))
	if len(source) == 0 {
		return key
	}
	requestKey := *key
	requestKey.CallSource = source
	return &requestKey
}

func TrustedSourceTag(cfg *config.Config, address string) []byte {
	if cfg == nil || cfg.JWT.Secret == "" {
		return nil
	}
	for _, proxy := range cfg.Server.TrustedProxies {
		if proxy == "0.0.0.0/0" || proxy == "::/0" {
			return nil
		}
	}
	addr, err := netip.ParseAddr(address)
	addr = addr.Unmap()
	if err != nil || !addr.IsGlobalUnicast() || addr.IsPrivate() || sharedCarrierSpace.Contains(addr) {
		return nil
	}
	mac := hmac.New(sha256.New, []byte(cfg.JWT.Secret))
	_, _ = mac.Write([]byte("usage/call-source/v1/"))
	_, _ = mac.Write(addr.AsSlice())
	return mac.Sum(nil)[:16]
}
