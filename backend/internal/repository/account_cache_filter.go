package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const accountRoutingRuleSettingPrefix = "account_routing_rule_"

const (
	cacheFilterWindow             = 10 * time.Minute
	cacheFilterConsecutiveMinutes = 3
	cacheFilterDuration           = 30 * time.Minute
)

type accountCacheFilterGroupRule struct {
	groupID       int64
	routingWindow int
	rule          service.AccountCacheFilterRule
}

type accountCacheFilterSampleRow struct {
	accountID int64
	model     string
	sample    service.AccountCacheFilterSample
}

type accountCacheFilterIdentity struct {
	accountID int64
	model     string
	userID    int64
}

type accountCacheFilterStateRow struct {
	identity    accountCacheFilterIdentity
	lowStreak   int
	lastMinute  sql.NullTime
	manualUntil sql.NullTime
	active      bool
}

func nextAccountCacheFilterStreak(assessment service.AccountCacheFilterAssessment, previous accountCacheFilterStateRow, targetStart, now time.Time) int {
	if !assessment.Outlier || previous.active || (previous.manualUntil.Valid && previous.manualUntil.Time.After(now)) {
		return 0
	}
	if previous.lastMinute.Valid && previous.lastMinute.Time.Equal(targetStart.Add(-time.Minute)) {
		return previous.lowStreak + 1
	}
	return 1
}

