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

type accountCacheFilterGroupRule struct {
	routingWindow int
	rule          service.AccountCacheFilterRule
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
		rules[id] = accountCacheFilterGroupRule{routingWindow: rule.WindowMinutes, rule: rule.CacheFilter}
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

	// Never extend a pre-upgrade exclusion into the future.
	if _, err = tx.ExecContext(ctx, `UPDATE account_cache_filter_periods SET excluded_until=GREATEST(excluded_from,$1) WHERE excluded_until>$1`, now); err != nil {
		return nil, err
	}
	// Readers see either the entire previous snapshot or the new one. Recovery,
	// insufficient samples and disabled groups all remove their own deductions.
	if _, err = tx.ExecContext(ctx, `DELETE FROM account_cache_filter_buckets`); err != nil {
		return nil, err
	}
	windows := make(map[int64]int)
	for groupID, config := range rules {
		if !config.rule.Enabled {
			continue
		}
		windows[groupID] = config.routingWindow
		buckets, err := loadAccountCacheFilterSamples(ctx, tx, groupID, config.rule, now)
		if err != nil {
			return nil, fmt.Errorf("read cache window for group %d: %w", groupID, err)
		}
		if err = saveCacheFilterBuckets(ctx, tx, groupID, buckets, now); err != nil {
			return nil, err
		}
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM account_cache_filter_states WHERE updated_at < $1`, now.Add(-24*time.Hour)); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM account_cache_filter_periods WHERE excluded_until < $1`, now.Add(-90*24*time.Hour)); err != nil {
		return nil, err
	}
	adjustments, err := loadAccountCacheFilterAdjustments(ctx, tx, now, windows)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	snapshots := make(map[int64]service.AccountCacheFilterSnapshot, len(rules))
	for id, config := range rules {
		snapshots[id] = service.AccountCacheFilterSnapshot{WindowMinutes: config.routingWindow, ByAccount: adjustments[id]}
	}
	return snapshots, nil
}

type cacheFilterLine struct {
	accountID int64
	model     string
}

type cacheFilterBucket struct {
	AccountID int64     `json:"account_id"`
	Model     string    `json:"model"`
	UserID    int64     `json:"user_id"`
	Start     time.Time `json:"bucket_start"`
	Requests  int64     `json:"requests"`
	Input     int64     `json:"input_tokens"`
	Read      int64     `json:"read_tokens"`
	PeerMean  float64   `json:"peer_mean"`
	PeerUsers int       `json:"peer_users"`
}

const cacheSampleEligible = `ul.group_id=$1 AND ul.account_id>0 AND ul.user_id>0 AND ul.actual_cost>0
 AND COALESCE(ul.request_type,0) NOT IN (4,6) AND NOT ul.force_cache_billing
 AND ul.user_agent IS DISTINCT FROM $3 AND ul.created_at < $2`

const cacheSampleColumns = `ul.account_id, ` + channelMonitorV2ModelSQL + ` AS request_model,ul.user_id,ul.created_at,
 GREATEST(ul.input_tokens,0)::BIGINT + GREATEST(ul.cache_creation_tokens,0)::BIGINT + GREATEST(ul.cache_read_tokens,0)::BIGINT AS total,
 GREATEST(ul.cache_read_tokens,0)::BIGINT AS hits`

const timedCacheSamples = `SELECT ` + cacheSampleColumns + ` FROM usage_logs ul WHERE ` + cacheSampleEligible + ` AND ul.created_at >= $4`

// Seek to the next distinct (account, requested model) using the line index.
// A busy line must never consume another line's N requests. Break timestamp
// ties by usage ID before aggregating, including at the boundary of a minute.
const countedCacheSamples = `WITH RECURSIVE lines(account_id,request_model) AS (
 (SELECT ul.account_id,` + channelMonitorV2ModelSQL + ` FROM usage_logs ul WHERE ` + cacheSampleEligible + `
  ORDER BY 1,2 LIMIT 1)
 UNION ALL
 SELECT n.* FROM lines l CROSS JOIN LATERAL (
  SELECT ul.account_id,` + channelMonitorV2ModelSQL + ` FROM usage_logs ul WHERE ` + cacheSampleEligible + `
   AND (ul.account_id,` + channelMonitorV2ModelSQL + `) > (l.account_id,l.request_model)
  ORDER BY 1,2 LIMIT 1
 ) n
)
SELECT s.* FROM lines l CROSS JOIN LATERAL (
 SELECT ` + cacheSampleColumns + ` FROM usage_logs ul WHERE ` + cacheSampleEligible + `
 AND ul.account_id=l.account_id AND ` + channelMonitorV2ModelSQL + `=l.request_model
 ORDER BY ul.created_at DESC,ul.id DESC LIMIT $4
) s`

