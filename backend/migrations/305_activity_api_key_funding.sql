-- Activity rewards fund an existing API key and exactly one standard group.
-- Existing keys keep their original source, route and expiry.
ALTER TABLE activity_campaigns ADD CONSTRAINT activity_campaign_group UNIQUE (id,group_id);
ALTER TABLE api_keys
    ADD COLUMN activity_campaign_id bigint,
    ADD CONSTRAINT api_keys_activity_group_fk FOREIGN KEY (activity_campaign_id,group_id)
        REFERENCES activity_campaigns(id,group_id) NOT VALID,
    ADD CONSTRAINT api_keys_activity_member_fk FOREIGN KEY (activity_campaign_id,user_id)
        REFERENCES activity_members(campaign_id,user_id) NOT VALID,
    DROP CONSTRAINT api_keys_billing_source_check,
    ADD CONSTRAINT api_keys_billing_source_check CHECK (
        (activity_campaign_id IS NULL AND team_member_id IS NULL
            AND (billing_source IS NULL OR billing_source IN ('balance','subscription')))
        OR (activity_campaign_id IS NULL AND team_member_id IS NOT NULL AND billing_source IS NOT DISTINCT FROM 'team')
        OR (activity_campaign_id IS NOT NULL AND team_member_id IS NULL AND billing_source IS NOT DISTINCT FROM 'activity'
            AND group_id IS NOT NULL AND route_group_ids IS NULL AND billing_subscription_id IS NULL)
    ) NOT VALID;
CREATE INDEX idx_api_keys_activity_user ON api_keys(activity_campaign_id,user_id) WHERE activity_campaign_id IS NOT NULL;
