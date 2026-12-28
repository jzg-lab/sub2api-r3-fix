SET LOCAL lock_timeout = '5s';

-- The flag travels with existing user/key snapshots. No lookup on the personal inference path.
ALTER TABLE users ADD COLUMN enterprise boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD CONSTRAINT enterprise_restricted CHECK (NOT enterprise OR (restrict_public_groups AND role='user')) NOT VALID;

CREATE TABLE enterprises (
    user_id bigint PRIMARY KEY REFERENCES users(id),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    bonus_rate numeric(5,2) NOT NULL CHECK (bonus_rate BETWEEN 0 AND 100),
    api_enabled boolean NOT NULL DEFAULT false,
    token_hash bytea UNIQUE CHECK (octet_length(token_hash)=32),
    revision bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (api_enabled OR token_hash IS NULL)
);

CREATE TABLE enterprise_credits (
    id bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES enterprises(user_id),
    order_id bigint,
    kind text NOT NULL,
    amount numeric(20,8) NOT NULL,
    bonus numeric(20,8) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX enterprise_credits_sync ON enterprise_credits(user_id,id);
CREATE INDEX enterprise_credits_order ON enterprise_credits(user_id,order_id) WHERE order_id IS NOT NULL;

-- A compact, client-safe receipt is committed with the debit, independent of usage log retention.
CREATE TABLE enterprise_usage (
    id bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES enterprises(user_id),
    api_key_id bigint NOT NULL,
    group_id bigint NOT NULL,
    model text NOT NULL,
    cost numeric(20,8) NOT NULL,
    detail jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX enterprise_usage_sync ON enterprise_usage(user_id,id);
CREATE INDEX enterprise_usage_period ON enterprise_usage(user_id,created_at);
CREATE INDEX enterprise_usage_external_user ON enterprise_usage(user_id,(detail->>'external_user_id'),id)
    WHERE detail->>'external_user_id' IS NOT NULL;

-- The group editor can also set personal prices. An RPM-only override is still valid.
CREATE FUNCTION guard_personal_grant() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (SELECT enterprise FROM users WHERE id=NEW.user_id FOR SHARE) THEN
        RAISE EXCEPTION 'Enterprise accounts cannot receive personal grants' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER enterprise_group_price BEFORE INSERT OR UPDATE OF rate_multiplier ON user_group_rate_multipliers
FOR EACH ROW WHEN (NEW.rate_multiplier IS NOT NULL) EXECUTE FUNCTION guard_personal_grant();

-- Cover manual and bulk assignments and serialize them with enterprise enrollment.
CREATE TRIGGER enterprise_subscription BEFORE INSERT OR UPDATE OF user_id ON user_subscriptions
FOR EACH ROW EXECUTE FUNCTION guard_personal_grant();
CREATE TRIGGER enterprise_activity BEFORE INSERT OR UPDATE OF user_id ON activity_members
FOR EACH ROW EXECUTE FUNCTION guard_personal_grant();
CREATE TRIGGER enterprise_team BEFORE INSERT OR UPDATE OF user_id ON team_members
FOR EACH ROW EXECUTE FUNCTION guard_personal_grant();

-- Preserve the existing VIP function verbatim, including its treatment of legacy orders.
ALTER FUNCTION membership_record(bigint,text,numeric,bigint) RENAME TO personal_membership_record;
CREATE FUNCTION membership_record(uid bigint, source text, delta numeric, oid bigint DEFAULT NULL)
RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    company boolean;
    rate numeric;
    extra numeric := 0;
BEGIN
    IF delta = 0 THEN RETURN; END IF;
    SELECT enterprise INTO company FROM users WHERE id=uid FOR NO KEY UPDATE;
    IF NOT FOUND THEN RETURN; END IF;
    IF NOT company THEN
        PERFORM personal_membership_record(uid,source,delta,oid);
        RETURN;
    END IF;
    IF oid IS NOT NULL THEN
        -- Online redemption already credits the full order. Only record the bonus component.
        SELECT round(CASE WHEN checkin_order_recharge(o) IS NULL THEN 0
                          WHEN status='PARTIALLY_REFUNDED' THEN bonus_amount*(amount-refund_amount)/amount
                          ELSE bonus_amount END,8)
               - coalesce((SELECT sum(bonus) FROM enterprise_credits WHERE user_id=uid AND order_id=oid),0)
        INTO STRICT extra FROM payment_orders o WHERE id=oid AND user_id=uid;
    ELSIF delta > 0 AND source='card' THEN
        SELECT bonus_rate INTO STRICT rate FROM enterprises WHERE user_id=uid;
        extra := round(delta*rate/100,8);
    END IF;
    INSERT INTO enterprise_credits(user_id,order_id,kind,amount,bonus) VALUES(uid,oid,source,delta,extra);
    IF oid IS NULL AND extra <> 0 THEN
        UPDATE users SET balance=balance+extra,updated_at=now() WHERE id=uid;
    END IF;
END $$;
