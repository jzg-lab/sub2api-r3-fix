package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestNextAccountCacheFilterStreakRequiresConsecutiveOutlierMinutes(t *testing.T) {
	targetStart := time.Date(2026, 12, 19, 10, 9, 0, 0, time.UTC)
	now := targetStart.Add(time.Minute + time.Second)
	outlier := service.AccountCacheFilterAssessment{Outlier: true}
	consecutive := accountCacheFilterStateRow{
		lowStreak:  2,
		lastMinute: sql.NullTime{Time: targetStart.Add(-time.Minute), Valid: true},
	}
	gapped := consecutive
	gapped.lastMinute.Time = targetStart.Add(-2 * time.Minute)
	active := consecutive
	active.active = true
	manualUntil := consecutive
	manualUntil.manualUntil = sql.NullTime{Time: now.Add(time.Minute), Valid: true}
	exemptExpired := consecutive
	exemptExpired.manualUntil = sql.NullTime{Time: now, Valid: true}

	require.Equal(t, 3, nextAccountCacheFilterStreak(outlier, consecutive, targetStart, now))
	require.Equal(t, 1, nextAccountCacheFilterStreak(outlier, gapped, targetStart, now))
	require.Zero(t, nextAccountCacheFilterStreak(outlier, active, targetStart, now))
	require.Zero(t, nextAccountCacheFilterStreak(outlier, manualUntil, targetStart, now))
	require.Equal(t, 3, nextAccountCacheFilterStreak(outlier, exemptExpired, targetStart, now))
	require.Zero(t, nextAccountCacheFilterStreak(service.AccountCacheFilterAssessment{}, consecutive, targetStart, now))
}

func TestLoadAccountCacheFilterSamplesExcludesNonUsageRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	start := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	targetStart := start.Add(9 * time.Minute)
	end := targetStart.Add(time.Minute)
	mock.ExpectBegin()
	tx, err := db.Begin()
	require.NoError(t, err)

	query := `(?s)SELECT ul.account_id.*FROM usage_logs ul.*AND ul.actual_cost > 0.*COALESCE\(ul.request_type,0\) NOT IN \(4,6\).*AND NOT ul.force_cache_billing.*GROUP BY ul.account_id, model, ul.user_id`
	mock.ExpectQuery(query).
		WithArgs(int64(7), start, targetStart, end, service.ChannelIdleProbeAgent).
		WillReturnRows(sqlmock.NewRows([]string{
			"account_id", "model", "user_id", "requests", "input_tokens", "cache_read_tokens", "new_requests",
		}).AddRow(int64(42), "claude-sonnet-5-5", int64(19), int64(3), int64(120000), int64(18000), int64(1)))

	rows, err := loadAccountCacheFilterSamples(context.Background(), tx, 7, start, targetStart, end)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.EqualValues(t, 42, rows[0].accountID)
	require.Equal(t, "claude-sonnet-5-5", rows[0].model)
	require.Equal(t, service.AccountCacheFilterSample{
		UserID: 19, Requests: 3, NewRequests: 1, InputTokens: 120000, CacheRead: 18000,
	}, rows[0].sample)

	mock.ExpectRollback()
	require.NoError(t, tx.Rollback())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestLoadAccountCacheFilterAdjustmentsUsesGroupWindowsAndExcludesForcedCacheBilling(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	now := time.Date(2026, 12, 19, 10, 10, 0, 0, time.UTC)
	query := `(?s)WITH routing_windows AS .*JOIN routing_windows rw ON rw.group_id=p.group_id.*ul.user_id=p.user_id.*AND NOT ul.force_cache_billing.*GROUP BY p.group_id,p.account_id`
	mock.ExpectQuery(query).
		WithArgs(now, sqlmock.AnyArg(), service.ChannelIdleProbeAgent).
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
