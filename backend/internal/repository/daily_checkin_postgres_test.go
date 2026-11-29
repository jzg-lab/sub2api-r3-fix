//go:build unit

package repository

import (
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestDailyCheckinPostgres(t *testing.T) {
	db := scopedAdminKeyTestDB(t)
	ctx := t.Context()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := db.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	exec(`ALTER TABLE users ADD COLUMN balance numeric DEFAULT 0, ADD COLUMN total_recharged numeric DEFAULT 0,
	    ADD COLUMN updated_at timestamptz, ADD COLUMN deleted_at timestamptz;
		INSERT INTO users(id) VALUES(1),(2),(3),(4),(5);
		CREATE TABLE redeem_codes(code text, used_by bigint, used_at timestamptz, type text, value numeric, validity_days int, group_id bigint);
		CREATE TABLE payment_orders(user_id bigint, recharge_code text, paid_at timestamptz, completed_at timestamptz,
		    order_type text, status text, amount numeric, pay_amount numeric, bonus_amount numeric, refund_amount numeric);
		INSERT INTO redeem_codes VALUES ('card',1,now()-interval '40 days','balance',999.99,0,NULL),
		 ('online',1,now(),'balance',120,0,NULL), ('gift',2,now(),'admin_balance',10000,0,NULL),
		 ('affiliate',2,now(),'affiliate_balance',10000,0,NULL),('sub',3,now(),'subscription',0,30,1);
		INSERT INTO payment_orders VALUES (1,'online',now(),now(),'balance','REFUNDED',120,10,20,120);`)
	m, err := migrations.FS.ReadFile("279_daily_checkin.sql")
	require.NoError(t, err)
	exec(string(m))
	milestoneMigration, err := migrations.FS.ReadFile("281_checkin_milestones.sql")
	require.NoError(t, err)
	exec(string(milestoneMigration))
	giftMigration, err := migrations.FS.ReadFile("282_daily_gift_boxes.sql")
	require.NoError(t, err)
	exec(string(giftMigration))
	mysteryMigration, err := migrations.FS.ReadFile("284_daily_mystery_boxes.sql")
	require.NoError(t, err)
	exec(string(mysteryMigration))
	tiers, err := migrations.FS.ReadFile("285_daily_surprise_tiers.sql")
	require.NoError(t, err)
	exec(string(tiers))
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	s := service.NewRedeemService(nil, nil, nil, nil, nil, client, nil, nil)
	state := func(uid int64) *service.DailyCheckin {
		t.Helper()
		out, err := s.GetDailyCheckin(ctx, uid)
		require.NoError(t, err)
		return out
	}
	require.False(t, state(1).Eligible)
	require.False(t, state(2).Eligible)
	_, err = s.ClaimDailyCheckin(ctx, 2)
	require.Error(t, err)
	require.True(t, state(3).Eligible)
	require.False(t, state(3).Permanent)
	exec(`INSERT INTO redeem_codes VALUES ('penny',NULL,NULL,'balance',0.01,0,NULL);
	      UPDATE redeem_codes SET used_by=1, used_at=now() WHERE code='penny';
	      DELETE FROM redeem_codes WHERE code IN ('card','penny')`)
	require.True(t, state(1).Permanent)
	// Replaying the migration cannot double the seeded balances.
	exec(string(m))
	var cardTotal float64
	require.NoError(t, db.QueryRow("SELECT recharge FROM user_checkin_eligibility WHERE user_id=1").Scan(&cardTotal))
	require.Equal(t, 1000.0, cardTotal)

	exec(`INSERT INTO payment_orders VALUES (4,'direct',now(),NULL,'balance','RECHARGING',1100,100,101,0);
	      INSERT INTO redeem_codes VALUES ('direct',4,now(),'balance',1100,0,NULL);
	      UPDATE payment_orders SET status='COMPLETED',completed_at=now() WHERE recharge_code='direct'`)
	require.True(t, state(4).Eligible)
	require.False(t, state(4).Permanent)
	exec(`UPDATE payment_orders SET status='PARTIALLY_REFUNDED',refund_amount=550 WHERE recharge_code='direct'`)
	var net float64
	require.NoError(t, db.QueryRow("SELECT recharge FROM user_checkin_eligibility WHERE user_id=4").Scan(&net))
	require.Equal(t, 499.5, net)
	require.True(t, state(4).Eligible)
	exec(`UPDATE payment_orders SET status='REFUNDED',refund_amount=1100 WHERE recharge_code='direct'`)
	require.False(t, state(4).Eligible)
	exec(`INSERT INTO payment_orders VALUES (5,'sub-pay',now(),now(),'subscription','COMPLETED',1500,1500,0,0)`)
	require.True(t, state(5).Eligible)
	require.False(t, state(5).Permanent)
	exec(`UPDATE payment_orders SET paid_at=now()-interval '30 days' WHERE recharge_code='sub-pay'`)
	require.False(t, state(5).Eligible)
	exec(`UPDATE payment_orders SET paid_at=now()-interval '29 days' WHERE recharge_code='sub-pay'`)
	require.True(t, state(5).Eligible)
	// A failing balance update must roll back today's check-in and streak.
	exec(`ALTER TABLE users ADD CONSTRAINT test_no_credit CHECK (id <> 5 OR balance = 0)`)
	_, err = s.ClaimDailyCheckin(ctx, 5)
	require.Error(t, err)
	require.False(t, state(5).CheckedIn)
	exec(`ALTER TABLE users DROP CONSTRAINT test_no_credit`)
	retry, err := s.ClaimDailyCheckin(ctx, 5)
	require.NoError(t, err)
	require.Equal(t, 1, retry.Streak)

	// One credit for concurrent first claims, including the seventh-day bonus.
	exec(`INSERT INTO user_daily_checkins(user_id,day,streak,reward) VALUES (1, (now() AT TIME ZONE 'Asia/Shanghai')::date-1,6,0.10)`)
	const callers = 6
	var wg sync.WaitGroup
	rewards := make([]float64, callers)
	errors := make([]error, callers)
	for i := range callers {
		wg.Go(func() {
			var result *service.DailyCheckin
			result, errors[i] = s.ClaimDailyCheckin(ctx, 1)
			if result != nil {
				rewards[i] = result.Reward
			}
		})
	}
	wg.Wait()
	for i := range callers {
		require.NoError(t, errors[i])
		require.Equal(t, rewards[0], rewards[i])
	}
	require.GreaterOrEqual(t, rewards[0], 5.10)
	require.LessOrEqual(t, rewards[0], 5.50)
	var balance, recharge float64
	require.NoError(t, db.QueryRow("SELECT balance,total_recharged FROM users WHERE id=1").Scan(&balance, &recharge))
	require.Equal(t, rewards[0], balance)
	require.Zero(t, recharge)
	got := state(1)
	require.True(t, got.CheckedIn)
	require.Equal(t, 7, got.Streak)
	require.Equal(t, 0, got.NextDay.In(time.FixedZone("Beijing", 8*3600)).Hour())
	// A missing day resets the streak.
	exec(`INSERT INTO user_daily_checkins(user_id,day,streak,reward) VALUES (3, (now() AT TIME ZONE 'Asia/Shanghai')::date-2,6,0.10)`)
	got, err = s.ClaimDailyCheckin(ctx, 3)
	require.NoError(t, err)
	require.Equal(t, 1, got.Streak)
	require.LessOrEqual(t, got.Reward, 0.50)
	exec(`INSERT INTO user_daily_checkins(user_id,day,streak,reward) VALUES (1,'2020-02-29',1,0.31),(2,'2020-02-29',1,0.47),(1,'2020-03-01',2,0.22)`)
	days, err := s.CheckinMonth(ctx, 1, "2020-02")
	require.NoError(t, err)
	require.Equal(t, []service.CheckinDay{{Day: "2020-02-29", Reward: 0.31}}, days)
	_, err = s.CheckinMonth(ctx, 1, "2020-13")
	require.Error(t, err)

	for _, tc := range []struct {
		day      int
		bonus    float64
		credited []int
	}{
		{31, 50, []int{31}}, {62, 50, []int{31}}, {90, 100, []int{90}},
		{361, 1000, []int{361}}, {217, 55.00, []int{31}}, {2790, 150, []int{31, 90}},
	} {
		exec("DELETE FROM user_daily_checkins WHERE user_id=3")
		exec(`INSERT INTO user_daily_checkins(user_id,day,streak,reward)
                VALUES(3,(now() AT TIME ZONE 'Asia/Shanghai')::date-1,$1,0.10)`, tc.day-1)
		var before float64
		require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=3").Scan(&before))
		claim, err := s.ClaimDailyCheckin(ctx, 3)
		require.NoError(t, err)
		require.InDelta(t, tc.bonus+0.30, claim.Reward, 0.20001)
		var credited []int
		for _, tier := range claim.Milestones {
			if tier.Credited {
				credited = append(credited, tier.Days)
				require.Equal(t, tier.Days, tier.Progress)
			}
		}
		require.Equal(t, tc.credited, credited)
		repeat, err := s.ClaimDailyCheckin(ctx, 3)
		require.NoError(t, err)
		require.Equal(t, claim.Milestones, repeat.Milestones)
		require.Equal(t, claim.Reward, repeat.Reward)
		var after float64
		require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=3").Scan(&after))
		require.InDelta(t, before+claim.Reward, after, 0.00001)
	}

	t.Run("daily gift boxes", func(t *testing.T) {
		boxes := func(uid int64) *service.DailyGiftBoxes {
			t.Helper()
			out, err := s.GetDailyGiftBoxes(ctx, uid)
			require.NoError(t, err)
			return out
		}
		require.True(t, boxes(1).Available)
		require.False(t, boxes(2).Available)
		require.False(t, boxes(3).Available)
		exec(`INSERT INTO redeem_codes VALUES ('old-box',2,now()-interval '1 day','balance',900,0,NULL), ('removed-box',2,now(),'balance',5,0,NULL)`)
		exec("DELETE FROM redeem_codes WHERE code='removed-box'")
		exec(`INSERT INTO redeem_codes VALUES ('small',2,now(),'balance',4.99,0,NULL)`)
		require.True(t, boxes(2).Available)
		exec(`INSERT INTO payment_orders VALUES (2,'box-order',now(),now(),'balance','COMPLETED',110,10,10,0);
            INSERT INTO redeem_codes VALUES ('box-order',2,now(),'balance',110,0,NULL)`)
		today := boxes(2)
		require.True(t, today.Available)
		_, err := s.OpenDailyGiftBox(ctx, 2, today.NextDay.Format(time.DateOnly))
		require.Error(t, err)
		exec("ALTER TABLE users ADD CONSTRAINT box_credit_fails CHECK(id<>2 OR balance=0)")
		_, err = s.OpenDailyGiftBox(ctx, 2, today.Day)
		require.Error(t, err)
		require.Nil(t, boxes(2).Reward)
		exec("ALTER TABLE users DROP CONSTRAINT box_credit_fails")
		var wg sync.WaitGroup
		var failures [4]error
		for i := range failures {
			wg.Go(func() { _, failures[i] = s.OpenDailyGiftBox(ctx, 2, today.Day) })
		}
		wg.Wait()
		for _, err := range failures {
			require.NoError(t, err)
		}
		after := boxes(2)
		require.NotNil(t, after.Reward)
		require.False(t, after.Available)
		var basis, balance float64
		require.NoError(t, db.QueryRow("SELECT recharge FROM user_daily_mystery_boxes WHERE user_id=2").Scan(&basis))
		require.Equal(t, 109.99, basis)
		require.GreaterOrEqual(t, *after.Reward, 1.0999)
		require.LessOrEqual(t, *after.Reward, 10.999)
		exec(`INSERT INTO redeem_codes VALUES ('late-topup',2,now(),'balance',800,0,NULL)`)
		again, err := s.OpenDailyGiftBox(ctx, 2, today.Day)
		require.NoError(t, err)
		require.NotEmpty(t, after.Tier)
		require.Equal(t, after.Tier, again.Tier)
		require.Equal(t, after.Reward, again.Reward)
		require.False(t, again.Available)
		require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=2").Scan(&balance))
		require.Equal(t, *after.Reward, balance)
		exec(`INSERT INTO redeem_codes VALUES ('tiny',3,now(),'balance',0.01,0,NULL)`)
		small, err := s.OpenDailyGiftBox(ctx, 3, today.Day)
		require.NoError(t, err)
		require.GreaterOrEqual(t, *small.Reward, 0.0001)
		require.LessOrEqual(t, *small.Reward, 0.001)
		exec(`INSERT INTO user_daily_box_claims VALUES(4,$1,1,11),(4,$1,2,13)`, today.Day)
		require.Equal(t, 0.24, *boxes(4).Reward)
		require.False(t, boxes(4).Available)
	})

}
