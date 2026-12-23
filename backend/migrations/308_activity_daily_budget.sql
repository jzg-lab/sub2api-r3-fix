-- A commitment is counted exactly once on its application day, even when
-- approval, release or the inviter's unlock takes place on a later day.
CREATE TABLE IF NOT EXISTS activity_daily_budgets (
    campaign_id bigint NOT NULL REFERENCES activity_campaigns(id) ON DELETE CASCADE,
    day date NOT NULL,
    committed bigint NOT NULL CHECK (committed > 0),
    PRIMARY KEY (campaign_id, day)
);