type accountCacheFilterStateUpsert struct {
	AccountID            int64      `json:"account_id"`
	Model                string     `json:"model"`
	UserID               int64      `json:"user_id"`
	LowStreak            int        `json:"low_streak"`
	LastMinute           time.Time  `json:"last_minute"`
	ManualExemptUntil    *time.Time `json:"manual_exempt_until"`
	UserCachePct         float64    `json:"user_cache_pct"`
	PeerMedianCachePct   float64    `json:"peer_median_cache_pct"`
	PeerLowerQuartilePct float64    `json:"peer_lower_quartile_cache_pct"`
	PeerUsers            int        `json:"peer_users"`
	Requests             int64      `json:"requests"`
	InputTokens          int64      `json:"input_tokens"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

func NewAccountCacheFilterRepository(db *sql.DB) service.AccountCacheFilterRepository {
	return &channelMonitorV2Repository{db: db}
}

func readAccountCacheFilterRules(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) (map[int64]accountCacheFilterGroupRule, error) {
	rows, err := db.QueryContext(ctx, `SELECT key,value FROM settings WHERE key LIKE $1`, accountRoutingRuleSettingPrefix+"%")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	rules := make(map[int64]accountCacheFilterGroupRule)
	for rows.Next() {
		var key, raw string
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		id, err := strconv.ParseInt(strings.TrimPrefix(key, accountRoutingRuleSettingPrefix), 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		rule := service.DefaultAccountRoutingRule()
		if err := json.Unmarshal([]byte(raw), &rule); err != nil || !rule.Valid() {
			continue
		}
		rules[id] = accountCacheFilterGroupRule{groupID: id, routingWindow: rule.WindowMinutes, rule: rule.CacheFilter}
	}
	return rules, rows.Err()
}

func (r *channelMonitorV2Repository) RecomputeAccountCacheFilters(ctx context.Context, now time.Time) (map[int64]service.AccountCacheFilterSnapshot, error) {
	now = now.UTC()
	rules, err := readAccountCacheFilterRules(ctx, r.db)
	if err != nil {
		return nil, fmt.Errorf("read account cache filter rules: %w", err)
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	activeGroups := make(map[int64]struct{})
	for id, config := range rules {
		if config.rule.Enabled {
			activeGroups[id] = struct{}{}
		}
	}
	activeRows, err := tx.QueryContext(ctx, `SELECT DISTINCT group_id FROM account_cache_filter_periods WHERE excluded_until > $1`, now)
	if err != nil {
		return nil, err
	}
	var groupsToClose []int64
	for activeRows.Next() {
		var groupID int64
		if err := activeRows.Scan(&groupID); err != nil {
			_ = activeRows.Close()
			return nil, err
		}
		if _, enabled := activeGroups[groupID]; !enabled {
			groupsToClose = append(groupsToClose, groupID)
		}
	}
	if err := activeRows.Err(); err != nil {
		_ = activeRows.Close()
		return nil, err
	}
	_ = activeRows.Close()
	for _, groupID := range groupsToClose {
		if _, err := tx.ExecContext(ctx, `UPDATE account_cache_filter_periods SET excluded_until=$2 WHERE group_id=$1 AND excluded_until>$2`, groupID, now); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE account_cache_filter_states SET low_streak=0,updated_at=$2 WHERE group_id=$1`, groupID, now); err != nil {
			return nil, err
		}
	}

	targetStart := now.Truncate(time.Minute).Add(-time.Minute)
	for groupID, config := range rules {
		if !config.rule.Enabled {
			continue
		}
		windowEnd := targetStart.Add(time.Minute)
		windowStart := windowEnd.Add(-cacheFilterWindow)
		samples, err := loadAccountCacheFilterSamples(ctx, tx, groupID, windowStart, targetStart, windowEnd)
		if err != nil {
			return nil, fmt.Errorf("load account cache filter samples for group %d: %w", groupID, err)
		}
		byCohort := make(map[accountCacheFilterCohort][]service.AccountCacheFilterSample)
		for _, row := range samples {
			key := accountCacheFilterCohort{accountID: row.accountID, model: row.model}
			byCohort[key] = append(byCohort[key], row.sample)
		}
		states, err := loadAccountCacheFilterStates(ctx, tx, groupID, now)
		if err != nil {
			return nil, fmt.Errorf("load account cache filter state for group %d: %w", groupID, err)
		}
		upserts := make([]accountCacheFilterStateUpsert, 0)
		periods := make([]accountCacheFilterPeriodInsert, 0)
		for cohort, cohortSamples := range byCohort {
			assessments := service.AssessAccountCacheFilter(cohortSamples)
			for _, assessment := range assessments {
				identity := accountCacheFilterIdentity{accountID: cohort.accountID, model: cohort.model, userID: assessment.UserID}
				previous := states[identity]
				if previous.lastMinute.Valid && !previous.lastMinute.Time.Before(targetStart) {
					continue // The same completed minute must never count twice.
				}
				streak := nextAccountCacheFilterStreak(assessment, previous, targetStart, now)
				manualUntil := (*time.Time)(nil)
				if previous.manualUntil.Valid {
					manualUntil = &previous.manualUntil.Time
				}
				upserts = append(upserts, accountCacheFilterStateUpsert{
					AccountID: cohort.accountID, Model: cohort.model, UserID: assessment.UserID,
					LowStreak: streak, LastMinute: targetStart, ManualExemptUntil: manualUntil,
					UserCachePct: assessment.UserCachePct, PeerMedianCachePct: assessment.PeerMedianCachePct,
					PeerLowerQuartilePct: assessment.PeerLowerQuartilePct, PeerUsers: assessment.PeerUsers,
					Requests: assessment.Requests, InputTokens: assessment.InputTokens, UpdatedAt: now,
				})
				if streak >= cacheFilterConsecutiveMinutes {
					periods = append(periods, accountCacheFilterPeriodInsert{
						GroupID: groupID, AccountID: cohort.accountID, Model: cohort.model, UserID: assessment.UserID,
						ExcludedFrom: now, ExcludedUntil: now.Add(cacheFilterDuration),
						DetectedAt: now, UserCachePct: assessment.UserCachePct,
						PeerMedianCachePct:   assessment.PeerMedianCachePct,
						PeerLowerQuartilePct: assessment.PeerLowerQuartilePct,
						PeerUsers:            assessment.PeerUsers, Requests: assessment.Requests, InputTokens: assessment.InputTokens,
					})
				}
			}
		}
		if err := upsertAccountCacheFilterStates(ctx, tx, groupID, upserts); err != nil {
			return nil, fmt.Errorf("update account cache filter state for group %d: %w", groupID, err)
		}
		if err := insertAccountCacheFilterPeriods(ctx, tx, periods); err != nil {
			return nil, fmt.Errorf("record account cache filter exclusions for group %d: %w", groupID, err)
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM account_cache_filter_states WHERE updated_at < $1`, now.Add(-24*time.Hour)); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM account_cache_filter_periods WHERE excluded_until < $1`, now.Add(-90*24*time.Hour)); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	windowByGroup := make(map[int64]int, len(rules))
	for groupID, config := range rules {
		if config.rule.Enabled {
			windowByGroup[groupID] = config.routingWindow
		}
	}
	adjustments, err := loadAccountCacheFilterAdjustments(ctx, r.db, now, windowByGroup)
	if err != nil {
		return nil, err
	}
	snapshots := make(map[int64]service.AccountCacheFilterSnapshot, len(rules))
	for groupID := range rules {
		if adjustments[groupID] == nil {
			adjustments[groupID] = make(map[int64]service.AccountCacheFilterAdjustment)
		}
		snapshots[groupID] = service.AccountCacheFilterSnapshot{
			WindowMinutes: rules[groupID].routingWindow,
			ByAccount:     adjustments[groupID],
		}
	}
	return snapshots, nil
}

