-- Activity settlement is durable even if the asynchronous usage log is delayed.
-- Legacy grants and past usage are intentionally not repriced.
CREATE TABLE IF NOT EXISTS activity_token_charges (
    request_id VARCHAR(255) NOT NULL,
    api_key_id BIGINT NOT NULL,
    campaign_id BIGINT NOT NULL REFERENCES activity_campaigns(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL,
    input_tokens BIGINT NOT NULL CHECK (input_tokens >= 0),
    output_tokens BIGINT NOT NULL CHECK (output_tokens >= 0),
    cache_write BIGINT NOT NULL CHECK (cache_write >= 0),
    cache_read BIGINT NOT NULL CHECK (cache_read >= 0),
    raw BIGINT GENERATED ALWAYS AS (input_tokens + output_tokens + cache_write + cache_read) STORED,
    rates JSONB NOT NULL,
    due BIGINT NOT NULL CHECK (due >= 0),
    debited BIGINT NOT NULL CHECK (debited BETWEEN 0 AND due),
    issue TEXT NOT NULL DEFAULT '' CHECK (issue IN ('', 'missing', 'inconsistent')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (request_id, api_key_id),
    CHECK (issue = '' OR due = 0)
);
CREATE INDEX IF NOT EXISTS idx_activity_token_charges_campaign ON activity_token_charges (campaign_id, user_id);
