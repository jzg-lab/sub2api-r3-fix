package service

import (
	"context"
	"time"

	pluginv1 "github.com/Wei-Shaw/sub2api/pkg/pluginapi/v1"
)

func (m *PluginManager) probePolicyContext(ctx context.Context, r *pluginRuntime) context.Context {
	if r.installation == nil || r.installation.PluginKey != rescueCookiePinPluginID {
		return ctx
	}
	now := time.Now()
	// Keep sending a suspension lease to older plugins, including after reload.
	return pluginv1.WithProbePolicy(ctx, pluginv1.ProbePolicy{
		IssuedAt: now.UnixMilli(), ExpiresAt: now.Add(pluginv1.ProbePolicyTTL).UnixMilli(), Suspended: true,
	})
}
