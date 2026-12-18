//go:build unit

package repository

import (
	"encoding/json"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestTokenRankingPostgres(t *testing.T) {
	db := scopedAdminKeyTestDB(t)
	_, err := db.Exec(`
		ALTER TABLE users ADD COLUMN username text DEFAULT '', ADD COLUMN email text DEFAULT 'secret@example.org', ADD COLUMN deleted_at timestamptz;
		INSERT INTO users(id) SELECT generate_series(10,62);
		UPDATE users SET deleted_at=now() WHERE id=9;
		UPDATE users SET username='Ada' WHERE id=10;
		UPDATE users SET username=email WHERE id=12;
		CREATE TABLE usage_logs(user_id bigint, created_at timestamptz, input_tokens int, output_tokens int, cache_creation_tokens int, cache_read_tokens int);
		INSERT INTO usage_logs SELECT id,now(),100-id,2,3,4 FROM users WHERE id<62;
		INSERT INTO usage_logs VALUES(10,now(),1,0,0,0),(11,now(),1,0,0,0),
		(12,now()+interval '1 day',500,0,0,0),(13,now()-interval '8 days',500,0,0,0);`)
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	s := service.NewUsageService(nil, nil, client, nil)
	board, err := s.TokenRanking(t.Context(), 61, false)
	require.NoError(t, err)
	require.Len(t, board.Top, 50)
	require.Equal(t, service.TokenRank{Rank: 1, Name: "Ada", Tokens: 100}, board.Top[0])
	require.Equal(t, service.TokenRank{Rank: 52, Name: "se***", Tokens: 48}, *board.Me)
	require.EqualValues(t, 1, board.Gap)
	body, err := json.Marshal(board)
	require.NoError(t, err)
	require.NotContains(t, string(body), "@")
	require.NotContains(t, string(body), "user_id")
	_, err = db.Exec("INSERT INTO usage_logs VALUES(61,now(),500,0,0,0)")
	require.NoError(t, err)
	other, err := s.TokenRanking(t.Context(), 10, false)
	require.NoError(t, err)
	require.Equal(t, board.Updated, other.Updated)
	require.Equal(t, 1, other.Me.Rank)
	require.Equal(t, 52, board.Me.Rank)
	empty, err := s.TokenRanking(t.Context(), 62, false)
	require.NoError(t, err)
	require.Nil(t, empty.Me)
	week, err := s.TokenRanking(t.Context(), 61, true)
	require.NoError(t, err)
	require.Equal(t, 1, week.Me.Rank)
	require.EqualValues(t, 548, week.Me.Tokens)
}
