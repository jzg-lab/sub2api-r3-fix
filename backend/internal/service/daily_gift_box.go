package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"math/big"
	"time"

	entsql "entgo.io/ent/dialect/sql"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/user"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type DailyGiftBoxes struct {
	Day       string    `json:"day"`
	NextDay   time.Time `json:"next_day"`
	recharge  string
	Available bool     `json:"available"`
	Tier      string   `json:"tier,omitempty"`
	Reward    *float64 `json:"reward,omitempty"`
}

// Each of the 10,000 tier tickets has 11 equally likely daily reward rates.
const surpriseDrawSize = 10_000 * 11

func surpriseRate(draw int64) (tier string, basisPoints int64) {
	switch ticket := draw / 11; {
	case ticket < 9600:
		return "daily", 100 + draw%11
	case ticket < 9990:
		return "double", 200
	case ticket < 9999:
		return "rare", 500
	default:
		return "hidden", 1000
	}
}

func (s *RedeemService) GetDailyGiftBoxes(ctx context.Context, uid int64) (*DailyGiftBoxes, error) {
	return readDailyGiftBoxes(ctx, s.entClient, uid, time.Now())
}

func readDailyGiftBoxes(ctx context.Context, client *dbent.Client, uid int64, now time.Time) (*DailyGiftBoxes, error) {
	local := now.In(checkinZone)
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, checkinZone)
	state := &DailyGiftBoxes{Day: start.Format(time.DateOnly), NextDay: start.AddDate(0, 0, 1)}
	rows, err := client.QueryContext(ctx, `
WITH total AS (
 SELECT COALESCE((SELECT amount FROM user_daily_box_cards WHERE user_id=$1 AND day=$2::date),0)
      + COALESCE((SELECT SUM(checkin_order_recharge(p)) FROM payment_orders p WHERE p.user_id=$1
                AND p.order_type='balance' AND p.completed_at >= $3 AND p.completed_at < $4),0) AS amount
)
SELECT amount::text, amount > 0 AND ceil(amount * 1000000) <= floor(amount * 1100000),
       coalesce(b.tier, ''), COALESCE(b.reward,
                (SELECT SUM(cents)/100.0 FROM user_daily_box_claims WHERE user_id=$1 AND day=$2::date))
FROM total LEFT JOIN user_daily_mystery_boxes b ON b.user_id=$1 AND b.day=$2::date`, uid, state.Day, start, state.NextDay)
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
	if err := rows.Scan(&state.recharge, &state.Available, &state.Tier, &state.Reward); err != nil {
		return nil, err
	}
	state.Available = state.Available && state.Reward == nil
	return state, nil
}

func (s *RedeemService) OpenDailyGiftBox(ctx context.Context, uid int64, day string) (*DailyGiftBoxes, error) {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.User.Query().Where(user.IDEQ(uid), user.Enterprise(false)).ForUpdate().OnlyID(ctx); err != nil {
		return nil, err
	}
	state, err := readDailyGiftBoxes(ctx, tx.Client(), uid, time.Now())
	if err != nil {
		return nil, err
	}
	if day != state.Day {
		return nil, infraerrors.BadRequest("INVALID_GIFT_BOX", "Refresh today's gift boxes")
	}
	if state.Reward != nil {
		return state, nil
	}
	if !state.Available {
		return nil, infraerrors.Conflict("GIFT_BOX_UNAVAILABLE", "No such box is available")
	}
	draw, err := rand.Int(rand.Reader, big.NewInt(surpriseDrawSize))
	if err != nil {
		return nil, err
	}
	tier, rate := surpriseRate(draw.Int64())
	rows, err := tx.Client().QueryContext(ctx, `
WITH basis AS (SELECT $3::numeric AS amount), credited AS (
    INSERT INTO user_daily_mystery_boxes(user_id,day,recharge,tier,rate_bps,reward)
    SELECT $1,$2::date,amount,$5,$4::int,
           least(5000, greatest(ceil(amount*1000000)/100000000,
                       least(floor(amount*10000000)/100000000, round(amount*$4::int/10000,8))))
    FROM basis RETURNING user_id, reward
)
UPDATE users u SET balance=u.balance+c.reward, updated_at=now()
FROM credited c WHERE u.id=c.user_id RETURNING c.reward`, uid, day, state.recharge, rate, tier)
	if err != nil {
		return nil, err
	}
	var reward float64
	err = entsql.ScanOne(rows, &reward)
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	s.invalidateRedeemCaches(ctx, uid, &RedeemCode{Type: RedeemTypeBalance})
	state.Tier = tier
	state.Reward = &reward
	state.Available = false
	return state, nil
}
