package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

var (
	ErrTeamForbidden   = infraerrors.Forbidden("TEAM_FORBIDDEN", "无权执行这项团队操作")
	ErrTeamUnavailable = infraerrors.Forbidden("TEAM_UNAVAILABLE", "团队已停用或成员资格无效")
	ErrTeamInvalid     = infraerrors.BadRequest("TEAM_INVALID", "请检查团队资料、金额和限制")
	ErrTeamCapacity    = infraerrors.Conflict("TEAM_CAPACITY", "已达到人数或密钥上限，或新上限低于当前数量")
	ErrTeamInvitation  = infraerrors.Conflict("TEAM_INVITATION", "邀请无效、重复、已失效或不属于此账号")
	ErrTeamFunds       = infraerrors.Conflict("TEAM_FUNDS", "可用余额不足，或团队仍有余额、欠款或未结算的调用")
	ErrTeamBusy        = infraerrors.Conflict("TEAM_BUSY", "团队仍有请求或冻结金额，请在结算后重试")
)

type TeamService struct {
	db      *sql.DB
	keys    *APIKeyService
	billing *BillingCacheService
	cfg     *config.Config
}

func NewTeamService(db *sql.DB, keys *APIKeyService, billing *BillingCacheService, cfg *config.Config) *TeamService {
	return &TeamService{db: db, keys: keys, billing: billing, cfg: cfg}
}

type TeamActor struct {
	UserID int64
	// Platform is set exclusively by the admin route, never decoded from a request.
	Platform bool
}
type teamAccess struct {
	TeamActor
	id, owner, member int64
	role, status      string
	allowKeys         bool
	deleted           bool
}

func (a teamAccess) manages() bool { return a.role == "owner" || a.role == "admin" || a.Platform }
func (a teamAccess) owns() bool    { return a.role == "owner" && a.UserID == a.owner && !a.Platform }
func (a teamAccess) canManage(role string, uid int64) bool {
	return role != "owner" && (a.Platform || (a.UserID != uid && (a.owns() || (a.role == "admin" && role == "member"))))
}

func (s *TeamService) Enabled() bool {
	return s != nil && (s.cfg == nil || s.cfg.RunMode != config.RunModeSimple)
}

// All team mutations take the team lock first. Read the role after acquiring it
// so a waiting operation cannot use permissions from before a transfer/removal.
func (s *TeamService) access(ctx context.Context, actor TeamActor, id int64, write bool, run func(*sql.Tx, teamAccess) error) error {
	if !s.Enabled() || id <= 0 || actor.UserID <= 0 {
		return ErrTeamForbidden
	}
	var opts *sql.TxOptions
	if !write {
		opts = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
	}
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	a := teamAccess{TeamActor: actor, id: id}
	query := "SELECT owner_user_id,status,allow_member_key_creation,deleted_at IS NOT NULL FROM teams WHERE id=$1"
	if write {
		query += " FOR UPDATE"
	}
	err = tx.QueryRowContext(ctx, query, id).Scan(&a.owner, &a.status, &a.allowKeys, &a.deleted)
	if errors.Is(err, sql.ErrNoRows) || (a.deleted && (write || !actor.Platform)) {
		return ErrTeamUnavailable
	}
	if err != nil {
		return err
	}
	if actor.Platform {
		a.role = "platform"
	} else {
		err = tx.QueryRowContext(ctx, "SELECT id,role FROM team_members WHERE team_id=$1 AND user_id=$2 AND status='active'", id, actor.UserID).Scan(&a.member, &a.role)
		if errors.Is(err, sql.ErrNoRows) || (write && a.status != "active") {
			return ErrTeamUnavailable
		}
		if err != nil {
			return err
		}
	}
	if err = run(tx, a); err != nil {
		return err
	}
	return tx.Commit()
}

