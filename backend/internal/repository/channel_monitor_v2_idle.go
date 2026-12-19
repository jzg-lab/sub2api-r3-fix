package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// Unchanged selections keep their observations and in-flight lease when an operator saves other settings.
func replaceIdleProbes(ctx context.Context, tx *sql.Tx, cfg service.ChannelMonitorV2Config) error {
	raw, err := json.Marshal(cfg.IdleProbes)
	if err != nil {
		return err
	}
	const requested = `jsonb_to_recordset($1::jsonb) AS q(group_id bigint, key_id bigint, model text, platform text)`
	_, err = tx.ExecContext(ctx, `DELETE FROM channel_monitor_v2_idle_probes p WHERE NOT EXISTS
    (SELECT 1 FROM `+requested+` WHERE (q.group_id,q.key_id,q.model,q.platform)=(p.group_id,p.key_id,p.model,p.platform))`, raw)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO channel_monitor_v2_idle_probes(group_id,key_id,model,platform)
    SELECT q.group_id,q.key_id,q.model,q.platform FROM `+requested+`
    JOIN groups g ON g.id=q.group_id JOIN api_keys k ON k.id=q.key_id AND k.group_id=g.id JOIN users u ON u.id=k.user_id
    WHERE `+eligibleIdleKey+` AND g.platform IN ('composite',q.platform) AND k.user_id=$2
    ON CONFLICT (group_id) DO NOTHING`, raw, cfg.UpdatedBy)
	if err != nil {
		return err
	}
	var n int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM channel_monitor_v2_idle_probes`).Scan(&n); err != nil {
		return err
	}
	if n != len(cfg.IdleProbes) {
		return fmt.Errorf("%w: idle probes require your own active, single-group key bound to the selected group and platform", service.ErrChannelMonitorV2InvalidConfig)
	}
	return nil
}

const eligibleIdleKey = `g.deleted_at IS NULL AND g.status='active'
          AND k.deleted_at IS NULL AND k.status='active' AND u.deleted_at IS NULL AND u.role='admin' AND u.status='active'
          AND (k.route_group_ids IS NULL OR k.route_group_ids IN ('[]'::jsonb, jsonb_build_array(g.id)))`

func (r *channelMonitorV2Repository) ListProbeKeys(ctx context.Context, userID int64) ([]service.ChannelProbeKey, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT k.id,k.group_id,k.name FROM api_keys k
        JOIN users u ON u.id=k.user_id JOIN groups g ON g.id=k.group_id
        WHERE k.user_id=$1 AND `+eligibleIdleKey+`
          AND (k.expires_at IS NULL OR k.expires_at>now()) AND (k.quota=0 OR k.quota_used<k.quota)
        ORDER BY k.group_id,k.name,k.id`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	keys := []service.ChannelProbeKey{}
	for rows.Next() {
		var k service.ChannelProbeKey
		if err := rows.Scan(&k.ID, &k.GroupID, &k.Name); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

// Reserve before dispatch so another replica or a restarted process cannot immediately spend again.
func (r *channelMonitorV2Repository) ClaimIdleProbe(ctx context.Context, lease string) (*service.ChannelIdleProbeJob, error) {
	var job service.ChannelIdleProbeJob
	err := r.db.QueryRowContext(ctx, `WITH due AS (
        SELECT p.group_id, p.platform, k.key
        FROM channel_monitor_v2_idle_probes p JOIN groups g ON g.id=p.group_id JOIN api_keys k ON k.id=p.key_id AND k.group_id=g.id
        JOIN users u ON u.id=k.user_id CROSS JOIN channel_monitor_v2_config cfg
        CROSS JOIN LATERAL (SELECT g.id AS gid,p.platform,cfg.ignored_error_categories AS ignored) card
        LEFT JOIN LATERAL (`+liveTrafficSuccess+`) success ON true
        WHERE cfg.enabled AND (p.lease IS NULL OR p.next_check_at<=now()) AND `+eligibleIdleKey+`
          AND g.platform IN ('composite',p.platform)
          AND (cardinality(cfg.group_ids)=0 OR g.id=ANY(cfg.group_ids))
          AND cfg.platforms @> jsonb_build_array(jsonb_build_object('platform',p.platform,'enabled',true))
          AND (
            (p.next_check_at<=now() AND success.created_at IS NULL)
            OR (p.next_check_at<=now() AND p.outcome='failure' AND p.checked_at>success.created_at AND p.last_attempt_at=p.checked_at)
            OR ((p.outcome IS DISTINCT FROM 'failure' OR success.created_at>p.checked_at OR p.checked_at<now()-interval '20 minutes')
                AND EXISTS (SELECT 1 FROM (`+liveTrafficFailures+`) failure
                WHERE failure.created_at>GREATEST(COALESCE(success.created_at,'-infinity'),COALESCE(p.last_attempt_at,'-infinity'))
                  AND failure.created_at<=now()-interval '1 minute'))
          )
        ORDER BY p.next_check_at, p.group_id LIMIT 1 FOR UPDATE OF p SKIP LOCKED
    ) UPDATE channel_monitor_v2_idle_probes p SET lease=$1, next_check_at=now()+interval '2 minutes'
      FROM due WHERE p.group_id=due.group_id RETURNING p.group_id,p.key_id,p.model,due.platform,due.key`, lease).
		Scan(&job.GroupID, &job.KeyID, &job.Model, &job.Platform, &job.Key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &job, err
}

func (r *channelMonitorV2Repository) FinishIdleProbe(ctx context.Context, groupID int64, lease, outcome string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE channel_monitor_v2_idle_probes SET
      previous_failure_at=CASE WHEN $3='unknown' THEN previous_failure_at WHEN outcome='failure' AND $3='failure' THEN checked_at END,
      outcome=CASE WHEN $3='unknown' THEN outcome ELSE $3 END,
      checked_at=CASE WHEN $3='unknown' THEN checked_at ELSE now() END,
      last_attempt_at=now(), lease=NULL,
      next_check_at=now()+CASE WHEN $3='failure' AND (outcome IS DISTINCT FROM 'failure' OR checked_at<now()-interval '15 minutes')
                                THEN interval '1 minute' ELSE interval '15 minutes' END
      WHERE group_id=$1 AND lease=$2`, groupID, lease, outcome)
	return err
}

