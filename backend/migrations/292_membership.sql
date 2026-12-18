-- Lifetime site credit, kept separate from balance notifications and check-in eligibility.
CREATE TABLE membership_settings (
    singleton BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    revision BIGINT NOT NULL DEFAULT 1,
    config JSONB NOT NULL
);
INSERT INTO membership_settings(config) VALUES ('{
  "description":"","menu":[],
  "levels":[
    {"id":"base","name":"普通会员","color":"#5271bd","icon":"star","threshold":0,"reward":0,"rate":0,"note":""},
    {"id":"bronze","name":"青铜会员","color":"#af734e","icon":"star","threshold":1000,"reward":0,"rate":0,"note":""},
    {"id":"silver","name":"白银会员","color":"#69839a","icon":"shield","threshold":5000,"reward":0,"rate":0,"note":""},
    {"id":"gold","name":"黄金会员","color":"#c49029","icon":"crown","threshold":10000,"reward":0,"rate":0,"note":""},
    {"id":"platinum","name":"铂金会员","color":"#138584","icon":"crown","threshold":50000,"reward":0,"rate":0,"note":""},
    {"id":"diamond","name":"钻石会员","color":"#7551bb","icon":"diamond","threshold":100000,"reward":0,"rate":0,"note":""}
  ]
}');
CREATE TABLE membership_accounts (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    total NUMERIC NOT NULL DEFAULT 0,
    pending NUMERIC NOT NULL DEFAULT 0,
    manual_level TEXT
);
CREATE TABLE membership_events (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    order_id BIGINT,
    level_id TEXT,
    amount NUMERIC NOT NULL,
    bonus NUMERIC NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX membership_history ON membership_events(user_id,id DESC);
CREATE UNIQUE INDEX membership_upgrade_once ON membership_events(user_id,level_id) WHERE kind='upgrade';
CREATE INDEX membership_order_events ON membership_events(order_id) WHERE order_id IS NOT NULL;

-- A manual level controls future top-ups, never the amount of paid principal.
CREATE FUNCTION membership_level(cfg JSONB, total NUMERIC, manual TEXT)
RETURNS JSONB LANGUAGE sql IMMUTABLE AS $$
    SELECT l FROM jsonb_array_elements(cfg->'levels') l
    WHERE l->>'id' = manual OR (l->>'threshold')::numeric <= total
    ORDER BY (l->>'id' = manual) DESC, (l->>'threshold')::numeric DESC LIMIT 1
$$;

CREATE FUNCTION membership_record(uid BIGINT, source TEXT, delta NUMERIC, oid BIGINT DEFAULT NULL)
RETURNS VOID LANGUAGE plpgsql AS $$
DECLARE
    prior NUMERIC;
    assigned TEXT;
    extra NUMERIC := 0;
    original RECORD;
BEGIN
    IF delta = 0 THEN RETURN; END IF;
    -- Lock the user before the membership row, matching claims and admin adjustments.
    PERFORM id FROM users WHERE id=uid FOR NO KEY UPDATE;
    IF NOT FOUND THEN RETURN; END IF;
    INSERT INTO membership_accounts AS a(user_id,total) VALUES(uid,delta)
    ON CONFLICT (user_id) DO UPDATE SET total=a.total+delta
    RETURNING total-delta, manual_level INTO prior, assigned;

    IF oid IS NOT NULL THEN
        SELECT amount,bonus INTO original FROM membership_events
        WHERE order_id=oid AND user_id=uid ORDER BY id LIMIT 1;
    END IF;
    IF oid IS NOT NULL AND FOUND THEN
        -- Refunds and status reversals keep the original award, even if rates changed.
        -- A historical order first seen on refund had no membership bonus.
        SELECT round((sum(amount)+delta)*original.bonus/original.amount,8)-sum(bonus)
        INTO extra FROM membership_events WHERE order_id=oid AND user_id=uid;
    ELSIF delta > 0 THEN
        SELECT round(delta * (membership_level(config,prior,assigned)->>'rate')::numeric/100,8)
        INTO extra FROM membership_settings;
    END IF;
    UPDATE membership_accounts SET pending=pending+extra WHERE user_id=uid;
    INSERT INTO membership_events(user_id,kind,amount,bonus,order_id)
    VALUES(uid,source,delta,extra,oid);
END $$;

CREATE FUNCTION membership_card_used() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP='UPDATE' AND OLD.used_at IS NOT NULL THEN RETURN NEW; END IF;
    IF NEW.type='admin_balance' THEN
        PERFORM membership_record(NEW.used_by,'admin',NEW.value);
    ELSIF NOT EXISTS (SELECT 1 FROM payment_orders WHERE user_id=NEW.used_by AND recharge_code=NEW.code) THEN
        PERFORM membership_record(NEW.used_by,'card',NEW.value);
    END IF;
    RETURN NEW;
END $$;

CREATE FUNCTION membership_order_change() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE delta NUMERIC := COALESCE(checkin_order_recharge(NEW),0);
BEGIN
    IF TG_OP='UPDATE' THEN delta := delta - COALESCE(checkin_order_recharge(OLD),0); END IF;
    IF delta <> 0 THEN
        PERFORM membership_record(NEW.user_id,CASE WHEN delta < 0 THEN 'refund' ELSE 'online' END,delta,NEW.id);
    END IF;
    RETURN NEW;
END $$;

LOCK TABLE redeem_codes, payment_orders IN SHARE ROW EXCLUSIVE MODE;
CREATE TRIGGER membership_card AFTER INSERT OR UPDATE OF used_at ON redeem_codes
FOR EACH ROW WHEN (NEW.used_by IS NOT NULL AND NEW.used_at IS NOT NULL AND NEW.value > 0
    AND NEW.type IN ('balance','admin_balance')) EXECUTE FUNCTION membership_card_used();
CREATE TRIGGER membership_order AFTER INSERT OR UPDATE OF status,amount,pay_amount,bonus_amount,refund_amount,completed_at,paid_at ON payment_orders
FOR EACH ROW EXECUTE FUNCTION membership_order_change();

-- The eligibility ledger preserves previously deleted balance codes and already excludes
-- order bonuses, duplicate payment redemptions, affiliate transfers and subscriptions.
WITH sources AS (
    SELECT user_id,recharge AS value FROM user_checkin_eligibility
    UNION ALL
    SELECT used_by,value FROM redeem_codes WHERE used_at IS NOT NULL AND type='admin_balance' AND value>0
), seeded AS (
    INSERT INTO membership_accounts(user_id,total)
    SELECT u.id,sum(s.value) FROM sources s JOIN users u ON u.id=s.user_id
    GROUP BY u.id HAVING sum(s.value)>0 RETURNING user_id,total
)
INSERT INTO membership_events(user_id,kind,amount) SELECT user_id,'opening',total FROM seeded;

-- Both the displayed amount and the claim use the same entitlement query.
CREATE FUNCTION membership_due(uid BIGINT)
RETURNS TABLE(level_id TEXT, reward NUMERIC) LANGUAGE sql STABLE AS $$
    SELECT l->>'id', (l->>'reward')::numeric
    FROM membership_settings s
    CROSS JOIN LATERAL jsonb_array_elements(s.config->'levels') l
    JOIN membership_accounts a ON a.user_id=uid
    WHERE (l->>'threshold')::numeric <= a.total AND (l->>'reward')::numeric > 0
      AND NOT EXISTS (SELECT 1 FROM membership_events e
          WHERE e.user_id=uid AND e.kind='upgrade' AND e.level_id=l->>'id')
$$;
