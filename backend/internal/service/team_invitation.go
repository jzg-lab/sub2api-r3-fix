package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

type TeamInvite struct {
	Role    string `json:"role"`
	Email   string `json:"email"`
	Type    string `json:"invite_type"`
	MaxUses int    `json:"max_uses"`
	Hours   int    `json:"expires_in_hours"`
}

func (s *TeamService) Invite(ctx context.Context, actor TeamActor, id int64, p TeamInvite) (string, error) {
	p.Email = strings.TrimSpace(p.Email)
	if p.Role != "member" && p.Role != "admin" || p.Hours < 1 || p.Hours > 24*90 || p.Type != "direct" && p.Type != "link" || p.MaxUses < 1 || p.MaxUses > 10000 {
		return "", ErrTeamInvalid
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	hash := sha256.Sum256([]byte(token))
	err := s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		if actor.Platform || !a.manages() || (p.Role == "admin" && !a.owns()) {
			return ErrTeamForbidden
		}
		var invitee *int64
		if p.Type == "direct" {
			token = ""
			p.MaxUses = 1
			err := tx.QueryRowContext(ctx, `SELECT id FROM users u WHERE lower(email)=lower($1) AND status='active' AND deleted_at IS NULL
    AND NOT EXISTS(SELECT 1 FROM team_members WHERE user_id=u.id AND team_id=$2 AND status<>'removed')`, p.Email, id).Scan(&invitee)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTeamInvitation
			}
			if err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, `UPDATE team_invitations SET status='revoked' WHERE team_id=$1 AND invitee_user_id=$2 AND status='pending' AND expires_at<=now()`, id, invitee); err != nil {
				return err
			}
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO team_invitations(team_id,inviter_id,invitee_user_id,token_hash,role,max_uses,expires_at)
   VALUES($1,$2,$3,$4,$5,$6,now()+$7*interval '1 hour') ON CONFLICT DO NOTHING`, id, a.member, invitee, hash[:], p.Role, p.MaxUses, p.Hours)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return ErrTeamInvitation
		}
		return nil
	})
	return token, err
}
func (s *TeamService) Revoke(ctx context.Context, actor TeamActor, id, invite int64) error {
	return s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		if !a.manages() {
			return ErrTeamForbidden
		}
		r, err := tx.ExecContext(ctx, `UPDATE team_invitations SET status='revoked' WHERE team_id=$1 AND id=$2 AND status='pending' AND (role='member' OR $3)`, id, invite, a.owns())
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return ErrTeamInvitation
		}
		return nil
	})
}

const pendingTeamInvite = ` FROM team_invitations i JOIN teams t ON t.id=i.team_id JOIN team_members m ON m.id=i.inviter_id
 WHERE i.status='pending' AND i.expires_at>now() AND i.used_count<i.max_uses AND t.deleted_at IS NULL AND t.status='active'
 AND m.status='active' AND (m.role='owner' OR (m.role='admin' AND i.role='member')) `

func (s *TeamService) Invitations(ctx context.Context, uid int64, token string) (json.RawMessage, error) {
	hash := sha256.Sum256([]byte(token))
	return teamJSON(ctx, s.db, `SELECT coalesce(jsonb_agg(jsonb_build_object('id',i.id,'team_id',t.id,'team_name',t.name,'role',i.role,'expires_at',i.expires_at) ORDER BY i.id DESC),'[]')`+
		pendingTeamInvite+` AND (($2 AND i.token_hash=$3 AND i.invitee_user_id IS NULL
 AND NOT EXISTS(SELECT 1 FROM team_members WHERE team_id=t.id AND user_id=$1)) OR (NOT $2 AND i.invitee_user_id=$1))`, uid, token != "", hash[:])
}

// Lock in team -> invitation order, then recheck validity, seats and duplicate
// membership in the same transaction that consumes the use.
func (s *TeamService) Respond(ctx context.Context, uid, invite int64, token string, accept bool) (int64, error) {
	hash := sha256.Sum256([]byte(token))
	if !accept && token != "" {
		return 0, ErrTeamInvitation
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT t.id FROM teams t JOIN team_invitations i ON t.id=i.team_id WHERE
 (($3 AND i.token_hash=$4 AND i.invitee_user_id IS NULL) OR (NOT $3 AND i.id=$1 AND i.invitee_user_id=$2)) FOR UPDATE OF t`, invite, uid, token != "", hash[:]).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrTeamInvitation
	}
	if err != nil {
		return 0, err
	}
	var role string
	var room bool
	err = tx.QueryRowContext(ctx, `SELECT i.id,i.role,t.max_members>(SELECT count(*) FROM team_members WHERE team_id=t.id AND status<>'removed')`+pendingTeamInvite+
		` AND t.id=$1 AND (($3 AND i.token_hash=$4) OR (NOT $3 AND i.id=$2)) FOR UPDATE OF i`, id, invite, token != "", hash[:]).Scan(&invite, &role, &room)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrTeamInvitation
	}
	if err != nil {
		return 0, err
	}
	if accept {
		if !room {
			return 0, ErrTeamCapacity
		}
		// A former member must be deliberately invited again. A shared link
		// cannot undo a removal or reset a member's spending limit.
		r, err := tx.ExecContext(ctx, `INSERT INTO team_members(team_id,user_id,role)
 SELECT $1,id,$3 FROM users WHERE id=$2 AND status='active' AND deleted_at IS NULL
 AND (NOT $4 OR NOT EXISTS(SELECT 1 FROM team_members WHERE team_id=$1 AND user_id=$2))
 ON CONFLICT DO NOTHING`, id, uid, role, token != "")
		if err != nil {
			return 0, err
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return 0, ErrTeamInvitation
		}
		if token != "" {
			if _, err = tx.ExecContext(ctx, `UPDATE team_invitations SET status='revoked' WHERE team_id=$1 AND invitee_user_id=$2 AND status='pending'`, id, uid); err != nil {
				return 0, err
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE team_invitations SET used_count=used_count+1,status=CASE WHEN used_count+1=max_uses THEN 'accepted' ELSE status END WHERE id=$1`, invite)
		if err != nil {
			return 0, err
		}
	} else {
		if _, err = tx.ExecContext(ctx, "UPDATE team_invitations SET status='declined' WHERE id=$1", invite); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}
