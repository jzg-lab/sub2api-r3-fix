-- Dollar amounts are site credit. The payment ledger includes recharge bonuses.
CREATE TABLE IF NOT EXISTS user_checkin_eligibility (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    recharge NUMERIC NOT NULL,
    last_card_at TIMESTAMPTZ,
    permanent BOOLEAN NOT NULL
);

CREATE TABLE IF NOT EXISTS user_daily_checkins (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day DATE NOT NULL,
    streak INTEGER NOT NULL CHECK (streak > 0),
    reward NUMERIC(20,8) NOT NULL CHECK (reward >= 0),
    PRIMARY KEY (user_id, day)
);

-- NULL means the order does not qualify. Subscription payments refresh the window only.
CREATE OR REPLACE FUNCTION checkin_order_recharge(o payment_orders)
RETURNS NUMERIC LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN o.order_type NOT IN ('balance','subscription') OR o.pay_amount <= 0 OR o.amount <= 0
          OR o.paid_at IS NULL OR o.completed_at IS NULL
          OR o.status NOT IN ('COMPLETED','PARTIALLY_REFUNDED','REFUND_REQUESTED','REFUNDING','REFUND_PENDING','REFUND_FAILED')
          OR (o.status = 'PARTIALLY_REFUNDED' AND o.refund_amount >= o.amount) THEN NULL
        WHEN o.order_type = 'subscription' THEN 0
        ELSE ROUND(GREATEST(o.amount - o.bonus_amount, 0) *
            (CASE WHEN o.status = 'PARTIALLY_REFUNDED' THEN (o.amount - o.refund_amount) / o.amount ELSE 1 END), 8)
    END
$$;

CREATE OR REPLACE FUNCTION checkin_record_recharge(uid BIGINT, delta NUMERIC, card_at TIMESTAMPTZ)
RETURNS VOID LANGUAGE sql AS $$
    INSERT INTO user_checkin_eligibility AS e (user_id, recharge, last_card_at, permanent)
    VALUES (uid, delta, card_at, delta >= 1000)
    ON CONFLICT (user_id) DO UPDATE SET
        recharge = e.recharge + EXCLUDED.recharge,
        last_card_at = GREATEST(e.last_card_at, EXCLUDED.last_card_at),
        permanent = e.permanent OR e.recharge + EXCLUDED.recharge >= 1000
$$;

CREATE OR REPLACE FUNCTION checkin_card_recharge(c redeem_codes)
RETURNS NUMERIC LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE WHEN c.used_by IS NOT NULL AND c.used_at IS NOT NULL THEN
        CASE WHEN c.type = 'balance' AND c.value > 0 THEN c.value
             WHEN c.type = 'subscription' AND c.validity_days >= 0 AND c.group_id IS NOT NULL THEN 0 END
    END
$$;

CREATE OR REPLACE FUNCTION checkin_on_card_used() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE amount NUMERIC;
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.used_at IS NOT NULL THEN RETURN NEW; END IF;
    amount := checkin_card_recharge(NEW);
    IF amount IS NOT NULL AND NOT EXISTS (
        SELECT 1 FROM payment_orders WHERE user_id = NEW.used_by AND recharge_code = NEW.code
    ) THEN
        PERFORM checkin_record_recharge(NEW.used_by, amount, NEW.used_at);
    END IF;
    RETURN NEW;
END
$$;

CREATE OR REPLACE FUNCTION checkin_on_order_change() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE delta NUMERIC := COALESCE(checkin_order_recharge(NEW), 0);
BEGIN
    IF TG_OP = 'UPDATE' THEN delta := delta - COALESCE(checkin_order_recharge(OLD), 0); END IF;
    IF delta <> 0 THEN PERFORM checkin_record_recharge(NEW.user_id, delta, NULL); END IF;
    RETURN NEW;
END
$$;

-- Install and seed in the same migration transaction so no redemption can fall in between.
LOCK TABLE redeem_codes, payment_orders IN SHARE ROW EXCLUSIVE MODE;
DROP TRIGGER IF EXISTS checkin_card_used ON redeem_codes;
CREATE TRIGGER checkin_card_used AFTER INSERT OR UPDATE OF used_at ON redeem_codes
FOR EACH ROW WHEN (NEW.used_at IS NOT NULL) EXECUTE FUNCTION checkin_on_card_used();
DROP TRIGGER IF EXISTS checkin_order_change ON payment_orders;
CREATE TRIGGER checkin_order_change AFTER INSERT OR UPDATE OF status, amount, pay_amount, bonus_amount, refund_amount, completed_at, paid_at ON payment_orders
FOR EACH ROW EXECUTE FUNCTION checkin_on_order_change();

WITH sources AS (
    SELECT c.used_by AS uid, checkin_card_recharge(c) AS amount, c.used_at AS card_at FROM redeem_codes c
    WHERE c.used_at IS NOT NULL AND NOT EXISTS (
        SELECT 1 FROM payment_orders o WHERE o.user_id = c.used_by AND o.recharge_code = c.code
    )
    UNION ALL
    SELECT o.user_id, checkin_order_recharge(o), NULL FROM payment_orders o WHERE o.order_type = 'balance'
)
INSERT INTO user_checkin_eligibility (user_id, recharge, last_card_at, permanent)
SELECT s.uid, SUM(s.amount), MAX(s.card_at), SUM(s.amount) >= 1000
FROM sources s JOIN users u ON u.id = s.uid WHERE s.amount IS NOT NULL GROUP BY s.uid
ON CONFLICT (user_id) DO NOTHING;