func loadAccountCacheFilterSamples(ctx context.Context, tx *sql.Tx, groupID int64, rule service.AccountCacheFilterRule, now time.Time) ([]cacheFilterBucket, error) {
	query := timedCacheSamples
	var bound any = now.Add(-time.Duration(rule.WindowSize) * time.Minute)
	if rule.WindowMode == service.CacheFilterRequests {
		query = countedCacheSamples
		bound = rule.WindowSize
	}
	rows, err := tx.QueryContext(ctx, `SELECT account_id,request_model,user_id,date_trunc('minute',created_at),
 COUNT(*),SUM(total),SUM(hits) FROM (`+query+`) samples GROUP BY 1,2,3,4`, groupID, now, service.ChannelIdleProbeAgent, bound)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	lines := make(map[cacheFilterLine][]cacheFilterBucket)
	for rows.Next() {
		var b cacheFilterBucket
		if err := rows.Scan(&b.AccountID, &b.Model, &b.UserID, &b.Start, &b.Requests, &b.Input, &b.Read); err != nil {
			return nil, err
		}
		k := cacheFilterLine{b.AccountID, b.Model}
		lines[k] = append(lines[k], b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var filtered []cacheFilterBucket
	for _, buckets := range lines {
		samples := make([]service.AccountCacheFilterSample, 0, len(buckets))
		for _, b := range buckets {
			samples = append(samples, service.AccountCacheFilterSample{UserID: b.UserID, Requests: b.Requests, InputTokens: b.Input, CacheRead: b.Read})
		}
		results := service.AssessAccountCacheFilter(samples)
		for _, b := range buckets {
			a := results[b.UserID]
			if !a.Outlier {
				continue
			}
			b.PeerMean, b.PeerUsers = a.PeerMeanCachePct, a.PeerUsers
			filtered = append(filtered, b)
		}
	}
	return filtered, nil
}

func saveCacheFilterBuckets(ctx context.Context, tx *sql.Tx, groupID int64, buckets []cacheFilterBucket, now time.Time) error {
	if len(buckets) == 0 {
		return nil
	}
	raw, err := json.Marshal(buckets)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO account_cache_filter_buckets
 (group_id,account_id,model,user_id,bucket_start,platform,input_tokens,read_tokens,requests,peer_mean,peer_users,evaluated_at)
 SELECT $1,b.account_id,b.model,b.user_id,b.bucket_start,`+channelMonitorV2PlatformSQL+`,
 b.input_tokens,b.read_tokens,b.requests,b.peer_mean,b.peer_users,$3
 FROM jsonb_to_recordset($2::jsonb) AS b(account_id bigint,model text,user_id bigint,bucket_start timestamptz,
 input_tokens bigint,read_tokens bigint,requests bigint,peer_mean double precision,peer_users int)
 JOIN accounts a ON a.id=b.account_id JOIN groups g ON g.id=$1
 WHERE NOT EXISTS (SELECT 1 FROM account_cache_filter_states s WHERE s.group_id=$1 AND s.account_id=b.account_id
 AND s.model=b.model AND s.user_id=b.user_id AND s.manual_exempt_until>$3)`, groupID, string(raw), now)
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
SELECT p.group_id,p.account_id,p.read_tokens,p.input_tokens,p.user_id,p.model,p.bucket_start
FROM account_cache_filter_buckets p
JOIN routing_windows rw ON rw.group_id=p.group_id
WHERE p.evaluated_at > $1::timestamptz - $3 * INTERVAL '1 second'
 AND p.bucket_start > date_trunc('minute',$1::timestamptz)-rw.window_minutes*INTERVAL '1 minute'
 AND p.bucket_start <= date_trunc('minute',$1::timestamptz)`, now, string(rawWindows), service.AccountCacheFilterSnapshotTTL.Seconds())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var groupID, accountID, read, input, userID int64
		var model string
		var bucket time.Time
		if err := rows.Scan(&groupID, &accountID, &read, &input, &userID, &model, &bucket); err != nil {
			return nil, err
		}
		if result[groupID] == nil {
			result[groupID] = make(map[int64]service.AccountCacheFilterAdjustment)
		}
		adjustment := result[groupID][accountID]
		adjustment.CacheReadTokens += read
		adjustment.InputTokens += input
		adjustment.FollowupBuckets = append(adjustment.FollowupBuckets, followupBucketKey(groupID, accountID, userID, model, bucket))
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
       p.model,100.0*SUM(p.read_tokens)/NULLIF(SUM(p.input_tokens),0),MAX(p.peer_mean),MAX(p.peer_users),
       SUM(p.input_tokens),SUM(p.requests),MAX(p.evaluated_at)
FROM account_cache_filter_buckets p
JOIN accounts a ON a.id=p.account_id
JOIN users u ON u.id=p.user_id
WHERE p.evaluated_at > $1`
	args := []any{now.Add(-service.AccountCacheFilterSnapshotTTL)}
	if groupID > 0 {
		query += ` AND p.group_id=$2`
		args = append(args, groupID)
	}
	query += ` GROUP BY p.group_id,p.account_id,a.name,p.user_id,u.email,u.username,p.model
 ORDER BY p.group_id,p.account_id,p.model,p.user_id`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []service.AccountCacheFilterStatus
	for rows.Next() {
		var item service.AccountCacheFilterStatus
		if err := rows.Scan(&item.GroupID, &item.AccountID, &item.AccountName, &item.UserID, &item.UserEmail, &item.UserName,
			&item.Model, &item.UserCachePct, &item.PeerMeanCachePct, &item.PeerUsers,
			&item.InputTokens, &item.Requests, &item.DetectedAt); err != nil {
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
	result, err := tx.ExecContext(ctx, `DELETE FROM account_cache_filter_buckets
WHERE group_id=$1 AND account_id=$2 AND user_id=$3 AND model=$4 AND evaluated_at > $5`,
		groupID, accountID, userID, model, now.Add(-service.AccountCacheFilterSnapshotTTL))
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
