package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Snapshots reuse the existing audit of successful admin views. Use raw levels,
// so a personal review never alters the calibration data.
func (f CallRiskFilter) SampleKey() string {
	return fmt.Sprintf("%s/%d/%d", f.Scope, f.GroupID, f.CampaignID)
}

type CallRiskObservation struct {
	Date      string     `json:"date"`
	SampledAt *time.Time `json:"sampled_at"`
	High      int        `json:"high"`
	Medium    int        `json:"medium"`
	Low       int        `json:"low"`
	Coverage  int        `json:"coverage"`
}

func ReadCallRiskObservations(ctx context.Context, db *sql.DB, f CallRiskFilter) ([]CallRiskObservation, error) {
	if f.ReviewerID <= 0 || (f.Scope != "activity" && f.Scope != "daily") || f.CampaignID < 0 || f.GroupID < 0 || (f.Scope == "daily" && f.CampaignID != 0) || f.Queue != "" {
		return nil, ErrCallRiskFilter
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	// Take one real sample per Beijing day, with the largest combined high
	// and medium queue. Adding overlapping windows would count repeat views.
	rows, err := db.QueryContext(ctx, `WITH days AS (
   SELECT (now() AT TIME ZONE 'Asia/Shanghai')::date - n AS day FROM generate_series(0,6)n
 ), samples AS (
   SELECT (created_at AT TIME ZONE 'Asia/Shanghai')::date AS day,created_at,
    (extra->>'risk_high')::int AS high,(extra->>'risk_medium')::int AS medium,
    (extra->>'risk_low')::int AS low,(extra->>'risk_coverage')::int AS coverage
   FROM audit_logs
   WHERE action='admin.risk_control.calls.read' AND status_code=200 AND extra->>'risk_sample'=$1
     AND created_at>=((SELECT min(day) FROM days)::timestamp AT TIME ZONE 'Asia/Shanghai') AND created_at<=now()
 ), peaks AS (
   SELECT DISTINCT ON(day) * FROM samples ORDER BY day,(high+medium) DESC,high DESC,created_at DESC
 )
 SELECT to_char(day,'YYYY-MM-DD'),created_at,COALESCE(high,0),COALESCE(medium,0),COALESCE(low,0),COALESCE(coverage,0)
 FROM days LEFT JOIN peaks USING(day) ORDER BY day`, f.SampleKey())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	days := make([]CallRiskObservation, 0, 7)
	for rows.Next() {
		var d CallRiskObservation
		if err := rows.Scan(&d.Date, &d.SampledAt, &d.High, &d.Medium, &d.Low, &d.Coverage); err != nil {
			return nil, err
		}
		days = append(days, d)
	}
	return days, rows.Err()
}
