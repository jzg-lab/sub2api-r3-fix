package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadCodexVideoReadBridge(t *testing.T) {
	t.Run("enabled by default", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		cfg, err := Load()
		require.NoError(t, err)
		require.True(t, cfg.Gateway.CodexVideoReadBridgeEnabled)
	})
	t.Run("explicit opt out", func(t *testing.T) {
		resetViperWithJWTSecret(t)
		t.Setenv("GATEWAY_CODEX_VIDEO_READ_BRIDGE_ENABLED", "false")
		cfg, err := Load()
		require.NoError(t, err)
		require.False(t, cfg.Gateway.CodexVideoReadBridgeEnabled)
	})
}