type accountCacheFilterCohort struct {
	accountID int64
	model     string
}

func loadAccountCacheFilterSamples(ctx context.Context, tx *sql.Tx, groupID int64, start, targetStart, end time.Time) ([]accountCacheFilterSampleRow, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT ul.account_id,
       COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), ''), 'unknown') AS model,
       ul.user_id,
       COUNT(DISTINCT COALESCE(NULLIF(ul.request_id, ''), 'usage:' || ul.id::text)),
       COALESCE(SUM(GREATEST(ul.input_tokens,0)::BIGINT + GREATEST(ul.cache_creation_tokens,0)::BIGINT + GREATEST(ul.cache_read_tokens,0)::BIGINT),0),
       COALESCE(SUM(GREATEST(ul.cache_read_tokens,0)::BIGINT),0),
       COUNT(DISTINCT COALESCE(NULLIF(ul.request_id, ''), 'usage:' || ul.id::text)) FILTER (WHERE ul.created_at >= $3)
FROM usage_logs ul
WHERE ul.group_id=$1 AND ul.created_at >= $2 AND ul.created_at < $4
  AND ul.account_id > 0 AND ul.user_id > 0 AND ul.actual_cost > 0
  AND COALESCE(ul.request_type,0) NOT IN (4,6)
  AND NOT ul.force_cache_billing
  AND ul.user_agent IS DISTINCT FROM $5
GROUP BY ul.account_id, model, ul.user_id`, groupID, start, targetStart, end, service.ChannelIdleProbeAgent)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []accountCacheFilterSampleRow
	for rows.Next() {
		var row accountCacheFilterSampleRow
		if err := rows.Scan(&row.accountID, &row.model, &row.sample.UserID, &row.sample.Requests, &row.sample.InputTokens, &row.sample.CacheRead, &row.sample.NewRequests); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func loadAccountCacheFilterStates(ctx context.Context, tx *sql.Tx, groupID int64, now time.Time) (map[accountCacheFilterIdentity]accountCacheFilterStateRow, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT s.account_id,s.model,s.user_id,s.low_streak,s.last_evaluated_minute,s.manual_exempt_until,
       EXISTS (SELECT 1 FROM account_cache_filter_periods p
               WHERE p.group_id=s.group_id AND p.account_id=s.account_id AND p.model=s.model AND p.user_id=s.user_id
                 AND p.excluded_from <= $2 AND p.excluded_until > $2)
FROM account_cache_filter_states s WHERE s.group_id=$1`, groupID, now)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := make(map[accountCacheFilterIdentity]accountCacheFilterStateRow)
	for rows.Next() {
		var row accountCacheFilterStateRow
		if err := rows.Scan(&row.identity.accountID, &row.identity.model, &row.identity.userID, &row.lowStreak, &row.lastMinute, &row.manualUntil, &row.active); err != nil {
			return nil, err
		}
		result[row.identity] = row
	}
	return result, rows.Err()
}

type accountCacheFilterPeriodInsert struct {
	GroupID              int64     `json:"group_id"`
	AccountID            int64     `json:"account_id"`
	Model                string    `json:"model"`
	UserID               int64     `json:"user_id"`
	ExcludedFrom         time.Time `json:"excluded_from"`
	ExcludedUntil        time.Time `json:"excluded_until"`
	DetectedAt           time.Time `json:"detected_at"`
	UserCachePct         float64   `json:"user_cache_pct"`
	PeerMedianCachePct   float64   `json:"peer_median_cache_pct"`
	PeerLowerQuartilePct float64   `json:"peer_lower_quartile_cache_pct"`
	PeerUsers            int       `json:"peer_users"`
	Requests             int64     `json:"requests"`
	InputTokens          int64     `json:"input_tokens"`
}

