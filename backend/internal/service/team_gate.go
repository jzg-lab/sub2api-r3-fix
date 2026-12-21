package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

// Team access is checked even for cached keys and management/read endpoints.
// No team balance is ever placed in a user's balance cache.
type TeamGate struct{ db *sql.DB }

func NewTeamGate(db *sql.DB) *TeamGate { return &TeamGate{db: db} }

type teamBudget struct {
	concurrency int
	team        float64
	member, key sql.NullFloat64
}

const teamAdmission = `SELECT k.team_concurrency,least(t.balance,
 t.daily_limit_usd-t.frozen_balance-CASE WHEN t.usage_day=(now() AT TIME ZONE 'Asia/Shanghai')::date THEN t.daily_usage_usd ELSE 0 END,
 t.monthly_limit_usd-t.frozen_balance-CASE WHEN date_trunc('month',t.usage_day::timestamp)=date_trunc('month',now() AT TIME ZONE 'Asia/Shanghai') THEN t.monthly_usage_usd ELSE 0 END),
 CASE WHEN m.quota_limit>0 THEN m.quota_limit-m.quota_used-m.frozen_usd END,
 CASE WHEN k.quota>0 THEN k.quota-k.quota_used-CASE WHEN m.frozen_usd>0 THEN
   (SELECT coalesce(sum(coalesce(hold_amount,estimated_cost)),0) FROM batch_image_jobs
    WHERE user_id=m.user_id AND api_key_id=k.id AND billing_hold_state='held') ELSE 0 END END
 FROM api_keys k JOIN team_members m ON m.id=k.team_member_id JOIN teams t ON t.id=m.team_id
 WHERE k.id=$1 AND k.key=$2 AND k.user_id=$3 AND m.user_id=k.user_id AND k.deleted_at IS NULL AND k.billing_source='team'
 AND m.status='active' AND t.status='active' AND t.deleted_at IS NULL AND
 (k.status='active' OR ($4 AND k.status IN ('expired','quota_exhausted'))) AND
 ($4 OR ((k.expires_at IS NULL OR k.expires_at>now()) AND (k.quota=0 OR k.quota_used<k.quota)))`

func teamAvailable(ctx context.Context, q teamReader, key *APIKey, read bool) (teamBudget, error) {
	var b teamBudget
	err := q.QueryRowContext(ctx, teamAdmission, key.ID, key.Key, key.UserID, read).Scan(&b.concurrency, &b.team, &b.member, &b.key)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrTeamUnavailable
	}
	if err != nil {
		return b, ErrBillingServiceUnavailable.WithCause(err)
	}
	if !read && (b.team <= 0 || b.member.Valid && b.member.Float64 <= 0 || b.key.Valid && b.key.Float64 <= 0) {
		return b, ErrInsufficientBalance
	}
	return b, nil
}

func (s *APIKeyService) BeginTeamRequest(ctx context.Context, key *APIKey, read bool) (*InflightReservation, error) {
	if !key.IsTeam() {
		return nil, nil
	}
	if s.teamGate == nil || s.cfg != nil && s.cfg.RunMode == config.RunModeSimple {
		return nil, ErrTeamUnavailable
	}
	db := s.teamGate.db
	if read {
		_, err := teamAvailable(ctx, db, key, true)
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT t.id FROM teams t JOIN team_members m ON m.team_id=t.id JOIN api_keys k ON k.team_member_id=m.id WHERE k.id=$1 FOR UPDATE OF t`, key.ID).Scan(&id)
	if err != nil {
		return nil, ErrTeamUnavailable
	}
	budget, err := teamAvailable(ctx, tx, key, false)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM team_requests WHERE team_id=$1 AND expires_at<=now()", id); err != nil {
		return nil, err
	}
	var requestID int64
	err = tx.QueryRowContext(ctx, `INSERT INTO team_requests(team_id,api_key_id,expires_at) SELECT $1,$2,now()+interval '30 minutes'
 WHERE $3::int=0 OR $3>(SELECT count(*) FROM team_requests WHERE team_id=$1 AND api_key_id=$2) RETURNING id`, id, key.ID, budget.concurrency).Scan(&requestID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTeamBusy
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	res := &InflightReservation{teamRequest: requestID, ttl: 30 * time.Minute, userID: requestID, teamGate: s.teamGate}
	res.refs.Store(1)
	res.startRenewal(s.teamGate)
	return res, nil
}
func (g *TeamGate) RenewInflightBalance(ctx context.Context, id int64, _ string, _ time.Duration) (bool, error) {
	r, err := g.db.ExecContext(ctx, "UPDATE team_requests SET expires_at=now()+interval '30 minutes' WHERE id=$1", id)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n > 0, err
}

func (s *BillingCacheService) ReserveTeamEstimate(ctx context.Context, key *APIKey, amount float64, fixed bool) error {
	res := InflightReservationFromContext(ctx)
	if s.teamGate == nil || res == nil || res.teamRequest == 0 {
		return ErrBillingServiceUnavailable
	}
	if !fixed && s.cfg != nil && s.cfg.Billing.InflightReservation.MaxReservationUSD > 0 {
		amount = min(amount, s.cfg.Billing.InflightReservation.MaxReservationUSD)
	}
	tx, err := s.teamGate.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var id int64
	if err = tx.QueryRowContext(ctx, "SELECT t.id FROM teams t JOIN team_requests r ON r.team_id=t.id WHERE r.id=$1 AND r.api_key_id=$2 FOR UPDATE OF t", res.teamRequest, key.ID).Scan(&id); err != nil {
		return ErrTeamUnavailable
	}
	budget, err := teamAvailable(ctx, tx, key, false)
	if err != nil {
		return err
	}
	// Reserve against each limit independently: a teammate's pending request
	// consumes the shared budget but cannot exhaust this member's allowance.
	var total, member, own float64
	err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(r.estimate),0),
 coalesce(sum(r.estimate) FILTER (WHERE k.team_member_id=current_key.team_member_id),0),
 coalesce(sum(r.estimate) FILTER (WHERE k.id=current_key.id),0)
 FROM team_requests r JOIN api_keys k ON k.id=r.api_key_id JOIN api_keys current_key ON current_key.id=$3
 WHERE r.team_id=$1 AND r.id<>$2 AND r.expires_at>now()`, id, res.teamRequest, key.ID).Scan(&total, &member, &own)
	if err != nil {
		return err
	}
	exceeds := func(used, left float64) bool {
		return (fixed || used > 0) && QuantizeUsageBillingAmount(used+amount) > left
	}
	if exceeds(total, budget.team) || budget.member.Valid && exceeds(member, budget.member.Float64) || budget.key.Valid && exceeds(own, budget.key.Float64) {
		return ErrInsufficientBalance
	}
	if _, err = tx.ExecContext(ctx, "UPDATE team_requests SET estimate=$1 WHERE id=$2", amount, res.teamRequest); err != nil {
		return err
	}
	return tx.Commit()
}
