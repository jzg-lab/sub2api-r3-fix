//go:build unit

package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTokenRankingBeijingReset(t *testing.T) {
	sunday := time.Date(2026, 12, 20, 15, 59, 59, 0, time.UTC)
	for _, tc := range []struct {
		when        time.Time
		week        bool
		from, until string
	}{
		{sunday, false, "2026-12-20", "2026-12-21"},
		{sunday, true, "2026-12-14", "2026-12-21"},
		{sunday.Add(time.Second), true, "2026-12-21", "2026-12-28"},
		{sunday.Add(time.Second), false, "2026-12-21", "2026-12-22"},
	} {
		start, end := tokenRankingRange(tc.when, tc.week)
		require.Equal(t, tc.from+"T00:00:00+08:00", start.Format(time.RFC3339))
		require.Equal(t, tc.until+"T00:00:00+08:00", end.Format(time.RFC3339))
	}
}
