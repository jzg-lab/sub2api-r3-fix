-- A manual reset can start a new allowance at the same calendar midnight.
ALTER TABLE user_subscriptions ADD COLUMN daily_reset_generation bigint NOT NULL DEFAULT 0;
ALTER TABLE batch_image_jobs ADD COLUMN held_daily_generation bigint NOT NULL DEFAULT 0;

CREATE FUNCTION advance_subscription_daily_generation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.daily_reset_generation := OLD.daily_reset_generation + 1;
    RETURN NEW;
END $$;
CREATE TRIGGER advance_subscription_daily_generation BEFORE UPDATE OF daily_window_start ON user_subscriptions
FOR EACH ROW WHEN (NEW.daily_usage_usd = 0)
EXECUTE FUNCTION advance_subscription_daily_generation();

-- Reservation already holds the subscription row lock. This also covers older
-- workers reserving during a rolling update without changing their job snapshots.
CREATE FUNCTION remember_held_daily_generation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    SELECT daily_reset_generation INTO STRICT NEW.held_daily_generation FROM user_subscriptions
    WHERE id = (NEW.billing_snapshot->>'subscription_id')::bigint;
    RETURN NEW;
END $$;
CREATE TRIGGER remember_held_daily_generation BEFORE UPDATE OF billing_hold_state ON batch_image_jobs
FOR EACH ROW WHEN (NEW.billing_hold_state = 'held' AND OLD.billing_hold_state IS DISTINCT FROM NEW.billing_hold_state
    AND NEW.billing_snapshot->>'subscription_id' IS NOT NULL)
EXECUTE FUNCTION remember_held_daily_generation();
