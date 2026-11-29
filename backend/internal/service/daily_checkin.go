package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"math/big"
	"slices"
	"time"

	"github.com/lib/pq"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/user"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	checkinMinCents       = 10
	checkinMaxCents       = 50
	checkinWeekBonusCents = 500
)

type CheckinMilestone struct {
	Days     int  `json:"days"`
	Reward   int  `json:"reward"`
	Progress int  `json:"progress"`
	Credited bool `json:"credited"`
}

func checkinMilestones(streak int, creditedDays []int64) []CheckinMilestone {
	tiers := []CheckinMilestone{{Days: 31, Reward: 50}, {Days: 90, Reward: 100}, {Days: 361, Reward: 1000}}
	for i := range tiers {
		tier := &tiers[i]
		tier.Progress = streak % tier.Days
		tier.Credited = slices.Contains(creditedDays, int64(tier.Days))
		if tier.Credited {
			tier.Progress = tier.Days
		}
	}
	return tiers
}

type DailyCheckin struct {
	Milestones []CheckinMilestone `json:"milestones"`
	Eligible   bool               `json:"eligible"`
	Permanent  bool               `json:"permanent"`
	ExpiresAt  *time.Time         `json:"expires_at,omitempty"`
	CheckedIn  bool               `json:"checked_in"`
	Streak     int                `json:"streak"`
	Reward     float64            `json:"reward"`
	MinReward  float64            `json:"min_reward"`
	MaxReward  float64            `json:"max_reward"`
	WeekBonus  float64            `json:"week_bonus"`
	NextDay    time.Time          `json:"next_day"`
}

var checkinZone = time.FixedZone("UTC+8", 8*60*60)

func (s *RedeemService) GetDailyCheckin(ctx context.Context, uid int64) (*DailyCheckin, error) {
	return readDailyCheckin(ctx, s.entClient, uid, time.Now())
}

func readDailyCheckin(ctx context.Context, client *dbent.Client, uid int64, now time.Time) (*DailyCheckin, error) {
	local := now.In(checkinZone)
	today := local.Format(time.DateOnly)
	rows, err := client.QueryContext(ctx, `
SELECT COALESCE(e.permanent,FALSE),
       GREATEST(e.last_card_at, (
           SELECT MAX(p.paid_at) FROM payment_orders p WHERE p.user_id = $1
             AND p.paid_at > $3 AND checkin_order_recharge(p) IS NOT NULL
       )),
       COALESCE(c.day = $2::date, FALSE), COALESCE(c.streak, 0), COALESCE(c.reward, 0), c.milestone_days
FROM (SELECT 1) AS anchor
LEFT JOIN user_checkin_eligibility e ON e.user_id = $1
LEFT JOIN LATERAL (
    SELECT day, streak, reward, milestone_days FROM user_daily_checkins
    WHERE user_id = $1 AND day BETWEEN $2::date - 1 AND $2::date ORDER BY day DESC LIMIT 1
) c ON TRUE`, uid, today, now.Add(-30*24*time.Hour))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, sql.ErrNoRows
	}
	var state DailyCheckin
	var last sql.NullTime
	var previousReward float64
	var creditedDays pq.Int64Array
	if err := rows.Scan(&state.Permanent, &last, &state.CheckedIn, &state.Streak, &previousReward, &creditedDays); err != nil {
		return nil, err
	}
	state.Eligible = state.Permanent
	if last.Valid && !state.Permanent {
		end := last.Time.Add(30 * 24 * time.Hour)
		if end.After(now) {
			state.ExpiresAt = &end
			state.Eligible = true
		}
	}
	state.NextDay = time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, checkinZone)
	state.MinReward = checkinMinCents / 100.0
	state.MaxReward = checkinMaxCents / 100.0
	state.WeekBonus = checkinWeekBonusCents / 100.0
	if state.CheckedIn {
		state.Reward = previousReward
	} else {
		creditedDays = nil
	}
	state.Milestones = checkinMilestones(state.Streak, creditedDays)
	return &state, nil
}

func (s *RedeemService) ClaimDailyCheckin(ctx context.Context, uid int64) (*DailyCheckin, error) {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	// Serialize overlapping claims across instances before reading the current streak.
	if _, err = tx.User.Query().Where(user.IDEQ(uid)).ForUpdate().OnlyID(ctx); err != nil {
		return nil, err
	}
	now := time.Now()
	state, err := readDailyCheckin(ctx, tx.Client(), uid, now)
	if err != nil {
		return nil, err
	}
	if state.CheckedIn {
		return state, nil
	}
	if !state.Eligible {
		return nil, infraerrors.Forbidden("CHECKIN_INELIGIBLE", "No qualifying recharge in the past 30 days")
	}
	draw, err := rand.Int(rand.Reader, big.NewInt(checkinMaxCents-checkinMinCents+1))
	if err != nil {
		return nil, err
	}
	state.Streak++
	cents := checkinMinCents + draw.Int64()
	if state.Streak%7 == 0 {
		cents += checkinWeekBonusCents
	}
	creditedDays := pq.Int64Array{}
	for _, tier := range state.Milestones {
		if state.Streak%tier.Days == 0 {
			cents += int64(tier.Reward) * 100
			creditedDays = append(creditedDays, int64(tier.Days))
		}
	}
	state.Milestones = checkinMilestones(state.Streak, creditedDays)
	state.Reward = float64(cents) / 100
	_, err = tx.Client().ExecContext(ctx, `INSERT INTO user_daily_checkins(user_id, day, streak, reward, milestone_days)
VALUES ($1, $2::date, $3, $4, $5)`, uid, now.In(checkinZone).Format(time.DateOnly), state.Streak, state.Reward, creditedDays)
	if err != nil {
		return nil, err
	}
	// Reward credit must never increment total_recharged or issue a referral rebate.
	if err := tx.User.UpdateOneID(uid).AddBalance(state.Reward).Select(user.FieldID).Exec(ctx); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.invalidateRedeemCaches(ctx, uid, &RedeemCode{Type: RedeemTypeBalance})
	state.CheckedIn = true
	return state, nil
}

type CheckinDay struct {
	Day    string  `json:"day"`
	Reward float64 `json:"reward"`
}

func (s *RedeemService) CheckinMonth(ctx context.Context, uid int64, month string) ([]CheckinDay, error) {
	start, err := time.Parse("2006-01", month)
	if err != nil || start.Year() < 1 {
		return nil, infraerrors.BadRequest("CHECKIN_MONTH_INVALID", "Expected month in YYYY-MM format")
	}
	rows, err := s.entClient.QueryContext(ctx, `
SELECT to_char(day, 'YYYY-MM-DD'), reward FROM user_daily_checkins
WHERE user_id = $1 AND day >= $2::date AND day < $2::date + interval '1 month' ORDER BY day`, uid, start.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	days := make([]CheckinDay, 0, 31)
	for rows.Next() {
		var d CheckinDay
		if err := rows.Scan(&d.Day, &d.Reward); err != nil {
			return nil, err
		}
		days = append(days, d)
	}
	return days, rows.Err()
}
