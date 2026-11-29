-- Sort immediately before the immutable platform-to-allowance migration. Capture
-- OLD at the actual rewrite, including payments committed while 287 waits for its locks.
ALTER TABLE payment_orders ADD COLUMN legacy_route_group_id bigint REFERENCES groups(id) ON DELETE SET NULL;

CREATE FUNCTION capture_paid_subscription_route() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM groups WHERE id = OLD.subscription_group_id
               AND platform <> 'subscription' AND subscription_type = 'subscription') THEN
        NEW.legacy_route_group_id := OLD.subscription_group_id;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER capture_paid_subscription_route BEFORE UPDATE OF subscription_group_id ON payment_orders
FOR EACH ROW WHEN (OLD.subscription_group_id IS DISTINCT FROM NEW.subscription_group_id
    AND OLD.order_type = 'subscription' AND OLD.paid_at IS NOT NULL AND OLD.completed_at IS NULL)
EXECUTE FUNCTION capture_paid_subscription_route();
