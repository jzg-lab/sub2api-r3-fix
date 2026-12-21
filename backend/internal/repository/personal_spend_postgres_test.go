//go:build unit

package repository

import (
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestTodayPersonalSpendPostgres(t *testing.T) {
	db := scopedAdminKeyTestDB(t)
	_, err := db.Exec(`
		CREATE TABLE api_keys(id bigint PRIMARY KEY, user_id bigint, team_member_id bigint, billing_source text, deleted_at timestamptz);
		CREATE TABLE usage_logs(user_id bigint, api_key_id bigint, created_at timestamptz, actual_cost numeric);
		INSERT INTO api_keys VALUES (1,9,NULL,'balance',NULL), (2,9,NULL,'subscription',now()),
		(3,9,42,'team',NULL), (4,10,NULL,'balance',NULL), (5,9,43,'team',now());`)
	require.NoError(t, err)
	start := timezone.Today()
	_, err = db.Exec(`INSERT INTO usage_logs VALUES
		(9,1,$1,1.23),(9,2,$1,2.34),(9,3,$1,101),(9,5,$1,102),(10,4,$1,5),
		(9,1,$1::timestamptz-interval '1 second',103),(9,1,$2,104),
		(9,4,$1,105),(10,1,$1,106)`, start, start.AddDate(0, 0, 1))
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	s := service.NewUsageService(nil, nil, client, nil)
	for uid, want := range map[int64]float64{9: 3.57, 10: 5, 11: 0} {
		got, err := s.TodayPersonalSpend(t.Context(), uid)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
}
