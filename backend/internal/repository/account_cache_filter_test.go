package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestLoadAccountCacheFilterAdjustmentsUsesGroupWindowsAndFreshBuckets(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	now := time.Date(2026, 12, 19, 10, 10, 0, 0, time.UTC)
	query := `(?s)WITH routing_windows AS .*JOIN routing_windows rw ON rw.group_id=p.group_id.*p.evaluated_at.*p.bucket_start.*rw.window_minutes.*GROUP BY p.group_id,p.account_id`
	mock.ExpectQuery(query).
		WithArgs(now, sqlmock.AnyArg(), service.AccountCacheFilterSnapshotTTL.Seconds()).
		WillReturnRows(sqlmock.NewRows([]string{"group_id", "account_id", "cache_read_tokens", "input_tokens"}).
			AddRow(int64(7), int64(42), int64(9000), int64(50000)).
			AddRow(int64(8), int64(42), int64(3000), int64(20000)))

	adjustments, err := loadAccountCacheFilterAdjustments(context.Background(), db, now, map[int64]int{7: 10, 8: 5})
	require.NoError(t, err)
	require.Equal(t, map[int64]map[int64]service.AccountCacheFilterAdjustment{
		7: {42: {CacheReadTokens: 9000, InputTokens: 50000}},
		8: {42: {CacheReadTokens: 3000, InputTokens: 20000}},
	}, adjustments)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAccountCacheFilterAdjustmentCacheIsScopedAndExpires(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx := context.Background()

	initial := map[int64]service.AccountCacheFilterAdjustment{
		42: {InputTokens: 50000, CacheReadTokens: 9000},
		0:  {InputTokens: 1, CacheReadTokens: 1},
		43: {},
	}
	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, initial, time.Minute))

	got, err := cache.GetAccountCacheFilterAdjustments(ctx, 7, 10, []int64{42, 43})
	require.NoError(t, err)
	require.Equal(t, map[int64]service.AccountCacheFilterAdjustment{
		42: {InputTokens: 50000, CacheReadTokens: 9000},
	}, got)

	wrongWindow, err := cache.GetAccountCacheFilterAdjustments(ctx, 7, 5, []int64{42})
	require.NoError(t, err)
	require.Empty(t, wrongWindow)

	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, nil, time.Minute))
	cleared, err := cache.GetAccountCacheFilterAdjustments(ctx, 7, 10, []int64{42})
	require.NoError(t, err)
	require.Empty(t, cleared)

	require.NoError(t, cache.SetAccountCacheFilterAdjustments(ctx, 7, 10, initial, time.Minute))
	server.FastForward(61 * time.Second)
	expired, err := cache.GetAccountCacheFilterAdjustments(ctx, 7, 10, []int64{42})
	require.NoError(t, err)
	require.Empty(t, expired)
}
