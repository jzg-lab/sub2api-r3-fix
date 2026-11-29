LOCK TABLE groups, payment_orders, user_subscriptions, payment_audit_logs IN SHARE ROW EXCLUSIVE MODE;
DROP TRIGGER capture_paid_subscription_route ON payment_orders;
DROP FUNCTION capture_paid_subscription_route();

-- An installation that already ran 287 may have fulfilled orders in the gap.
-- 287 allocated allowance IDs in ascending original route ID order, under a
-- table lock. Its group inserts and its ledger entry share transaction NOW().
DO $$
DECLARE
    cutover timestamptz;
    order_row record;
BEGIN
    SELECT applied_at INTO STRICT cutover FROM schema_migrations
    WHERE filename = '287_migrate_platform_subscription_allowances.sql';

    FOR order_row IN
        WITH routes AS (
            SELECT id, name, updated_at, row_number() OVER (ORDER BY id) AS pos, count(*) OVER () AS total
            FROM groups WHERE subscription_type = 'legacy_route' AND created_at <= cutover
        ), allowances AS (
            SELECT id, name, updated_at, row_number() OVER (ORDER BY id) AS pos, count(*) OVER () AS total
            FROM groups WHERE platform = 'subscription' AND created_at = cutover
        )
        SELECT o.id, r.id AS route_id
        FROM payment_orders o
        JOIN allowances a ON a.id = o.subscription_group_id
        LEFT JOIN routes r ON r.pos = a.pos AND r.total = a.total AND (
            EXISTS (SELECT 1 FROM user_subscriptions s WHERE s.group_id = a.id AND s.legacy_route_group_id = r.id)
            OR (r.updated_at <= cutover AND a.updated_at = cutover AND a.name IN (
                left(r.name, 64) || ' · 额度 #' || r.id, left(r.name, 64) || ' · 额度 #' || a.id)))
        WHERE o.order_type = 'subscription' AND o.legacy_route_group_id IS NULL
          AND o.paid_at <= cutover AND (o.completed_at IS NULL OR o.completed_at >= cutover)
    LOOP
        IF order_row.route_id IS NULL THEN
            RAISE EXCEPTION 'Cannot recover original route for paid order %; reconcile with the pre-287 backup', order_row.id;
        END IF;
        UPDATE payment_orders SET legacy_route_group_id = order_row.route_id WHERE id = order_row.id;
    END LOOP;
END $$;

-- The assignment audit and the grant commit together. Older workers finishing
-- a payment during a rolling update also write this audit in the same transaction.
CREATE FUNCTION grant_paid_subscription_route() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    paid_order payment_orders%ROWTYPE;
BEGIN
    SELECT * INTO paid_order FROM payment_orders
    WHERE id = NEW.order_id::bigint AND legacy_route_group_id IS NOT NULL;
    IF FOUND THEN
        UPDATE user_subscriptions SET legacy_route_group_id = paid_order.legacy_route_group_id
        WHERE user_id = paid_order.user_id AND group_id = paid_order.subscription_group_id AND deleted_at IS NULL;
        IF NOT FOUND THEN
            RAISE EXCEPTION 'Missing subscription assignment for paid order %', NEW.order_id;
        END IF;
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER grant_paid_subscription_route AFTER INSERT ON payment_audit_logs
FOR EACH ROW WHEN (NEW.action = 'SUBSCRIPTION_ASSIGNED')
EXECUTE FUNCTION grant_paid_subscription_route();

-- Only restore a row actually fulfilled by this order. The normal fulfillment
-- transaction handles paid orders that still have no assignment.
UPDATE user_subscriptions s SET legacy_route_group_id = o.legacy_route_group_id
FROM payment_orders o
WHERE o.legacy_route_group_id IS NOT NULL AND s.legacy_route_group_id IS NULL
  AND s.user_id = o.user_id AND s.group_id = o.subscription_group_id AND s.deleted_at IS NULL
  AND ('payment order ' || o.id) = ANY(string_to_array(s.notes, E'\n'));
