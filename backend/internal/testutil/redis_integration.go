//go:build integration

package testutil

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

// NewIntegrationRedis shares the repository suite's opt-in disposable socket convention.
func NewIntegrationRedis(t *testing.T) *redis.Client {
	t.Helper()
	ctx := t.Context()
	var opts redis.Options
	if socket := os.Getenv("SUB2API_TEST_REDIS_SOCKET"); socket != "" {
		require.True(t, filepath.IsAbs(socket), "expected an absolute test Redis socket path")
		opts.Network, opts.Addr = "unix", socket
	} else {
		server, err := tcredis.Run(ctx, "redis:8.4-alpine", testcontainers.WithWaitStrategy(
			wait.ForLog("* Ready to accept connections"),
			wait.ForListeningPort("6379/tcp").WithStartupTimeout(10*time.Second).SkipExternalCheck(),
		))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, server.Terminate(context.Background())) })
		host, err := server.Host(ctx)
		require.NoError(t, err)
		port, err := server.MappedPort(ctx, "6379/tcp")
		require.NoError(t, err)
		opts.Addr = net.JoinHostPort(host, port.Port())
	}
	client := redis.NewClient(&opts)
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	require.NoError(t, client.Ping(ctx).Err())
	return client
}
