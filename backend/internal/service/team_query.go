package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

type teamReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func teamJSON(ctx context.Context, q teamReader, query string, args ...any) (json.RawMessage, error) {
	var data json.RawMessage
	err := q.QueryRowContext(ctx, query, args...).Scan(&data)
	return data, err
}

// Keep wallet data off member responses, including the underlying owner's information.
const teamProjection = `jsonb_build_object('id',t.id,'name',t.name,'description',t.description,'status',t.status,'created_at',t.created_at,
 'deleted_at',t.deleted_at,'owner_user_id',t.owner_user_id,'owner',CASE WHEN $2 THEN u.email END,
 'max_members',t.max_members,'max_api_keys',t.max_api_keys,'allow_member_key_creation',t.allow_member_key_creation,
 'member_count',(SELECT count(*) FROM team_members WHERE team_id=t.id AND status<>'removed'),
 'api_key_count',(SELECT count(*) FROM api_keys k JOIN team_members x ON x.id=k.team_member_id WHERE x.team_id=t.id AND k.deleted_at IS NULL),
 'my_role',CASE WHEN $2 THEN 'platform' ELSE m.role END,'my_quota_used',m.quota_used,'my_quota_limit',m.quota_limit)
 || CASE WHEN $2 OR m.role IN ('owner','admin') THEN jsonb_build_object('balance',t.balance,'frozen_balance',t.frozen_balance,
 'daily_limit_usd',t.daily_limit_usd,'monthly_limit_usd',t.monthly_limit_usd,
 'daily_usage_usd',CASE WHEN t.usage_day=(now() AT TIME ZONE 'Asia/Shanghai')::date THEN t.daily_usage_usd ELSE 0 END,
 'monthly_usage_usd',CASE WHEN date_trunc('month',t.usage_day::timestamp)=date_trunc('month',now() AT TIME ZONE 'Asia/Shanghai') THEN t.monthly_usage_usd ELSE 0 END)
 ELSE '{}'::jsonb END`
const teamFrom = ` FROM teams t JOIN users u ON u.id=t.owner_user_id LEFT JOIN team_members m ON m.team_id=t.id AND m.user_id=$1 AND m.status='active'
 WHERE ($2 OR (m.id IS NOT NULL AND t.deleted_at IS NULL)) `

func (s *TeamService) List(ctx context.Context, actor TeamActor, search, status string, deleted bool, page int) (json.RawMessage, error) {
	return teamJSON(ctx, s.db, `WITH hits AS (SELECT t.id`+teamFrom+` AND ($3 OR t.deleted_at IS NULL) AND ($4='' OR t.status=$4)
 AND ($5='' OR t.name ILIKE '%'||$5||'%' OR t.id::text=$5 OR ($2 AND u.email ILIKE '%'||$5||'%')))
 SELECT jsonb_build_object('total',(SELECT count(*) FROM hits),'items',coalesce(jsonb_agg(`+teamProjection+` ORDER BY t.id DESC),'[]'))`+teamFrom+
		` AND t.id IN(SELECT id FROM hits ORDER BY id DESC LIMIT 30 OFFSET $6)`, actor.UserID, actor.Platform, actor.Platform && deleted, status, search, (page-1)*30)
}
func (s *TeamService) Detail(ctx context.Context, actor TeamActor, id int64) (out json.RawMessage, err error) {
	err = s.access(ctx, actor, id, false, func(tx *sql.Tx, a teamAccess) error {
		var e error
		out, e = teamJSON(ctx, tx, `SELECT (`+teamProjection+`) || jsonb_build_object(
 'members',(SELECT coalesce(jsonb_agg(jsonb_build_object('user_id',x.user_id,'role',x.role,'status',x.status,'joined_at',x.joined_at,
 'username',coalesce(nullif(v.username,''),'#'||x.user_id),'email',CASE WHEN $4 THEN v.email END,
 'quota_used',CASE WHEN $4 OR x.user_id=$1 THEN x.quota_used END,'quota_limit',CASE WHEN $4 OR x.user_id=$1 THEN x.quota_limit END) ORDER BY x.id),'[]')
 FROM team_members x JOIN users v ON v.id=x.user_id WHERE x.team_id=t.id AND x.status<>'removed'),
 'keys',(SELECT coalesce(jsonb_agg(jsonb_build_object('id',k.id,'name',k.name,'user_id',k.user_id,'suffix',right(k.key,4),
 'group_ids',coalesce(k.route_group_ids,CASE WHEN k.group_id IS NULL THEN '[]'::jsonb ELSE jsonb_build_array(k.group_id) END),'group_name',coalesce(g.name,'—'),'quota',k.quota,'quota_used',k.quota_used,
 'status',CASE WHEN k.status='active' AND k.expires_at<=now() THEN 'expired' WHEN k.status='active' AND k.quota>0 AND k.quota_used>=k.quota THEN 'quota_exhausted' ELSE k.status END,'expires_at',k.expires_at,'rate_limit_5h',k.rate_limit_5h,'rate_limit_1d',k.rate_limit_1d,'rate_limit_7d',k.rate_limit_7d,
 'ip_whitelist',coalesce(k.ip_whitelist,'[]'),'concurrency',k.team_concurrency) ORDER BY k.id DESC),'[]')
 FROM api_keys k JOIN team_members x ON x.id=k.team_member_id LEFT JOIN groups g ON g.id=k.group_id
 WHERE x.team_id=t.id AND k.deleted_at IS NULL AND ($4 OR k.user_id=$1)),
 'invitations',(SELECT coalesce(jsonb_agg(jsonb_build_object('id',i.id,'email',v.email,'role',i.role,'max_uses',i.max_uses,'used_count',i.used_count,
 'expires_at',i.expires_at) ORDER BY i.id DESC),'[]') FROM team_invitations i LEFT JOIN users v ON v.id=i.invitee_user_id
 WHERE $4 AND i.team_id=t.id AND i.status='pending' AND i.expires_at>now()))`+teamFrom+` AND t.id=$3`, actor.UserID, actor.Platform, id, a.manages())
		return e
	})
	return
}

