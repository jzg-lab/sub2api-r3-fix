package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/lib/pq"
)

const APIKeyBillingTeam = "team"

func (k *APIKey) IsTeam() bool { return k != nil && k.BillingSource == APIKeyBillingTeam }

type TeamKeyInput struct {
	Name        string     `json:"name"`
	Groups      []int64    `json:"group_ids"`
	Quota       float64    `json:"quota"`
	Concurrency int        `json:"concurrency"`
	Rate5h      float64    `json:"rate_limit_5h"`
	Rate1d      float64    `json:"rate_limit_1d"`
	Rate7d      float64    `json:"rate_limit_7d"`
	Whitelist   []string   `json:"ip_whitelist"`
	Expires     *time.Time `json:"expires_at"`
	Status      string     `json:"status"`
}

func (s *TeamService) validateTeamKey(ctx context.Context, tx *sql.Tx, uid int64, p TeamKeyInput) error {
	if utf8.RuneCountInString(p.Name) > 100 || p.Name == "" || len(p.Groups) == 0 || p.Concurrency < 0 || p.Concurrency > 10000 ||
		(p.Status != "active" && p.Status != "disabled") || len(p.Whitelist) > 100 || len(ip.ValidateIPPatterns(p.Whitelist)) > 0 {
		return ErrTeamInvalid
	}
	for _, v := range []float64{p.Quota, p.Rate5h, p.Rate1d, p.Rate7d} {
		if validateAPIKeyLimit(v) != nil || v >= 1e12 {
			return ErrTeamInvalid
		}
	}
	if _, _, err := normalizeAPIKeyGroupIDs(nil, p.Groups); err != nil {
		return err
	}
	// Read all groups on the transaction's connection. This also checks the
	// creator's permissions when a manager edits another member's key.
	var allowed int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM groups g JOIN users u ON u.id=$1
 WHERE g.id=ANY($2::bigint[]) AND g.status='active' AND g.deleted_at IS NULL AND u.status='active' AND u.deleted_at IS NULL
 AND g.subscription_type='standard' AND g.platform<>'subscription'
 AND ((NOT g.is_exclusive AND NOT u.restrict_public_groups) OR EXISTS (
   SELECT 1 FROM user_allowed_groups a WHERE a.user_id=u.id AND a.group_id=g.id))`, uid, pq.Array(p.Groups)).Scan(&allowed)
	if err != nil {
		return err
	}
	if allowed != len(p.Groups) {
		return ErrGroupNotAllowed
	}
	return nil
}

// Only a key's creator can obtain a new secret. Team managers may impose
// limits, disable or revoke subordinate keys without impersonating the creator.
func (s *TeamService) Key(ctx context.Context, actor TeamActor, id, kid int64, op string, p TeamKeyInput) (string, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Status == "" {
		p.Status = "active"
	}
	if actor.Platform || (op != "create" && kid <= 0) {
		return "", ErrTeamForbidden
	}
	if op == "create" {
		if err := s.keys.checkAPIKeyCreateLimits(ctx, actor.UserID); err != nil {
			return "", err
		}
	}
	var old, secret string
	err := s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		var uid int64
		if op == "create" {
			if !a.allowKeys && !a.manages() {
				return ErrTeamForbidden
			}
			var room bool
			if err := tx.QueryRowContext(ctx, `SELECT max_api_keys>(SELECT count(*) FROM api_keys k JOIN team_members m ON k.team_member_id=m.id
 WHERE m.team_id=$1 AND k.deleted_at IS NULL) FROM teams WHERE id=$1`, id).Scan(&room); err != nil {
				return err
			}
			if !room {
				return ErrTeamCapacity
			}
			uid = a.UserID
		} else {
			var role, status string
			err := tx.QueryRowContext(ctx, `SELECT k.key,m.user_id,m.role,m.status FROM api_keys k JOIN team_members m ON m.id=k.team_member_id
 WHERE k.id=$1 AND m.team_id=$2 AND k.deleted_at IS NULL FOR UPDATE OF k`, kid, id).Scan(&old, &uid, &role, &status)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTeamForbidden
			}
			if err != nil {
				return err
			}
			if uid != a.UserID && (!a.canManage(role, uid) || op == "rotate") || uid == a.UserID && !a.manages() && !a.allowKeys && op != "delete" || status != "active" && op != "delete" {
				return ErrTeamForbidden
			}
		}
		if op == "create" || op == "rotate" {
			k, err := s.keys.GenerateKey()
			if err != nil {
				return err
			}
			secret = k
		}
		if op == "create" || op == "update" {
			if err := s.validateTeamKey(ctx, tx, uid, p); err != nil {
				return err
			}
		}
		routes, _ := json.Marshal(p.Groups)
		if p.Whitelist == nil {
			p.Whitelist = []string{}
		}
		ips, _ := json.Marshal(p.Whitelist)
		var err error
		switch op {
		case "create":
			_, err = tx.ExecContext(ctx, `INSERT INTO api_keys(user_id,team_member_id,billing_source,key,name,group_id,route_group_ids,quota,
    rate_limit_5h,rate_limit_1d,rate_limit_7d,team_concurrency,expires_at,ip_whitelist,status)
    VALUES($1,$2,'team',$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'active')`, uid, a.member, secret, p.Name, p.Groups[0], string(routes), p.Quota, p.Rate5h, p.Rate1d, p.Rate7d, p.Concurrency, p.Expires, string(ips))
		case "update":
			_, err = tx.ExecContext(ctx, `UPDATE api_keys SET name=$2,group_id=$3,route_group_ids=$4,quota=$5,rate_limit_5h=$6,rate_limit_1d=$7,
   rate_limit_7d=$8,team_concurrency=$9,expires_at=$10,ip_whitelist=$11,status=$12,updated_at=now() WHERE id=$1`, kid, p.Name, p.Groups[0], string(routes), p.Quota, p.Rate5h, p.Rate1d, p.Rate7d, p.Concurrency, p.Expires, string(ips), p.Status)
		case "rotate":
			_, err = tx.ExecContext(ctx, `UPDATE api_keys SET key=$2,updated_at=now() WHERE id=$1`, kid, secret)
		case "delete":
			_, err = tx.ExecContext(ctx, `UPDATE api_keys SET deleted_at=now(),updated_at=now(),status='disabled' WHERE id=$1`, kid)
		default:
			return ErrTeamInvalid
		}
		return err
	})
	if err != nil {
		return "", err
	}
	if old != "" {
		s.keys.InvalidateAuthCacheByKey(ctx, old)
		if s.billing != nil {
			_ = s.billing.InvalidateAPIKeyRateLimit(ctx, kid)
		}
	}
	return secret, nil
}
