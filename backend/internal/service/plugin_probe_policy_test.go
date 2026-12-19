package service

import (
	"testing"
	"time"

	pluginv1 "github.com/Wei-Shaw/sub2api/pkg/pluginapi/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"
)

func TestPluginProbePolicyIsAlwaysSuspended(t *testing.T) {
	m := &PluginManager{}
	r := &pluginRuntime{installation: &PluginInstallation{PluginKey: rescueCookiePinPluginID}}
	ctx := m.probePolicyContext(t.Context(), r)
	require.NoError(t, ctx.Err(), "liveness RPC must remain available")
	md, _ := metadata.FromOutgoingContext(ctx)
	policy, ok := pluginv1.ReadProbePolicy(metadata.NewIncomingContext(t.Context(), md), time.Now())
	require.True(t, ok)
	require.True(t, policy.Suspended)
	require.Empty(t, policy.Accounts)

	r.installation.PluginKey = "other"
	require.Same(t, t.Context(), m.probePolicyContext(t.Context(), r))
}