func (s *TeamService) Ledger(ctx context.Context, actor TeamActor, id int64, page int) (out json.RawMessage, err error) {
	err = s.access(ctx, actor, id, false, func(tx *sql.Tx, a teamAccess) error {
		if !a.manages() {
			return ErrTeamForbidden
		}
		var e error
		out, e = teamJSON(ctx, tx, `SELECT jsonb_build_object('total',(SELECT count(*) FROM team_wallet_ledger WHERE team_id=$1),'items',coalesce(jsonb_agg(l ORDER BY l.id DESC),'[]'))
 FROM (SELECT id,created_at,actor_user_id,action,amount,team_balance_after,note FROM team_wallet_ledger WHERE team_id=$1 ORDER BY id DESC LIMIT 30 OFFSET $2) l`, id, (page-1)*30)
		return e
	})
	return
}
func (s *TeamService) Usage(ctx context.Context, actor TeamActor, id, uid int64, model, start, end string, page int) (out json.RawMessage, err error) {
	now := time.Now().In(checkinZone)
	if start == "" {
		start = now.AddDate(0, 0, -29).Format(time.DateOnly)
	}
	if end == "" {
		end = now.Format(time.DateOnly)
	}
	from, e1 := time.ParseInLocation(time.DateOnly, start, checkinZone)
	through, e2 := time.ParseInLocation(time.DateOnly, end, checkinZone)
	if e1 != nil || e2 != nil || from.After(through) || through.Sub(from) > 365*24*time.Hour {
		return nil, ErrTeamInvalid
	}
	err = s.access(ctx, actor, id, false, func(tx *sql.Tx, a teamAccess) error {
		if !a.manages() {
			uid = actor.UserID
		}
		var e error
		out, e = teamJSON(ctx, tx, `WITH activity AS (
 SELECT l.id,l.created_at,l.model,l.user_id,k.name AS key_name,
 l.input_tokens::bigint+l.output_tokens+l.cache_creation_tokens+l.cache_read_tokens AS tokens,l.total_cost,l.actual_cost
 FROM team_members m JOIN api_keys k ON k.team_member_id=m.id JOIN usage_logs l ON l.api_key_id=k.id
 WHERE m.team_id=$1 AND ($2::bigint=0 OR l.user_id=$2) AND l.created_at>=$3 AND l.created_at<$4 AND ($5='' OR l.model ILIKE '%'||$5||'%')
 ), members AS (SELECT user_id,count(*) AS requests,sum(tokens) AS tokens,sum(actual_cost) AS actual_cost FROM activity GROUP BY user_id)
 SELECT jsonb_build_object('total',count(*),'tokens',coalesce(sum(tokens),0),'total_cost',coalesce(sum(total_cost),0),'actual_cost',coalesce(sum(actual_cost),0),
 'members',(SELECT coalesce(jsonb_agg(m ORDER BY m.actual_cost DESC,m.user_id),'[]') FROM members m),
 'items',(SELECT coalesce(jsonb_agg(l ORDER BY l.created_at DESC,l.id DESC),'[]') FROM (SELECT * FROM activity ORDER BY created_at DESC,id DESC LIMIT 30 OFFSET $6) l))
 FROM activity`, id, uid, from, through.AddDate(0, 0, 1), model, (page-1)*30)
		return e
	})
	return
}

// Shortcuts are read on personal pages. Only return metadata needed to link
// to the workspace, without loading members, billing totals or API keys.
func (s *TeamService) Shortcuts(ctx context.Context, actor TeamActor, uid int64) (json.RawMessage, error) {
	if !actor.Platform {
		uid = actor.UserID
	}
	if uid <= 0 {
		return nil, ErrTeamInvalid
	}
	return teamJSON(ctx, s.db, `SELECT jsonb_build_object(
 'pending',(SELECT count(*)`+pendingTeamInvite+` AND i.invitee_user_id=$1 AND NOT $2),
 'items',coalesce(jsonb_agg(jsonb_build_object('id',t.id,'name',t.name,'role',m.role,'status',m.status,
 'quota_limit',m.quota_limit,'quota_used',m.quota_used) ORDER BY t.id DESC),'[]'))
 FROM team_members m JOIN teams t ON t.id=m.team_id WHERE m.user_id=$1 AND t.deleted_at IS NULL
 AND (m.status='active' OR ($2 AND m.status='suspended'))`, uid, actor.Platform)
}
