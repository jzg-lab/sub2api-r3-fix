-- Keep routing IDs (keys, accounts, usage logs) and subscription IDs (metering,
-- in-flight holds, refunds). Only the allowance side of each reference moves.
ALTER TABLE user_subscriptions ADD COLUMN legacy_route_group_id bigint REFERENCES groups(id) ON DELETE SET NULL;
LOCK TABLE groups, user_subscriptions, subscription_plans, payment_orders, redeem_codes,
    settings, announcements, batch_image_jobs IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE migrated_allowances (route_id bigint PRIMARY KEY, allowance_id bigint UNIQUE NOT NULL) ON COMMIT DROP;
DO $$
DECLARE
    old_group groups%ROWTYPE;
    new_id bigint;
    new_name text;
BEGIN
    FOR old_group IN SELECT * FROM groups WHERE platform <> 'subscription' AND subscription_type = 'subscription' ORDER BY id LOOP
        new_id := nextval(pg_get_serial_sequence('groups', 'id'));
        new_name := left(old_group.name, 64) || ' · 额度 #' || old_group.id;
        WHILE EXISTS (SELECT 1 FROM groups WHERE name = new_name AND deleted_at IS NULL) LOOP
            new_id := nextval(pg_get_serial_sequence('groups', 'id'));
            new_name := left(old_group.name, 64) || ' · 额度 #' || new_id;
        END LOOP;
        INSERT INTO groups (id, name, description, platform, subscription_type, is_exclusive, rate_multiplier,
            status, daily_limit_usd, weekly_limit_usd, monthly_limit_usd, default_validity_days, deleted_at)
        VALUES (new_id, new_name, old_group.description, 'subscription', 'subscription', true, 1,
            old_group.status, old_group.daily_limit_usd, old_group.weekly_limit_usd, old_group.monthly_limit_usd,
            old_group.default_validity_days, old_group.deleted_at);
        INSERT INTO migrated_allowances VALUES (old_group.id, new_id);
    END LOOP;
END $$;

UPDATE user_subscriptions s SET group_id = m.allowance_id, legacy_route_group_id = m.route_id
FROM migrated_allowances m WHERE s.group_id = m.route_id;
UPDATE subscription_plans p SET group_id = m.allowance_id FROM migrated_allowances m WHERE p.group_id = m.route_id;
UPDATE payment_orders o SET subscription_group_id = m.allowance_id FROM migrated_allowances m WHERE o.subscription_group_id = m.route_id;
UPDATE redeem_codes r SET group_id = m.allowance_id FROM migrated_allowances m WHERE r.group_id = m.route_id AND r.type = 'subscription';
UPDATE batch_image_jobs j SET billing_snapshot = jsonb_set(j.billing_snapshot, '{quota_group_id}', to_jsonb(m.allowance_id))
FROM migrated_allowances m WHERE j.billing_snapshot->>'quota_group_id' = m.route_id::text;

-- Registration grants store ordered JSON arrays in a text settings column.
WITH defaults AS (
    SELECT key, value::jsonb AS entries FROM settings
    WHERE (key = 'default_subscriptions' OR key ~ '^auth_source_default_[a-z0-9_]+_subscriptions$')
      AND coalesce(btrim(value), '') NOT IN ('', 'null') AND EXISTS (SELECT 1 FROM migrated_allowances)
), rewritten AS (
    SELECT key, jsonb_agg(CASE WHEN m.route_id IS NULL THEN item ELSE
        jsonb_set(item, '{group_id}', to_jsonb(m.allowance_id)) END ORDER BY ord) AS entries
    FROM defaults CROSS JOIN LATERAL jsonb_array_elements(entries) WITH ORDINALITY AS e(item,ord)
    LEFT JOIN migrated_allowances m ON item->>'group_id' = m.route_id::text
    GROUP BY key HAVING bool_or(m.route_id IS NOT NULL)
)
UPDATE settings s SET value = r.entries::text FROM rewritten r WHERE s.key = r.key;

-- Announcement subscription conditions also follow the allowance.
DO $$
DECLARE
    a record;
    g record;
    c record;
    mapped jsonb;
BEGIN
    IF EXISTS (SELECT 1 FROM migrated_allowances) THEN
        FOR a IN SELECT id, targeting FROM announcements WHERE targeting ? 'any_of' LOOP
            FOR g IN SELECT * FROM jsonb_array_elements(a.targeting->'any_of') WITH ORDINALITY AS e(item,ord) LOOP
                FOR c IN SELECT * FROM jsonb_array_elements(g.item->'all_of') WITH ORDINALITY AS e(item,ord)
                    WHERE item->>'type' = 'subscription' AND jsonb_typeof(item->'group_ids') = 'array' LOOP
                    SELECT jsonb_agg(coalesce(to_jsonb(m.allowance_id), e.id) ORDER BY e.ord) INTO mapped
                    FROM jsonb_array_elements(c.item->'group_ids') WITH ORDINALITY e(id,ord)
                    LEFT JOIN migrated_allowances m ON e.id = to_jsonb(m.route_id)
                    HAVING bool_or(m.route_id IS NOT NULL);
                    IF mapped IS NOT NULL THEN
                        UPDATE announcements SET targeting = jsonb_set(targeting,
                            ARRAY['any_of',(g.ord-1)::text,'all_of',(c.ord-1)::text,'group_ids'],mapped) WHERE id = a.id;
                    END IF;
                END LOOP;
            END LOOP;
        END LOOP;
    END IF;
END $$;

UPDATE groups g SET subscription_type = 'legacy_route', daily_limit_usd = NULL, weekly_limit_usd = NULL, monthly_limit_usd = NULL
FROM migrated_allowances m WHERE g.id = m.route_id;
ALTER TABLE groups ADD CONSTRAINT groups_subscription_requires_allowance
    CHECK (subscription_type <> 'subscription' OR platform = 'subscription');
