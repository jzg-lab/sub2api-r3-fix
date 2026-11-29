CREATE TABLE user_daily_box_cards (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day date NOT NULL,
    amount numeric NOT NULL,
    PRIMARY KEY (user_id, day)
);

CREATE TABLE user_daily_box_claims (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day date NOT NULL,
    box integer NOT NULL CHECK (box BETWEEN 1 AND 10),
    cents integer NOT NULL CHECK (cents BETWEEN 10 AND 20),
    PRIMARY KEY (user_id, day, box)
);

-- Keep redeemed face value even if an administrator later removes the used code.
CREATE FUNCTION record_daily_box_card() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.used_at IS NOT NULL THEN RETURN NEW; END IF;
    IF NEW.used_by IS NOT NULL AND NOT EXISTS (
        SELECT 1 FROM payment_orders WHERE user_id = NEW.used_by AND recharge_code = NEW.code
    ) THEN
        INSERT INTO user_daily_box_cards AS d (user_id, day, amount)
        VALUES (NEW.used_by, (NEW.used_at AT TIME ZONE 'Asia/Shanghai')::date, NEW.value)
        ON CONFLICT (user_id, day) DO UPDATE SET amount = d.amount + EXCLUDED.amount;
    END IF;
    RETURN NEW;
END
$$;

LOCK TABLE redeem_codes IN SHARE ROW EXCLUSIVE MODE;
CREATE TRIGGER daily_box_balance_card AFTER INSERT OR UPDATE OF used_at ON redeem_codes
FOR EACH ROW WHEN (NEW.type = 'balance' AND NEW.value > 0 AND NEW.used_at IS NOT NULL)
EXECUTE FUNCTION record_daily_box_card();

INSERT INTO user_daily_box_cards (user_id, day, amount)
SELECT c.used_by, (c.used_at AT TIME ZONE 'Asia/Shanghai')::date, SUM(c.value)
FROM redeem_codes c JOIN users u ON u.id = c.used_by
WHERE c.used_at >= (date_trunc('day', now() AT TIME ZONE 'Asia/Shanghai') AT TIME ZONE 'Asia/Shanghai')
  AND c.type = 'balance' AND c.value > 0 AND NOT EXISTS (
      SELECT 1 FROM payment_orders o WHERE o.user_id = c.used_by AND o.recharge_code = c.code
  )
GROUP BY 1, 2;
