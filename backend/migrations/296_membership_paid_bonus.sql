-- Admin credits still count toward lifetime tiers. Only paid top-ups earn a bonus.
CREATE OR REPLACE FUNCTION membership_record(uid BIGINT, source TEXT, delta NUMERIC, oid BIGINT DEFAULT NULL)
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
    ELSIF delta > 0 AND source IN ('online','card') THEN
        SELECT round(delta * (membership_level(config,prior,assigned)->>'rate')::numeric/100,8)
        INTO extra FROM membership_settings;
    END IF;
    IF extra <> 0 THEN
        UPDATE membership_accounts SET pending=pending+extra WHERE user_id=uid;
    END IF;
    INSERT INTO membership_events(user_id,kind,amount,bonus,order_id)
    VALUES(uid,source,delta,extra,oid);
END $$;
