ALTER TABLE api_keys
    ADD COLUMN billing_source varchar CHECK (billing_source IN ('balance', 'subscription'));

UPDATE api_keys AS k
SET billing_source = CASE WHEN EXISTS (
    SELECT 1 FROM groups AS g
    WHERE g.id = k.group_id AND g.subscription_type = 'subscription'
) THEN 'subscription' ELSE 'balance' END
WHERE k.deleted_at IS NULL;

ALTER TABLE groups ADD CONSTRAINT groups_subscription_template_check
    CHECK (platform <> 'subscription' OR (subscription_type = 'subscription' AND is_exclusive));
