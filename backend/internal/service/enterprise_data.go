package service

import (
	"context"
	"encoding/json"
	"time"
)

type EnterpriseFilter struct {
	After, KeyID, GroupID int64
	Limit                 int
	Model                 string
	EnterpriseRefs
	Start, End *time.Time
}

func (s *RedeemService) EnterpriseUsage(ctx context.Context, uid int64, f EnterpriseFilter, summary bool) (json.RawMessage, error) {
	args := []any{uid, f.Start, f.End, f.KeyID, f.GroupID, f.Model, f.User, f.Project, f.Order}
	const where = ` WHERE user_id=$1 AND ($2::timestamptz IS NULL OR created_at>=$2) AND ($3::timestamptz IS NULL OR created_at<$3)
 AND ($4::bigint=0 OR api_key_id=$4) AND ($5::bigint=0 OR group_id=$5) AND ($6::text='' OR model=$6)
 AND ($7::text='' OR detail->>'external_user_id'=$7) AND ($8::text='' OR detail->>'external_project_id'=$8)
 AND ($9::text='' OR detail->>'external_order_id'=$9)`
	if summary {
		return membershipJSON(ctx, s.entClient, `SELECT jsonb_build_object('requests',count(*),'actual_cost',coalesce(sum(cost),0)::text,
 'input_tokens',coalesce(sum((detail->>'input_tokens')::bigint),0),'output_tokens',coalesce(sum((detail->>'output_tokens')::bigint),0),
 'cache_creation_tokens',coalesce(sum((detail->>'cache_creation_tokens')::bigint),0),'cache_read_tokens',coalesce(sum((detail->>'cache_read_tokens')::bigint),0),
 'image_count',coalesce(sum((detail->>'image_count')::bigint),0),'video_count',coalesce(sum((detail->>'video_count')::bigint),0))
 FROM enterprise_usage`+where, args...)
	}
	return membershipJSON(ctx, s.entClient, `SELECT jsonb_build_object('items',coalesce(jsonb_agg(detail || jsonb_build_object(
 'id',id::text,'api_key_id',api_key_id,'group_id',group_id,'model',model,'actual_cost',cost::text,'settled_at',created_at) ORDER BY id),'[]'),
 'next_cursor',coalesce(max(id),$10)::text) FROM (SELECT * FROM enterprise_usage`+where+` AND id>$10 ORDER BY id LIMIT $11) page`, append(args, f.After, f.Limit)...)
}

func (s *RedeemService) EnterpriseCredits(ctx context.Context, uid int64, f EnterpriseFilter) (json.RawMessage, error) {
	return membershipJSON(ctx, s.entClient, `SELECT jsonb_build_object('items',coalesce(jsonb_agg(jsonb_build_object('id',id::text,'order_id',order_id::text,
 'kind',kind,'amount',amount::text,'bonus',bonus::text,'created_at',created_at) ORDER BY id),'[]'),
 'next_cursor',coalesce(max(id),$4)::text) FROM (SELECT * FROM enterprise_credits WHERE user_id=$1
 AND ($2::timestamptz IS NULL OR created_at>=$2) AND ($3::timestamptz IS NULL OR created_at<$3)
 AND id>$4 ORDER BY id LIMIT $5) page`, uid, f.Start, f.End, f.After, f.Limit)
}

func (s *RedeemService) EnterpriseKeys(ctx context.Context, uid int64, f EnterpriseFilter) (json.RawMessage, error) {
	return membershipJSON(ctx, s.entClient, `SELECT jsonb_build_object('items',coalesce(jsonb_agg(a ORDER BY id),'[]'),
 'next_cursor',coalesce(max(id),$2)::text) FROM (SELECT id,name,status,group_id,quota::text,quota_used::text,expires_at
 FROM api_keys WHERE user_id=$1 AND id>$2 AND deleted_at IS NULL AND team_member_id IS NULL ORDER BY id LIMIT $3) a`, uid, f.After, f.Limit)
}