type TeamProfile struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	MaxMembers  int      `json:"max_members"`
	MaxKeys     int      `json:"max_api_keys"`
	AllowKeys   *bool    `json:"allow_member_key_creation"`
	Daily       *float64 `json:"daily_limit_usd"`
	Monthly     *float64 `json:"monthly_limit_usd"`
}

func (p *TeamProfile) valid() bool {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	return p.Name != "" && utf8.RuneCountInString(p.Name) <= 100 && utf8.RuneCountInString(p.Description) <= 1000 &&
		p.MaxMembers >= 1 && p.MaxMembers <= 10000 && p.MaxKeys >= 1 && p.MaxKeys <= 10000 &&
		(p.Daily == nil || *p.Daily > 0 && *p.Daily < 1e12) && (p.Monthly == nil || *p.Monthly > 0 && *p.Monthly < 1e12)
}
func (s *TeamService) Create(ctx context.Context, uid int64, p TeamProfile) (int64, error) {
	if !s.Enabled() || uid <= 0 {
		return 0, ErrTeamForbidden
	}
	if p.MaxMembers == 0 {
		p.MaxMembers = 20
	}
	if p.MaxKeys == 0 {
		p.MaxKeys = 50
	}
	if !p.valid() {
		return 0, ErrTeamInvalid
	}
	var id int64
	err := s.db.QueryRowContext(ctx, `WITH t AS (
 INSERT INTO teams(name,description,owner_user_id,max_members,max_api_keys,allow_member_key_creation,daily_limit_usd,monthly_limit_usd)
 SELECT $1,$2,id,$4,$5,coalesce($6,true),$7,$8 FROM users WHERE id=$3 AND status='active' AND deleted_at IS NULL RETURNING id)
 INSERT INTO team_members(team_id,user_id,role) SELECT id,$3,'owner' FROM t RETURNING team_id`, p.Name, p.Description, uid, p.MaxMembers, p.MaxKeys, p.AllowKeys, p.Daily, p.Monthly).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrTeamForbidden
	}
	return id, err
}

func (s *TeamService) Save(ctx context.Context, actor TeamActor, id int64, p TeamProfile) error {
	if !p.valid() {
		return ErrTeamInvalid
	}
	return s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		if !a.owns() && !a.Platform {
			return ErrTeamForbidden
		}
		res, err := tx.ExecContext(ctx, `UPDATE teams SET name=$2,description=$3,max_members=$4,max_api_keys=$5,
 allow_member_key_creation=coalesce($6,allow_member_key_creation),daily_limit_usd=$7,monthly_limit_usd=$8
 WHERE id=$1 AND $4>=(SELECT count(*) FROM team_members WHERE team_id=$1 AND status<>'removed')
 AND $5>=(SELECT count(*) FROM api_keys k JOIN team_members m ON m.id=k.team_member_id WHERE m.team_id=$1 AND k.deleted_at IS NULL)`, id, p.Name, p.Description, p.MaxMembers, p.MaxKeys, p.AllowKeys, p.Daily, p.Monthly)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrTeamCapacity
		}
		return nil
	})
}
func (s *TeamService) SetStatus(ctx context.Context, actor TeamActor, id int64, status string) error {
	if !actor.Platform || (status != "active" && status != "disabled") {
		return ErrTeamForbidden
	}
	return s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		_, err := tx.ExecContext(ctx, "UPDATE teams SET status=$2 WHERE id=$1", id, status)
		return err
	})
}

type TeamMemberChange struct {
	Role   string   `json:"role"`
	Status string   `json:"status"`
	Quota  *float64 `json:"quota_limit"`
	Reset  bool     `json:"reset_quota"`
}

