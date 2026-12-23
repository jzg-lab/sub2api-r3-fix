package service

import (
	"context"
	"sort"
	"sync"
	"time"
)

type TokenRank struct {
	Rank   int    `json:"rank"`
	Name   string `json:"name"`
	Tokens int64  `json:"tokens"`
}

type TokenRanking struct {
	Start        time.Time   `json:"start"`
	End          time.Time   `json:"end"`
	Updated      time.Time   `json:"updated_at"`
	Top          []TokenRank `json:"top"`
	Me           *TokenRank  `json:"me"`
	Gap          int64       `json:"gap"`
	AheadPercent float64     `json:"ahead_percent"`
}

// Only the aggregate is shared. Never cache the caller-specific API response.
type tokenBoardCache struct {
	sync.Mutex
	start, updated time.Time
	ranks          []TokenRank
	positions      map[int64]int
}

func tokenRankingRange(now time.Time, weekly bool) (time.Time, time.Time) {
	local := now.In(checkinZone)
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, checkinZone)
	if weekly {
		start = start.AddDate(0, 0, -(int(start.Weekday())+6)%7)
		return start, start.AddDate(0, 0, 7)
	}
	return start, start.AddDate(0, 0, 1)
}

func (s *UsageService) TokenRanking(ctx context.Context, uid int64, weekly bool) (*TokenRanking, error) {
	cache := &s.dailyBoard
	if weekly {
		cache = &s.weeklyBoard
	}
	cache.Lock()
	defer cache.Unlock()
	now := time.Now()
	start, end := tokenRankingRange(now, weekly)
	if !cache.start.Equal(start) || now.Sub(cache.updated) >= 5*time.Minute {
		if err := s.refreshTokenBoard(ctx, cache, start, now); err != nil {
			return nil, err
		}
	}

	board := &TokenRanking{Start: start, End: end, Updated: cache.updated, Top: cache.ranks[:min(50, len(cache.ranks))]}
	if i, ok := cache.positions[uid]; ok {
		board.Me = &cache.ranks[i]
		// Count only strictly lower totals. Truncate to one decimal so the leader never rounds up to 100%.
		n := len(cache.ranks)
		lower := sort.Search(n, func(j int) bool { return cache.ranks[j].Tokens < board.Me.Tokens })
		board.AheadPercent = float64((n-lower)*1000/n) / 10
		if i > 0 {
			board.Gap = cache.ranks[i-1].Tokens - board.Me.Tokens
		}
	}
	return board, nil
}

func (s *UsageService) refreshTokenBoard(ctx context.Context, cache *tokenBoardCache, start, now time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	rows, err := s.entClient.QueryContext(ctx, `
SELECT u.id, CASE
    WHEN btrim(u.username) <> '' AND u.username NOT LIKE '%@%' THEN btrim(u.username)
    ELSE left(split_part(u.email,'@',1),2) || '***' END,
    t.tokens
FROM (
    SELECT user_id, SUM(input_tokens::bigint + output_tokens + cache_creation_tokens + cache_read_tokens) AS tokens
    FROM usage_logs WHERE created_at >= $1 AND created_at < $2 GROUP BY user_id
) t JOIN users u ON u.id=t.user_id
WHERE u.deleted_at IS NULL AND t.tokens > 0
ORDER BY t.tokens DESC, u.id`, start, now)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	ranks := make([]TokenRank, 0)
	positions := make(map[int64]int)
	for rows.Next() {
		var id int64
		row := TokenRank{Rank: len(ranks) + 1}
		if err := rows.Scan(&id, &row.Name, &row.Tokens); err != nil {
			return err
		}
		positions[id] = len(ranks)
		ranks = append(ranks, row)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	cache.start, cache.updated, cache.ranks, cache.positions = start, now, ranks, positions
	return nil
}