func upsertAccountCacheFilterStates(ctx context.Context, tx *sql.Tx, groupID int64, values []accountCacheFilterStateUpsert) error {
	if len(values) == 0 {
		return nil
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO account_cache_filter_states (
  group_id,account_id,model,user_id,low_streak,last_evaluated_minute,manual_exempt_until,
  user_cache_pct,peer_median_cache_pct,peer_lower_quartile_cache_pct,peer_users,sample_requests,sample_input_tokens,updated_at
)
SELECT $1,x.account_id,x.model,x.user_id,x.low_streak,x.last_minute,x.manual_exempt_until,
       x.user_cache_pct,x.peer_median_cache_pct,x.peer_lower_quartile_cache_pct,x.peer_users,x.requests,x.input_tokens,x.updated_at
FROM jsonb_to_recordset($2::jsonb) AS x(
  account_id BIGINT, model TEXT, user_id BIGINT, low_streak INTEGER, last_minute TIMESTAMPTZ,
  manual_exempt_until TIMESTAMPTZ, user_cache_pct DOUBLE PRECISION, peer_median_cache_pct DOUBLE PRECISION,
  peer_lower_quartile_cache_pct DOUBLE PRECISION, peer_users INTEGER, requests BIGINT, input_tokens BIGINT, updated_at TIMESTAMPTZ
)
ON CONFLICT (group_id,account_id,model,user_id) DO UPDATE SET
  low_streak=EXCLUDED.low_streak,last_evaluated_minute=EXCLUDED.last_evaluated_minute,
  manual_exempt_until=EXCLUDED.manual_exempt_until,user_cache_pct=EXCLUDED.user_cache_pct,
  peer_median_cache_pct=EXCLUDED.peer_median_cache_pct,peer_lower_quartile_cache_pct=EXCLUDED.peer_lower_quartile_cache_pct,
  peer_users=EXCLUDED.peer_users,sample_requests=EXCLUDED.sample_requests,
	  sample_input_tokens=EXCLUDED.sample_input_tokens,updated_at=EXCLUDED.updated_at`, groupID, string(raw))
	return err
}

func insertAccountCacheFilterPeriods(ctx context.Context, tx *sql.Tx, values []accountCacheFilterPeriodInsert) error {
	if len(values) == 0 {
		return nil
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO account_cache_filter_periods (
  group_id,account_id,model,user_id,excluded_from,excluded_until,detected_at,user_cache_pct,
  peer_median_cache_pct,peer_lower_quartile_cache_pct,peer_users,sample_requests,sample_input_tokens
)
SELECT x.group_id,x.account_id,x.model,x.user_id,x.excluded_from,x.excluded_until,x.detected_at,x.user_cache_pct,
       x.peer_median_cache_pct,x.peer_lower_quartile_cache_pct,x.peer_users,x.requests,x.input_tokens
FROM jsonb_to_recordset($1::jsonb) AS x(
  group_id BIGINT,account_id BIGINT,model TEXT,user_id BIGINT,excluded_from TIMESTAMPTZ,excluded_until TIMESTAMPTZ,
  detected_at TIMESTAMPTZ,user_cache_pct DOUBLE PRECISION,peer_median_cache_pct DOUBLE PRECISION,
  peer_lower_quartile_cache_pct DOUBLE PRECISION,peer_users INTEGER,requests BIGINT,input_tokens BIGINT
)`, string(raw))
	return err
}

func loadAccountCacheFilterAdjustments(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, now time.Time, windowByGroup map[int64]int) (map[int64]map[int64]service.AccountCacheFilterAdjustment, error) {
	windows := make([]struct {
		GroupID      int64 `json:"group_id"`
		WindowMinute int   `json:"window_minutes"`
	}, 0, len(windowByGroup))
	for groupID, windowMinutes := range windowByGroup {
		if groupID > 0 && windowMinutes > 0 {
			windows = append(windows, struct {
				GroupID      int64 `json:"group_id"`
				WindowMinute int   `json:"window_minutes"`
			}{GroupID: groupID, WindowMinute: windowMinutes})
		}
	}
	result := make(map[int64]map[int64]service.AccountCacheFilterAdjustment, len(windows))
	if len(windows) == 0 {
		return result, nil
	}
	rawWindows, err := json.Marshal(windows)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `
WITH routing_windows AS (
  SELECT group_id,window_minutes
  FROM jsonb_to_recordset($2::jsonb) AS x(group_id BIGINT,window_minutes INTEGER)
)
SELECT p.group_id,p.account_id,
       COALESCE(SUM(GREATEST(ul.cache_read_tokens,0)::BIGINT),0),
       COALESCE(SUM(GREATEST(ul.input_tokens,0)::BIGINT + GREATEST(ul.cache_creation_tokens,0)::BIGINT + GREATEST(ul.cache_read_tokens,0)::BIGINT),0)
FROM account_cache_filter_periods p
JOIN routing_windows rw ON rw.group_id=p.group_id
JOIN usage_logs ul ON ul.group_id=p.group_id AND ul.account_id=p.account_id AND ul.user_id=p.user_id
  AND COALESCE(NULLIF(TRIM(ul.requested_model),''),NULLIF(TRIM(ul.model),''),'unknown')=p.model
  AND ul.created_at >= p.excluded_from AND ul.created_at < p.excluded_until
WHERE p.excluded_from <= $1 AND p.excluded_until > $1
  AND ul.created_at < $1
  AND date_trunc('minute',ul.created_at) > date_trunc('minute',$1) - rw.window_minutes * INTERVAL '1 minute'
  AND date_trunc('minute',ul.created_at) <= date_trunc('minute',$1)
  AND ul.actual_cost > 0 AND COALESCE(ul.request_type,0) NOT IN (4,6)
	  AND NOT ul.force_cache_billing AND ul.user_agent IS DISTINCT FROM $3

GROUP BY p.group_id,p.account_id`, now, string(rawWindows), service.ChannelIdleProbeAgent)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var groupID, accountID int64
		var adjustment service.AccountCacheFilterAdjustment
		if err := rows.Scan(&groupID, &accountID, &adjustment.CacheReadTokens, &adjustment.InputTokens); err != nil {
			return nil, err
		}
		if result[groupID] == nil {
			result[groupID] = make(map[int64]service.AccountCacheFilterAdjustment)
		}
		result[groupID][accountID] = adjustment
	}
	return result, rows.Err()
}