// Failed usage placeholders have no output. Free successful calls are also evidence.
const liveUsageSuccess = `COALESCE(ul.request_type,0) NOT IN (4,6) AND (ul.output_tokens>0 OR ul.image_count>0 OR ` + usageLogSuccessFilterUL + `)`

const liveTrafficSuccess = `SELECT ul.created_at FROM usage_logs ul LEFT JOIN groups g ON g.id=ul.group_id LEFT JOIN accounts a ON a.id=ul.account_id
        WHERE ul.group_id=card.gid AND ` + channelMonitorV2PlatformSQL + `=card.platform AND ` + realMonitorUsage + ` AND ` + liveUsageSuccess + `
          AND ul.created_at>=now()-interval '15 minutes' ORDER BY ul.created_at DESC LIMIT 1`

const liveTrafficFailures = `SELECT d.created_at FROM (
          SELECT DISTINCT ON (COALESCE(NULLIF(current_error.request_id,''),'error:'||current_error.id::text))
            current_error.created_at,current_error.error_type,current_error.error_owner,
            current_error.status_code,current_error.upstream_status_code,current_error.is_business_limited,
            lower(concat_ws(' ',current_error.error_type,current_error.error_source,current_error.error_message,current_error.upstream_error_message,current_error.upstream_error_detail,current_error.error_body)) AS text
          FROM ops_error_logs current_error LEFT JOIN groups g ON g.id=current_error.group_id LEFT JOIN accounts a ON a.id=current_error.account_id
          WHERE current_error.group_id=card.gid AND current_error.created_at>=now()-interval '15 minutes'
            AND lower(CASE WHEN g.platform='composite' THEN COALESCE(a.platform,current_error.platform) ELSE COALESCE(NULLIF(current_error.platform,''),g.platform) END)=card.platform
            AND current_error.status_code>=400 AND NOT current_error.is_count_tokens AND ` + realMonitorError + `
          ORDER BY COALESCE(NULLIF(current_error.request_id,''),'error:'||current_error.id::text),current_error.created_at DESC,current_error.id DESC
        ) d CROSS JOIN LATERAL (SELECT ` + channelMonitorV2ErrorCategorySQL + ` AS category) classified
        WHERE NOT d.is_business_limited AND classified.category IN ('upstream_5xx','transport_or_stream','account_pool_unavailable','timeout') AND NOT(classified.category=ANY(COALESCE(card.ignored,'{}')))
        ORDER BY d.created_at DESC`

