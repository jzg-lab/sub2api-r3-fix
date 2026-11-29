-- Capture what the customer ordered. Payment confirmation may arrive after the
-- rewrite; recording the route on an order does not grant the user access.
DO $$
DECLARE
    cutover timestamptz;
    pending_order record;
BEGIN
    SELECT applied_at INTO cutover FROM schema_migrations
    WHERE filename = '287_migrate_platform_subscription_allowances.sql';
    IF NOT FOUND THEN
        DROP TRIGGER capture_paid_subscription_route ON payment_orders;
        CREATE TRIGGER capture_paid_subscription_route BEFORE UPDATE OF subscription_group_id ON payment_orders
        FOR EACH ROW WHEN (OLD.subscription_group_id IS DISTINCT FROM NEW.subscription_group_id
            AND OLD.order_type = 'subscription' AND OLD.completed_at IS NULL)
        EXECUTE FUNCTION capture_paid_subscription_route();
        RETURN;
    END IF;

    -- Older installations may already have rewritten a checkout without
    -- recording its route. Only consider orders predating the allowance.
    LOCK TABLE groups, payment_orders, user_subscriptions, payment_audit_logs IN SHARE ROW EXCLUSIVE MODE;
    FOR pending_order IN
        WITH routes AS (
            SELECT id, name, updated_at, row_number() OVER (ORDER BY id) AS pos, count(*) OVER () AS total
            FROM groups WHERE subscription_type = 'legacy_route' AND created_at <= cutover
        ), allowances AS (
            SELECT id, name, updated_at, row_number() OVER (ORDER BY id) AS pos, count(*) OVER () AS total
            FROM groups WHERE platform = 'subscription' AND created_at = cutover
        )
        SELECT o.id, r.id AS route_id FROM payment_orders o
        JOIN allowances a ON a.id = o.subscription_group_id
        LEFT JOIN routes r ON r.pos = a.pos AND r.total = a.total AND (
            EXISTS (SELECT 1 FROM user_subscriptions s WHERE s.group_id = a.id AND s.legacy_route_group_id = r.id)
            OR (r.updated_at <= cutover AND a.updated_at = cutover AND a.name IN (
                left(r.name, 64) || ' · 额度 #' || r.id, left(r.name, 64) || ' · 额度 #' || a.id)))
        WHERE o.order_type = 'subscription' AND o.legacy_route_group_id IS NULL
          AND o.created_at <= cutover AND (o.completed_at IS NULL OR o.completed_at >= cutover)
    LOOP
        IF pending_order.route_id IS NULL THEN
            RAISE EXCEPTION 'Cannot recover original checkout route for order %; reconcile with the pre-287 backup', pending_order.id;
        END IF;
        UPDATE payment_orders SET legacy_route_group_id = pending_order.route_id WHERE id = pending_order.id;
        UPDATE user_subscriptions s SET legacy_route_group_id = pending_order.route_id
        FROM payment_orders o WHERE o.id = pending_order.id AND s.user_id = o.user_id
          AND s.group_id = o.subscription_group_id AND s.deleted_at IS NULL AND s.legacy_route_group_id IS NULL
          AND ('payment order ' || o.id) = ANY(string_to_array(s.notes, E'\n'));
    END LOOP;
END $$;

-- A checkout can read the old plan before 287 and insert its order after 287.
-- Reject it before invoking the payment provider so retry quotes the current plan.
CREATE FUNCTION reject_retired_checkout_route() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM groups WHERE id = NEW.subscription_group_id AND subscription_type = 'legacy_route') THEN
        RAISE EXCEPTION 'subscription plan changed during checkout; reload and retry';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER reject_retired_checkout_route BEFORE INSERT ON payment_orders
FOR EACH ROW WHEN (NEW.order_type = 'subscription' AND NEW.subscription_group_id IS NOT NULL)
EXECUTE FUNCTION reject_retired_checkout_route();

-- Keep the original deduplication identity on the snapshot that 287 moves.
-- A submission validated before the rewrite can also insert its job just after it.
CREATE FUNCTION keep_batch_quota_identity() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    original_id bigint;
    allowance_id bigint;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        original_id := (OLD.billing_snapshot->>'quota_group_id')::bigint;
        IF original_id IS NULL OR OLD.billing_snapshot->>'subscription_id' IS DISTINCT FROM NEW.billing_snapshot->>'subscription_id'
           OR OLD.billing_snapshot->>'quota_group_id' IS NOT DISTINCT FROM NEW.billing_snapshot->>'quota_group_id' THEN
            RETURN NEW;
        END IF;
        allowance_id := (NEW.billing_snapshot->>'quota_group_id')::bigint;
    ELSE
        original_id := (NEW.billing_snapshot->>'quota_group_id')::bigint;
        IF NOT EXISTS (SELECT 1 FROM groups WHERE id=original_id AND subscription_type='legacy_route') THEN
            RETURN NEW;
        END IF;
        SELECT group_id INTO STRICT allowance_id FROM user_subscriptions
        WHERE id=(NEW.billing_snapshot->>'subscription_id')::bigint AND user_id=NEW.user_id AND legacy_route_group_id=original_id;
    END IF;
    NEW.billing_snapshot := NEW.billing_snapshot || jsonb_build_object(
        'quota_group_id', allowance_id, 'original_quota_group_id', original_id);
    RETURN NEW;
END $$;
CREATE TRIGGER keep_batch_quota_identity BEFORE INSERT OR UPDATE OF billing_snapshot ON batch_image_jobs
FOR EACH ROW WHEN (NEW.billing_snapshot->>'subscription_id' IS NOT NULL)
EXECUTE FUNCTION keep_batch_quota_identity();