func (r *channelMonitorV2Repository) GetActiveAccountCacheFilterAdjustments(ctx context.Context, groupID int64, windowMinutes int, now time.Time) (map[int64]service.AccountCacheFilterAdjustment, error) {
	all, err := loadAccountCacheFilterAdjustments(ctx, r.db, now.UTC(), map[int64]int{groupID: windowMinutes})
	if err != nil {
		return nil, err
	}
	if adjustments := all[groupID]; adjustments != nil {
		return adjustments, nil
	}
	return map[int64]service.AccountCacheFilterAdjustment{}, nil
}

func (r *channelMonitorV2Repository) ListAccountCacheFilters(ctx context.Context, groupID int64, now time.Time) ([]service.AccountCacheFilterStatus, error) {
	query := `
SELECT p.group_id,p.account_id,COALESCE(a.name,''),p.user_id,COALESCE(u.email,''),COALESCE(u.username,''),
       p.model,p.user_cache_pct,p.peer_median_cache_pct,p.peer_lower_quartile_cache_pct,p.peer_users,
       p.sample_input_tokens,p.sample_requests,p.detected_at,p.excluded_until
FROM account_cache_filter_periods p
JOIN accounts a ON a.id=p.account_id
JOIN users u ON u.id=p.user_id
WHERE p.excluded_until > $1`
	args := []any{now}
	if groupID > 0 {
		query += ` AND p.group_id=$2`
		args = append(args, groupID)
	}
	query += ` ORDER BY p.excluded_until,p.group_id,p.account_id,p.model,p.user_id`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []service.AccountCacheFilterStatus
	for rows.Next() {
		var item service.AccountCacheFilterStatus
		if err := rows.Scan(&item.GroupID, &item.AccountID, &item.AccountName, &item.UserID, &item.UserEmail, &item.UserName,
			&item.Model, &item.UserCachePct, &item.PeerMedianCachePct, &item.PeerLowerQuartilePct, &item.PeerUsers,
			&item.InputTokens, &item.Requests, &item.DetectedAt, &item.ExcludedUntil); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *channelMonitorV2Repository) ReleaseAccountCacheFilter(ctx context.Context, groupID, accountID, userID int64, model string, now time.Time, cooldown time.Duration) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, `UPDATE account_cache_filter_periods SET excluded_until=$5
WHERE group_id=$1 AND account_id=$2 AND user_id=$3 AND model=$4 AND excluded_from <= $5 AND excluded_until > $5`,
		groupID, accountID, userID, model, now)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return sql.ErrNoRows
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO account_cache_filter_states
(group_id,account_id,model,user_id,low_streak,last_evaluated_minute,manual_exempt_until,updated_at)
VALUES ($1,$2,$3,$4,0,$5,$6,$5)
ON CONFLICT (group_id,account_id,model,user_id) DO UPDATE SET
  low_streak=0,manual_exempt_until=EXCLUDED.manual_exempt_until,updated_at=EXCLUDED.updated_at`,
		groupID, accountID, model, userID, now.UTC().Truncate(time.Minute).Add(-time.Minute), now.UTC().Add(cooldown))
	if err != nil {
		return err
	}
	return tx.Commit()
}