// The key picker needs only card identities. Composite groups can represent several
// platforms, discovered from configured probes or recent platform/group rollup keys.
func (r *channelMonitorV2Repository) GetLiveGroups(ctx context.Context, allowed []int64, cfg service.ChannelMonitorV2Config) ([]service.ChannelGroupState, error) {
	groups, empty := channelMonitorV2ScopedGroupIDs(service.ChannelMonitorV2Filter{RestrictGroups: true, AllowedGroupIDs: allowed}, cfg)
	result := []service.ChannelGroupState{}
	if empty {
		return result, nil
	}
	rows, err := r.db.QueryContext(ctx, `WITH visible AS (
        SELECT id,platform FROM groups WHERE id=ANY($1) AND deleted_at IS NULL AND status='active'
    ), cards AS (
        SELECT id,platform FROM visible
        UNION SELECT v.id,p.platform FROM visible v JOIN channel_monitor_v2_idle_probes p ON p.group_id=v.id WHERE v.platform='composite'
        UNION SELECT v.id,m.platform FROM visible v JOIN channel_monitor_v2_metrics_rollup m ON m.group_id=v.id
              WHERE v.platform='composite' AND m.bucket_seconds=300 AND m.bucket_start>=now()-interval '90 minutes'
    ) SELECT id,platform FROM cards WHERE platform=ANY($2) ORDER BY id,platform`, pq.Array(groups), pq.Array(channelMonitorV2EnabledPlatforms(cfg)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var cards []service.ChannelMonitorV2MatrixRow
	for rows.Next() {
		var card service.ChannelMonitorV2MatrixRow
		if err := rows.Scan(&card.GroupID, &card.Platform); err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(cards) == 0 {
		return result, nil
	}
	if err := r.attachLiveStatus(ctx, cards, cfg); err != nil {
		return nil, err
	}
	for _, card := range cards {
		state := service.ChannelGroupState{GroupID: *card.GroupID, Platform: card.Platform, State: "pending"}
		if card.Live != nil {
			state.State = card.Live.State
			state.ExpiresAt = &card.Live.ExpiresAt
		}
		result = append(result, state)
	}
	return result, nil
}

func (r *channelMonitorV2Repository) attachLiveStatus(ctx context.Context, items []service.ChannelMonitorV2MatrixRow, cfg service.ChannelMonitorV2Config) error {
	ids := make([]int64, 0, len(items))
	platforms := make([]string, 0, len(items))
	type groupPlatform struct {
		id       int64
		platform string
	}
	byGroup := make(map[groupPlatform]*service.ChannelMonitorV2MatrixRow, len(items))
	for i := range items {
		row := &items[i]
		if row.GroupID == nil {
			continue
		}
		ids = append(ids, *row.GroupID)
		platforms = append(platforms, row.Platform)
		byGroup[groupPlatform{*row.GroupID, row.Platform}] = row
	}
	// Scope every observation to an already-authorized card. History filters never extend the freshness window.
	queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	rows, err := r.db.QueryContext(queryCtx, `WITH cards AS (SELECT gid,platform,$3::text[] ignored FROM unnest($1::bigint[],$2::text[]) c(gid,platform)),
    evidence AS (
      SELECT card.gid,card.platform,u.created_at at,'traffic' src,'' model,'success' outcome FROM cards card
      CROSS JOIN LATERAL (`+liveTrafficSuccess+`) u
      UNION ALL SELECT card.gid,card.platform,e.created_at,'traffic','','failure' FROM cards card
      CROSS JOIN LATERAL (
        `+liveTrafficFailures+` LIMIT 2
      ) e
      UNION ALL SELECT c.gid,c.platform,v.at,'probe',p.model,v.outcome FROM cards c
        JOIN groups g ON g.id=c.gid AND g.platform IN ('composite',c.platform) JOIN channel_monitor_v2_idle_probes p ON p.group_id=c.gid AND p.platform=c.platform
        CROSS JOIN LATERAL (VALUES (p.checked_at,p.outcome),(p.previous_failure_at,'failure')) v(at,outcome)
        WHERE v.outcome IN ('success','failure') AND v.at>=now()-interval '20 minutes'
    ) SELECT gid,platform,at,src,model,outcome FROM evidence ORDER BY at,src,outcome`, pq.Array(ids), pq.Array(platforms), pq.Array(cfg.IgnoredErrorCategories))
	if err != nil {
		if queryCtx.Err() != nil && ctx.Err() == nil {
			return nil
		}
		return err
	}
	defer func() { _ = rows.Close() }()
	states := make(map[groupPlatform]*service.ChannelLiveStatus)
	for rows.Next() {
		var k groupPlatform
		var at time.Time
		var src, model, outcome string
		if err = rows.Scan(&k.id, &k.platform, &at, &src, &model, &outcome); err != nil {
			return err
		}
		states[k] = service.NextChannelLiveStatus(states[k], at, src, model, outcome)
	}
	if err = rows.Err(); err != nil {
		if queryCtx.Err() != nil && ctx.Err() == nil {
			return nil
		}
		return err
	}
	for k, state := range states {
		byGroup[k].Live = state
	}
	return nil
}
