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
	exec(`ALTER TABLE users ADD COLUMN enterprise boolean NOT NULL DEFAULT false, ADD COLUMN balance numeric DEFAULT 0, ADD COLUMN total_recharged numeric DEFAULT 0,
	    ADD COLUMN updated_at timestamptz, ADD COLUMN deleted_at timestamptz;
		INSERT INTO users(id) VALUES(1),(2),(3),(4),(5);
		CREATE TABLE usage_logs(user_id bigint,created_at timestamptz,input_tokens int,output_tokens int,cache_creation_tokens int,cache_read_tokens int);
		CREATE TABLE redeem_codes(code text, used_by bigint, used_at timestamptz, type text, value numeric, validity_days int, group_id bigint);
		CREATE TABLE payment_orders(user_id bigint, recharge_code text, paid_at timestamptz, completed_at timestamptz,
		    order_type text, status text, amount numeric, pay_amount numeric, bonus_amount numeric, refund_amount numeric);
		INSERT INTO redeem_codes VALUES ('card',1,now()-interval '40 days','balance',999.99,0,NULL),
		 ('online',1,now(),'balance',120,0,NULL), ('gift',2,now(),'admin_balance',-10000,0,NULL),
		 ('affiliate',2,now(),'affiliate_balance',10000,0,NULL),('sub',3,now(),'subscription',0,30,1);
		INSERT INTO payment_orders VALUES (1,'online',now(),now(),'balance','REFUNDED',120,10,20,120);`)
	m, err := migrations.FS.ReadFile("279_daily_checkin.sql")
	require.NoError(t, err)
	exec(string(m))
	milestoneMigration, err := migrations.FS.ReadFile("281_checkin_milestones.sql")
	require.NoError(t, err)
	exec(string(milestoneMigration))
	makeupMigration, err := migrations.FS.ReadFile("294_checkin_makeup.sql")
	require.NoError(t, err)
	exec(string(makeupMigration))
	giftMigration, err := migrations.FS.ReadFile("282_daily_gift_boxes.sql")
	require.NoError(t, err)
	exec(string(giftMigration))
	mysteryMigration, err := migrations.FS.ReadFile("284_daily_mystery_boxes.sql")
	require.NoError(t, err)
	exec(string(mysteryMigration))
	tiers, err := migrations.FS.ReadFile("285_daily_surprise_tiers.sql")
	require.NoError(t, err)
	exec(string(tiers))
	exec("INSERT INTO user_daily_mystery_boxes VALUES(1,'2020-01-01',600000,6000,'daily')")
	capMigration, err := migrations.FS.ReadFile("295_daily_mystery_box_cap.sql")
	require.NoError(t, err)
	exec(string(capMigration))
	var historical float64
	require.NoError(t, db.QueryRow("SELECT reward FROM user_daily_mystery_boxes WHERE day='2020-01-01'").Scan(&historical))
	require.Equal(t, 6000.0, historical)
	// The membership opening event includes positive admin adjustments made before migration 292.
	exec(`ALTER TABLE payment_orders ADD COLUMN id bigserial;
		INSERT INTO users(id) VALUES (20),(21),(22),(23),(24);
		INSERT INTO redeem_codes VALUES ('old-admin',20,now()-interval '45 days','admin_balance',1000,0,NULL),
		 ('old-small',21,now()-interval '30 days','admin_balance',999.99,0,NULL),
		 ('recent',22,now()-interval '29 days','admin_balance',12,0,NULL)`)
	for _, name := range []string{"292_membership.sql", "296_membership_paid_bonus.sql"} {
		raw, err := migrations.FS.ReadFile(name)
		require.NoError(t, err)
		exec(string(raw))
	}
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
	t.Run("admin credits qualify for check-in but do not grant a mystery box", func(t *testing.T) {
		require.True(t, state(20).Permanent)
		require.False(t, state(21).Eligible)
		require.True(t, state(22).Eligible)
		require.NotNil(t, state(22).ExpiresAt)
		require.False(t, state(22).Permanent)
		exec(`INSERT INTO redeem_codes VALUES ('admin-penny',21,now(),'admin_balance',0.01,0,NULL),
			('zero',23,now(),'admin_balance',0,0,NULL),('debit',23,now(),'admin_balance',-99,0,NULL),
			('pending',23,NULL,'admin_balance',2000,0,NULL)`)
		require.True(t, state(21).Permanent)
		require.False(t, state(23).Eligible)
		exec("INSERT INTO redeem_codes VALUES ('added',23,now(),'admin_balance',1,0,NULL)")
		current := state(23)
		require.True(t, current.Eligible)
		require.False(t, current.Permanent)
		require.NotNil(t, current.ExpiresAt)
		claimed, err := s.ClaimDailyCheckin(ctx, 23)
		require.NoError(t, err)
		require.True(t, claimed.CheckedIn)
		var boxes int
		require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM user_daily_box_cards WHERE user_id=23").Scan(&boxes))
		require.Zero(t, boxes)
	})
	t.Run("mixed principal qualifies once and stays permanent after refund", func(t *testing.T) {
		exec(`INSERT INTO redeem_codes VALUES ('mixed-admin',24,now(),'admin_balance',500,0,NULL);
			INSERT INTO payment_orders VALUES (24,'mixed-order',now(),now(),'balance','COMPLETED',510,10,11,0);
			INSERT INTO redeem_codes VALUES ('mixed-order',24,now(),'balance',510,0,NULL)`)
		require.False(t, state(24).Permanent)
		exec("INSERT INTO redeem_codes VALUES ('mixed-card',24,now(),'balance',1,0,NULL)")
		exec("UPDATE payment_orders SET status='REFUNDED',refund_amount=510 WHERE user_id=24")
		exec("DELETE FROM redeem_codes WHERE used_by=24")
		require.True(t, state(24).Permanent)
	})
	t.Run("make up today without recharge and enforce the Beijing usage threshold", func(t *testing.T) {
		exec(`INSERT INTO users(id) VALUES(7);
			INSERT INTO usage_logs VALUES
			 (7,(now() AT TIME ZONE 'Asia/Shanghai')::date AT TIME ZONE 'Asia/Shanghai', 20000000,20000000,10000000,49999999),
			 (7,now()-interval '24 hours',500,0,0,0),(7,now()+interval '24 hours',500,0,0,0),(2,now(),500,0,0,0)`)
		require.Equal(t, int64(99999999), state(7).TodayTokens)
		_, below := s.ClaimMakeupCheckin(ctx, 7, state(7).Today, state(7).Today)
		require.Error(t, below)
		_, err := s.ClaimDailyCheckin(ctx, 7)
		require.Error(t, err)
		exec("INSERT INTO usage_logs VALUES(7,now(),0,0,0,1)")
		today := state(7).Today
		require.False(t, state(7).Eligible)
		require.Len(t, state(7).MakeupDays, 7)
		claim, err := s.ClaimMakeupCheckin(ctx, 7, today, today)
		require.NoError(t, err)
		require.False(t, claim.Permanent)
		require.True(t, claim.CheckedIn)
		require.Equal(t, claim.Reward, claim.Makeup.Reward)
		require.Equal(t, state(7), claim)
		require.Len(t, claim.MakeupDays, 6)
		retry, err := s.ClaimDailyCheckin(ctx, 7)
		require.NoError(t, err)
		require.Equal(t, claim.Reward, retry.Reward)
	})
	t.Run("repair an interrupted streak after today's normal claim", func(t *testing.T) {
		exec(`INSERT INTO users(id) VALUES(10),(11);
        INSERT INTO user_checkin_eligibility(user_id,recharge,permanent) VALUES (10,1000,true);
        INSERT INTO usage_logs VALUES (10,now(),200000000,0,0,0),(11,now(),100000000,0,0,0);
        INSERT INTO user_daily_checkins(user_id,day,streak,reward)
        SELECT 10,(now() AT TIME ZONE 'Asia/Shanghai')::date-n,CASE WHEN n=7 THEN 25 ELSE 6-n END,0.2
        FROM unnest(ARRAY[7,5,4,3,2,1]) n`)
		normal, err := s.ClaimDailyCheckin(ctx, 10)
		require.NoError(t, err)
		require.Equal(t, 6, normal.Streak)
		today := normal.Today
		day := func(offset int) string { return normal.NextDay.AddDate(0, 0, offset-1).Format(time.DateOnly) }
		require.Equal(t, []string{day(-6)}, normal.MakeupDays)
		for _, invalid := range []int{-7, -5, 0, 1} {
			_, err = s.ClaimMakeupCheckin(ctx, 10, day(invalid), today)
			require.Error(t, err)
		}
		_, err = s.ClaimMakeupCheckin(ctx, 10, day(-6), day(-1))
		require.Error(t, err)
		exec("ALTER TABLE users ADD CONSTRAINT fail_makeup CHECK (id<>10 OR balance<1)")
		_, err = s.ClaimMakeupCheckin(ctx, 10, day(-6), today)
		require.Error(t, err)
		require.Nil(t, state(10).Makeup)
		require.Equal(t, 6, state(10).Streak)
		exec("ALTER TABLE users DROP CONSTRAINT fail_makeup")
		fixed, err := s.ClaimMakeupCheckin(ctx, 10, day(-6), today)
		require.NoError(t, err)
		require.Equal(t, 32, fixed.Streak)
		require.Empty(t, fixed.MakeupDays)
		require.Equal(t, normal.Reward, fixed.Reward)
		require.InDelta(t, 55.30, fixed.Makeup.Reward, 0.2001)
		require.Equal(t, 28, fixed.Makeup.WeekStreak)
		require.True(t, fixed.Makeup.Milestones[0].Credited)
		again, err := s.ClaimMakeupCheckin(ctx, 10, day(-6), today)
		require.NoError(t, err)
		require.Equal(t, fixed, again)
		var balance float64
		require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=10").Scan(&balance))
		require.InDelta(t, normal.Reward+fixed.Makeup.Reward, balance, 0.00001)
		var wg sync.WaitGroup
		var attempts [7]error
		for i := range attempts {
			wg.Go(func() { _, attempts[i] = s.ClaimMakeupCheckin(ctx, 11, day(-i), today) })
		}
		wg.Wait()
		successes := 0
		for _, e := range attempts {
			if e == nil {
				successes++
			}
		}
		require.Equal(t, 1, successes)
		require.Len(t, state(11).MakeupDays, 6)
		require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=11").Scan(&balance))
		require.Equal(t, state(11).Makeup.Reward, balance)
	})
	t.Run("repair stops at the next gap and does not change today", func(t *testing.T) {
		exec(`INSERT INTO users(id) VALUES(12);
        INSERT INTO usage_logs VALUES (12,now(),100000000,0,0,0);
        INSERT INTO user_daily_checkins(user_id,day,streak,reward)
        SELECT 12,(now() AT TIME ZONE 'Asia/Shanghai')::date-n,CASE WHEN n=5 THEN 6 ELSE 1 END,0.25
        FROM unnest(ARRAY[5,3,0]) n`)
		before := state(12)
		day := before.NextDay.AddDate(0, 0, -5).Format(time.DateOnly)
		fixed, err := s.ClaimMakeupCheckin(ctx, 12, day, before.Today)
		require.NoError(t, err)
		require.Equal(t, 7, fixed.Makeup.WeekStreak)
		require.Equal(t, 1, fixed.Streak)
		require.Equal(t, before.Reward, fixed.Reward)
		require.Equal(t, state(12), fixed)
	})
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
		exec("INSERT INTO users(id) VALUES(8); INSERT INTO redeem_codes VALUES ('big',8,now(),'balance',600000,0,NULL)")
		for range 2 {
			capped, err := s.OpenDailyGiftBox(ctx, 8, today.Day)
			require.NoError(t, err)
			require.Equal(t, 5000.0, *capped.Reward)
		}
		require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=8").Scan(&balance))
		require.Equal(t, 5000.0, balance)
	})

}
