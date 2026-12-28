//go:build unit

package repository

import (
	"encoding/json"
	"sync"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestMembershipPostgres(t *testing.T) {
	db := scopedAdminKeyTestDB(t)
	ctx := t.Context()
	exec := func(q string) { t.Helper(); _, err := db.ExecContext(ctx, q); require.NoError(t, err) }
	exec(`ALTER TABLE users ADD COLUMN enterprise boolean NOT NULL DEFAULT false,ADD COLUMN email text DEFAULT 'user@example.org',ADD COLUMN deleted_at timestamptz, ADD COLUMN balance numeric DEFAULT 0,ADD COLUMN updated_at timestamptz;
 INSERT INTO users(id) VALUES(1),(2),(3);
 CREATE TABLE redeem_codes(code text,used_by bigint,used_at timestamptz,type text,value numeric,validity_days int,group_id bigint);
 CREATE TABLE payment_orders(id bigserial,user_id bigint,recharge_code text,paid_at timestamptz,completed_at timestamptz,order_type text,status text,amount numeric,pay_amount numeric,bonus_amount numeric,refund_amount numeric);
 INSERT INTO redeem_codes VALUES ('card',1,now(),'balance',700),('adjust',1,now(),'admin_balance',200),('deduct',1,now(),'admin_balance',-50),('reward',1,now(),'affiliate_balance',1000),('order',1,now(),'balance',150);
 INSERT INTO payment_orders VALUES(DEFAULT,1,'order',now(),now(),'balance','COMPLETED',150,10,50,0);`)
	migrate := func(name string) {
		t.Helper()
		m, err := migrations.FS.ReadFile(name)
		require.NoError(t, err)
		exec(string(m))
	}
	migrate("279_daily_checkin.sql")
	exec("DELETE FROM redeem_codes WHERE code='card'")
	migrate("292_membership.sql")
	migrate("296_membership_paid_bonus.sql")
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	s := service.NewRedeemService(nil, nil, nil, nil, nil, client, nil, nil)
	state := func(uid int64) map[string]any {
		t.Helper()
		raw, err := s.Membership(ctx, uid, false)
		require.NoError(t, err)
		var data map[string]any
		require.NoError(t, json.Unmarshal(raw, &data))
		return data
	}
	require.Equal(t, 1000.0, state(1)["total"])
	require.Equal(t, "bronze", state(1)["level"])
	require.Equal(t, 0.0, state(2)["total"])
	raw, err := s.MembershipAdmin(ctx, "", 1)
	require.NoError(t, err)
	var draft service.MembershipSettings
	require.NoError(t, json.Unmarshal(raw, &draft))
	draft.Config.Levels[1].Rate = 5
	draft.Config.Levels[1].Reward = 15
	draft.Config.Levels[2].Threshold = 1100
	draft.Config.Levels[2].Reward = 25
	draft.Config.Levels[2].Rate = 10
	raw, err = s.UpdateMembership(ctx, draft, true)
	require.NoError(t, err)
	require.JSONEq(t, `{"affected":1}`, string(raw))
	_, err = s.UpdateMembership(ctx, draft, false)
	require.NoError(t, err)
	_, err = s.UpdateMembership(ctx, draft, false)
	require.Error(t, err)
	_, err = s.ClaimMembership(ctx, 1, 1)
	require.Error(t, err)
	exec(`INSERT INTO payment_orders VALUES(DEFAULT,1,'new',now(),NULL,'balance','RECHARGING',120,10,20,0);
 INSERT INTO redeem_codes VALUES('new',1,now(),'balance',120);
 UPDATE payment_orders SET completed_at=now(),status='COMPLETED' WHERE recharge_code='new';
 UPDATE payment_orders SET status='COMPLETED' WHERE recharge_code='new';`)
	require.Equal(t, 1100.0, state(1)["total"])
	require.Equal(t, 5.0, state(1)["pending"])
	require.Equal(t, 40.0, state(1)["upgrades"])
	exec("ALTER TABLE users ADD CONSTRAINT fail_claim CHECK(balance=0)")
	_, err = s.ClaimMembership(ctx, 1, 2)
	require.Error(t, err)
	require.Equal(t, 40.0, state(1)["upgrades"])
	exec("ALTER TABLE users DROP CONSTRAINT fail_claim")
	var wg sync.WaitGroup
	errs := make([]error, 5)
	for i := range errs {
		wg.Go(func() { _, errs[i] = s.ClaimMembership(ctx, 1, 2) })
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	var balance float64
	require.NoError(t, db.QueryRow("SELECT balance FROM users WHERE id=1").Scan(&balance))
	require.Equal(t, 45.0, balance)
	require.Equal(t, 0.0, state(1)["upgrades"])
	require.Equal(t, 0.0, state(1)["pending"])
	exec(`UPDATE payment_orders SET status='PARTIALLY_REFUNDED',refund_amount=60 WHERE recharge_code='new';`)
	require.Equal(t, 1050.0, state(1)["total"])
	require.Equal(t, -2.5, state(1)["pending"])
	exec(`UPDATE payment_orders SET status='REFUNDED',refund_amount=120 WHERE recharge_code='new';
 INSERT INTO redeem_codes VALUES('admin',1,now(),'admin_balance',100,0,NULL),('invite',1,now(),'affiliate_balance',100,0,NULL),('sub',1,now(),'subscription',5000,30,1);`)
	require.Equal(t, 1100.0, state(1)["total"])
	require.Equal(t, "silver", state(1)["level"])
	require.Equal(t, -5.0, state(1)["pending"])
	exec("INSERT INTO redeem_codes VALUES('card2',1,now(),'balance',100)")
	require.Equal(t, 5.0, state(1)["pending"])
	require.Equal(t, 0.0, state(1)["upgrades"])
	_, err = s.AssignMembership(ctx, 2, "silver", 2)
	require.NoError(t, err)
	exec("INSERT INTO redeem_codes VALUES('adjust2',2,now(),'admin_balance',50)")
	require.Equal(t, 50.0, state(2)["total"])
	require.Equal(t, 0.0, state(2)["pending"])
	exec("INSERT INTO redeem_codes VALUES('paid',2,now(),'balance',50)")
	require.Equal(t, 5.0, state(2)["pending"])
	require.Equal(t, 0.0, state(2)["upgrades"])
	_, err = s.AssignMembership(ctx, 2, "", 2)
	require.NoError(t, err)
	require.Equal(t, "base", state(2)["level"])
	_, err = s.Membership(ctx, 2, true)
	require.NoError(t, err)
}

func TestMembershipBlackGoldDefaults(t *testing.T) {
	db := scopedAdminKeyTestDB(t)
	ctx := t.Context()
	_, err := db.ExecContext(ctx, `CREATE TABLE membership_settings(revision bigint,config jsonb);
	INSERT INTO membership_settings VALUES
	(1,'{"levels":[{"id":"base"},{"id":"diamond","name":"钻石会员","color":"#7551bb","icon":"diamond","rate":0.4,"reward":120,"threshold":75000}]}'),
	(10,'{"levels":[{"id":"diamond","name":"自定义","color":"#7551bb","icon":"diamond"}]}'),
	(20,'{"levels":[{"id":"diamond","name":"钻石会员","color":"#116644","icon":"star"}]}');`)
	require.NoError(t, err)
	migration, err := migrations.FS.ReadFile("293_membership_black_gold.sql")
	require.NoError(t, err)
	for range 2 {
		_, err = db.ExecContext(ctx, string(migration))
		require.NoError(t, err)
	}
	var result string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT jsonb_object_agg(revision,config->'levels') FROM membership_settings`).Scan(&result))
	require.JSONEq(t, `{
	  "2":[{"id":"base"},{"id":"diamond","name":"黑金会员","color":"#b89555","icon":"shield","rate":0.4,"reward":120,"threshold":75000}],
	  "10":[{"id":"diamond","name":"自定义","color":"#7551bb","icon":"diamond"}],
	  "21":[{"id":"diamond","name":"黑金会员","color":"#116644","icon":"star"}]
	}`, result)
}
