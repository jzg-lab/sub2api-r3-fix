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
	checkinWindowDays     = 7
	checkinTokenTarget    = 100_000_000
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

type CheckinMakeup struct {
	Day        string             `json:"day"`
	Reward     float64            `json:"reward"`
	WeekStreak int                `json:"week_streak"`
	Milestones []CheckinMilestone `json:"milestones"`
}

type DailyCheckin struct {
	// Today first, plus the day before the window for a repair at the oldest boundary.
	streaks       pq.Int64Array
	creditedToday pq.Int64Array
	Today         string             `json:"today"`
	MakeupDays    []string           `json:"makeup_days"`
	Makeup        *CheckinMakeup     `json:"makeup,omitempty"`
	TodayTokens   int64              `json:"today_tokens"`
	TokenTarget   int64              `json:"token_target"`
	Milestones    []CheckinMilestone `json:"milestones"`
	Eligible      bool               `json:"eligible"`
	Permanent     bool               `json:"permanent"`
	ExpiresAt     *time.Time         `json:"expires_at,omitempty"`
	CheckedIn     bool               `json:"checked_in"`
	Streak        int                `json:"streak"`
	Reward        float64            `json:"reward"`
	MinReward     float64            `json:"min_reward"`
	MaxReward     float64            `json:"max_reward"`
	WeekBonus     float64            `json:"week_bonus"`
	NextDay       time.Time          `json:"next_day"`
}

var checkinZone = time.FixedZone("UTC+8", 8*60*60)

func (s *RedeemService) GetDailyCheckin(ctx context.Context, uid int64) (*DailyCheckin, error) {
	return readDailyCheckin(ctx, s.entClient, uid, time.Now())
}

func readDailyCheckin(ctx context.Context, client *dbent.Client, uid int64, now time.Time) (*DailyCheckin, error) {
	local := now.In(checkinZone)
	today := local.Format(time.DateOnly)
	next := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, checkinZone)
	rows, err := client.QueryContext(ctx, `
-- Membership principal includes admin credits and the historical opening balance.
-- Use the peak so a later refund cannot revoke an already earned permanent check-in.
SELECT COALESCE(e.permanent,FALSE) OR EXISTS (
           SELECT 1 FROM (
               SELECT SUM(amount) OVER (ORDER BY id) AS principal
               FROM membership_events WHERE user_id=$1
                 AND kind IN ('opening','admin','card','online','refund')
           ) ledger WHERE principal >= 1000
       ),
       GREATEST(e.last_card_at, (
           SELECT MAX(r.used_at) FROM redeem_codes r WHERE r.used_by=$1
             AND r.type='admin_balance' AND r.value > 0 AND r.used_at > $3
       ), (
           SELECT MAX(p.paid_at) FROM payment_orders p WHERE p.user_id = $1
             AND p.paid_at > $3 AND checkin_order_recharge(p) IS NOT NULL
       )),
       COALESCE(c.reward, 0), c.milestone_days,
       (SELECT COALESCE(SUM(input_tokens::bigint + output_tokens + cache_creation_tokens + cache_read_tokens),0)
        FROM usage_logs WHERE user_id=$1 AND created_at >= $4 AND created_at < $5),
       ARRAY(SELECT COALESCE(d.streak, 0) FROM generate_series(0,$6::int) AS n
             LEFT JOIN user_daily_checkins d ON d.user_id=$1 AND d.day=$2::date-n ORDER BY n),
       COALESCE(to_char(m.day, 'YYYY-MM-DD'), ''), COALESCE(m.reward, 0),
       COALESCE(m.makeup_week_streak, 0), m.milestone_days
FROM (SELECT 1) AS anchor
LEFT JOIN user_checkin_eligibility e ON e.user_id = $1
LEFT JOIN user_daily_checkins c ON c.user_id=$1 AND c.day=$2::date
LEFT JOIN user_daily_checkins m ON m.user_id=$1 AND m.makeup_on=$2::date`,
		uid, today, now.Add(-30*24*time.Hour), next.AddDate(0, 0, -1), next, checkinWindowDays)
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
	var makeupBonuses pq.Int64Array
	var makeup CheckinMakeup
	if err := rows.Scan(&state.Permanent, &last, &state.Reward, &state.creditedToday,
		&state.TodayTokens, &state.streaks, &makeup.Day, &makeup.Reward, &makeup.WeekStreak, &makeupBonuses); err != nil {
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
	state.Today = today
	state.NextDay = next
	state.TokenTarget = checkinTokenTarget
	if makeup.Day != "" {
		makeup.Milestones = checkinMilestones(0, makeupBonuses)
		state.Makeup = &makeup
	}
	state.MinReward = checkinMinCents / 100.0
	state.MaxReward = checkinMaxCents / 100.0
	state.WeekBonus = checkinWeekBonusCents / 100.0
	state.updateProgress()
	return &state, nil
}