func (s *TeamService) Member(ctx context.Context, actor TeamActor, id, uid int64, p TeamMemberChange) error {
	if (p.Role != "" && p.Role != "member" && p.Role != "admin") || (p.Status != "" && p.Status != "active" && p.Status != "suspended" && p.Status != "removed") ||
		(p.Quota != nil && (*p.Quota < 0 || *p.Quota >= 1e12)) {
		return ErrTeamInvalid
	}
	return s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		var mid int64
		var role string
		err := tx.QueryRowContext(ctx, `SELECT id,role FROM team_members WHERE team_id=$1 AND user_id=$2 AND status<>'removed'`, id, uid).Scan(&mid, &role)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTeamForbidden
		}
		if err != nil {
			return err
		}
		leaving := !actor.Platform && actor.UserID == uid && p.Status == "removed" && role != "owner" && p.Role == "" && p.Quota == nil && !p.Reset
		if !leaving && (!a.canManage(role, uid) || (p.Role == "admin" && !a.owns() && !a.Platform)) {
			return ErrTeamForbidden
		}
		if p.Status == "removed" {
			if _, err = tx.ExecContext(ctx, `UPDATE api_keys SET status='disabled',deleted_at=now(),updated_at=now() WHERE team_member_id=$1 AND deleted_at IS NULL`, mid); err != nil {
				return err
			}
		}
		if p.Status == "removed" || p.Status == "suspended" || p.Role == "member" && role == "admin" {
			if _, err = tx.ExecContext(ctx, "UPDATE team_invitations SET status='revoked' WHERE inviter_id=$1 AND status='pending'", mid); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE team_members SET role=coalesce(nullif($2,''),role),status=coalesce(nullif($3,''),status),
   quota_limit=coalesce($4,quota_limit),quota_used=CASE WHEN $5 THEN 0 ELSE quota_used END WHERE id=$1`, mid, p.Role, p.Status, p.Quota, p.Reset)
		return err
	})
}

type TeamTransfer struct {
	Amount decimal.Decimal `json:"amount"`
	Ref    string          `json:"ref_id"`
	Note   string          `json:"note"`
}

func teamIdle(ctx context.Context, tx *sql.Tx, id int64) error {
	var busy bool
	err := tx.QueryRowContext(ctx, `SELECT frozen_balance<>0 OR EXISTS(SELECT 1 FROM team_requests WHERE team_id=$1 AND expires_at>now()) FROM teams WHERE id=$1`, id).Scan(&busy)
	if err != nil {
		return err
	}
	if busy {
		return ErrTeamBusy
	}
	return nil
}
func (s *TeamService) refreshWallet(ctx context.Context, uid int64) {
	if s.billing != nil {
		_ = s.billing.InvalidateUserBalance(context.WithoutCancel(ctx), uid)
	}
	if s.keys != nil {
		s.keys.InvalidateAuthCacheByUserID(context.WithoutCancel(ctx), uid)
	}
}

func (s *TeamService) Wallet(ctx context.Context, actor TeamActor, id int64, action string, p TeamTransfer) error {
	if (actor.Platform && action != "admin_adjust") || (!actor.Platform && action != "deposit" && action != "withdraw") {
		return ErrTeamForbidden
	}
	if p.Amount.IsZero() || p.Amount.Exponent() < -8 || p.Amount.Exponent() > 12 || p.Amount.Abs().GreaterThanOrEqual(decimal.NewFromInt(1e12)) || (!actor.Platform && p.Amount.IsNegative()) ||
		len(p.Ref) < 8 || len(p.Ref) > 100 || utf8.RuneCountInString(p.Note) > 500 || (actor.Platform && strings.TrimSpace(p.Note) == "") {
		return ErrTeamInvalid
	}
	if action == "withdraw" {
		p.Amount = p.Amount.Neg()
	}
	err := s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		if !a.owns() && !actor.Platform {
			return ErrTeamForbidden
		}
		var same bool
		err := tx.QueryRowContext(ctx, `SELECT actor_user_id=$3 AND action=$4 AND amount=$5 AND note=$6 FROM team_wallet_ledger
 WHERE team_id=$1 AND ref_id=$2`, id, p.Ref, actor.UserID, action, p.Amount, p.Note).Scan(&same)
		if err == nil {
			if same {
				return nil
			}
			return ErrUsageBillingRequestConflict
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if p.Amount.IsNegative() {
			if err = teamIdle(ctx, tx, id); err != nil {
				return err
			}
		}
		return moveTeamFunds(ctx, tx, a, action, p)
	})
	if err == nil && !actor.Platform {
		s.refreshWallet(ctx, actor.UserID)
	}
	return err
}
func moveTeamFunds(ctx context.Context, tx *sql.Tx, a teamAccess, action string, p TeamTransfer) error {
	if action != "admin_adjust" {
		r, err := tx.ExecContext(ctx, `UPDATE users SET balance=balance-$1,updated_at=now() WHERE id=$2 AND deleted_at IS NULL AND ($1::numeric<0 OR balance>=$1)`, p.Amount, a.owner)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return ErrTeamFunds
		}
	}
	r, err := tx.ExecContext(ctx, `WITH changed AS (UPDATE teams SET balance=balance+$1 WHERE id=$2 AND ($1::numeric>0 OR balance>=-$1) RETURNING balance)
 INSERT INTO team_wallet_ledger(team_id,actor_user_id,action,amount,team_balance_after,ref_id,note)
 SELECT $2,$3,$4,$1,balance,$5,$6 FROM changed`, p.Amount, a.id, a.UserID, action, p.Ref, p.Note)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ErrTeamFunds
	}
	return nil
}

// A positive amount can only be returned to the current owner. Ownership
// cannot change until all calls settle and both balances are exactly zero.
func (s *TeamService) Lifecycle(ctx context.Context, actor TeamActor, id, target int64, dissolve bool) error {
	var owner int64
	err := s.access(ctx, actor, id, true, func(tx *sql.Tx, a teamAccess) error {
		canDissolve := a.Platform && dissolve
		if !a.owns() && !canDissolve {
			return ErrTeamForbidden
		}
		owner = a.owner
		if err := teamIdle(ctx, tx, id); err != nil {
			return err
		}
		var balance decimal.Decimal
		if err := tx.QueryRowContext(ctx, "SELECT balance FROM teams WHERE id=$1", id).Scan(&balance); err != nil {
			return err
		}
		if balance.IsNegative() || !dissolve && !balance.IsZero() {
			return ErrTeamFunds
		}
		if _, err := tx.ExecContext(ctx, "UPDATE team_invitations SET status='revoked' WHERE team_id=$1 AND status='pending'", id); err != nil {
			return err
		}
		if dissolve {
			if balance.IsPositive() {
				if err := moveTeamFunds(ctx, tx, a, "refund", TeamTransfer{Amount: balance.Neg(), Ref: "refund"}); err != nil {
					return err
				}
			}
			if _, err := tx.ExecContext(ctx, `UPDATE api_keys k SET status='disabled',deleted_at=now(),updated_at=now() FROM team_members m WHERE m.team_id=$1 AND m.id=k.team_member_id AND k.deleted_at IS NULL`, id); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, "UPDATE teams SET status='disabled',deleted_at=now() WHERE id=$1", id)
			return err
		}
		if target <= 0 || target == owner {
			return ErrTeamInvalid
		}
		if _, err := tx.ExecContext(ctx, "UPDATE team_members SET role='admin' WHERE id=$1", a.member); err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, `UPDATE team_members m SET role='owner' FROM users u WHERE m.team_id=$1 AND m.user_id=$2 AND m.status='active' AND u.id=$2 AND u.deleted_at IS NULL AND u.status='active'`, id, target)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return ErrTeamInvalid
		}
		_, err = tx.ExecContext(ctx, "UPDATE teams SET owner_user_id=$2 WHERE id=$1", id, target)
		return err
	})
	if err == nil && dissolve {
		s.refreshWallet(ctx, owner)
	}
	return err
}