func (state *DailyCheckin) updateProgress() {
	state.CheckedIn = state.streaks[0] > 0
	state.Streak = int(state.streaks[0])
	if !state.CheckedIn {
		state.Streak = int(state.streaks[1])
	}
	state.MakeupDays = make([]string, 0, checkinWindowDays)
	for i := checkinWindowDays - 1; i >= 0; i-- {
		if state.streaks[i] == 0 {
			state.MakeupDays = append(state.MakeupDays, state.NextDay.AddDate(0, 0, -1-i).Format(time.DateOnly))
		}
	}
	state.Milestones = checkinMilestones(state.Streak, state.creditedToday)
	// A bridged streak can reach a milestone on a previously signed day.
	if state.CheckedIn && state.Makeup != nil {
		for i, tier := range state.Makeup.Milestones {
			if tier.Credited && state.Streak%tier.Days == 0 {
				state.Milestones[i] = tier
			}
		}
	}
}

func (s *RedeemService) ClaimDailyCheckin(ctx context.Context, uid int64) (*DailyCheckin, error) {
	return s.claimCheckin(ctx, uid, "", "")
}

func (s *RedeemService) ClaimMakeupCheckin(ctx context.Context, uid int64, day, today string) (*DailyCheckin, error) {
	if day == "" || today == "" {
		return nil, infraerrors.BadRequest("CHECKIN_DAY_REQUIRED", "Select a date to make up")
	}
	return s.claimCheckin(ctx, uid, day, today)
}

func (s *RedeemService) claimCheckin(ctx context.Context, uid int64, day, today string) (*DailyCheckin, error) {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	// Serialize overlapping claims across instances before reading the current streak.
	if _, err = tx.User.Query().Where(user.IDEQ(uid), user.Enterprise(false)).ForUpdate().OnlyID(ctx); err != nil {
		return nil, err
	}
	now := time.Now()
	state, err := readDailyCheckin(ctx, tx.Client(), uid, now)
	if err != nil {
		return nil, err
	}
	offset := 0
	var makeupOn *string
	if day == "" {
		if state.CheckedIn {
			return state, nil
		}
		if !state.Eligible {
			return nil, infraerrors.Forbidden("CHECKIN_INELIGIBLE", "No qualifying recharge")
		}
		day = state.Today
	} else {
		if today != state.Today {
			return nil, infraerrors.BadRequest("CHECKIN_DAY_CHANGED", "Refresh after midnight")
		}
		if state.Makeup != nil {
			if state.Makeup.Day == day {
				return state, nil
			}
			return nil, infraerrors.Conflict("CHECKIN_MAKEUP_USED", "Already used today's make-up")
		}
		if state.TodayTokens < checkinTokenTarget {
			return nil, infraerrors.Forbidden("CHECKIN_USAGE_REQUIRED", "Insufficient usage today")
		}
		target, err := time.ParseInLocation(time.DateOnly, day, checkinZone)
		if err != nil || !slices.Contains(state.MakeupDays, day) {
			return nil, infraerrors.BadRequest("CHECKIN_DAY_UNAVAILABLE", "Select an unsigned date in the last seven days")
		}
		makeupOn = &today
		offset = int(state.NextDay.Sub(target)/(24*time.Hour)) - 1
	}
	left := int(state.streaks[offset+1])
	right := 0
	for right < offset && state.streaks[offset-right-1] > 0 {
		right++
	}
	draw, err := rand.Int(rand.Reader, big.NewInt(checkinMaxCents-checkinMinCents+1))
	if err != nil {
		return nil, err
	}
	// At most six later dates can join, so none of them had earned a seven-day
	// or longer bonus. Credit only thresholds newly crossed by the combined run.
	combined := left + 1 + right
	cents := checkinMinCents + draw.Int64()
	makeupWeek := 0
	if combined/7 > left/7 {
		cents += checkinWeekBonusCents
		if makeupOn != nil {
			makeupWeek = combined / 7 * 7
		}
	}
	creditedDays := pq.Int64Array{}
	for _, tier := range state.Milestones {
		if combined/tier.Days > left/tier.Days {
			cents += int64(tier.Reward) * 100
			creditedDays = append(creditedDays, int64(tier.Days))
		}
	}
	reward := float64(cents) / 100
	_, err = tx.Client().ExecContext(ctx, `INSERT INTO user_daily_checkins
        (user_id,day,streak,reward,milestone_days,makeup_on,makeup_week_streak)
        VALUES ($1,$2::date,$3,$4,$5,$6::date,NULLIF($7::int,0))`, uid, day, left+1, reward, creditedDays, makeupOn, makeupWeek)
	if err != nil {
		return nil, err
	}
	if right > 0 {
		_, err = tx.Client().ExecContext(ctx, `UPDATE user_daily_checkins SET streak=streak+$3
            WHERE user_id=$1 AND day>$2::date AND day<=$2::date+$4::int`, uid, day, left+1, right)
		if err != nil {
			return nil, err
		}
	}
	// Reward credit must never increment total_recharged or issue a referral rebate.
	if err := tx.User.UpdateOneID(uid).AddBalance(reward).Select(user.FieldID).Exec(ctx); err != nil {
		return nil, err
	}
	if makeupOn != nil {
		state.Makeup = &CheckinMakeup{Day: day, Reward: reward, WeekStreak: makeupWeek, Milestones: checkinMilestones(0, creditedDays)}
	}
	if offset == 0 {
		state.Reward, state.creditedToday = reward, creditedDays
	}
	for i := 0; i <= right; i++ {
		state.streaks[offset-i] = int64(left + 1 + i)
	}
	state.updateProgress()
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.invalidateRedeemCaches(ctx, uid, &RedeemCode{Type: RedeemTypeBalance})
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
