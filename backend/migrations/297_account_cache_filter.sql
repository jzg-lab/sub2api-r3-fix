-- Cache outlier filtering keeps its accounting separate from raw token totals.
ALTER TABLE channel_monitor_v2_metrics_1m
    ADD COLUMN IF NOT EXISTS cache_excluded_input_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_read_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_requests BIGINT NOT NULL DEFAULT 0;

ALTER TABLE channel_monitor_v2_metrics_rollup
    ADD COLUMN IF NOT EXISTS cache_excluded_input_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_read_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_requests BIGINT NOT NULL DEFAULT 0;

ALTER TABLE channel_monitor_v2_user_metrics_1m
    ADD COLUMN IF NOT EXISTS cache_excluded_input_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_read_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_requests BIGINT NOT NULL DEFAULT 0;

ALTER TABLE channel_monitor_v2_user_metrics_rollup
    ADD COLUMN IF NOT EXISTS cache_excluded_input_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_read_tokens BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS cache_excluded_requests BIGINT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS account_cache_filter_states (
    group_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    model TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    low_streak INTEGER NOT NULL DEFAULT 0,
    last_evaluated_minute TIMESTAMPTZ,
    manual_exempt_until TIMESTAMPTZ,
    user_cache_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    peer_median_cache_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    peer_lower_quartile_cache_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    peer_users INTEGER NOT NULL DEFAULT 0,
    sample_requests BIGINT NOT NULL DEFAULT 0,
    sample_input_tokens BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_id, account_id, model, user_id)
);

CREATE INDEX IF NOT EXISTS idx_account_cache_filter_states_updated
    ON account_cache_filter_states (updated_at);

CREATE TABLE IF NOT EXISTS account_cache_filter_periods (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    model TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    excluded_from TIMESTAMPTZ NOT NULL,
    excluded_until TIMESTAMPTZ NOT NULL,
    detected_at TIMESTAMPTZ NOT NULL,
    user_cache_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    peer_median_cache_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    peer_lower_quartile_cache_pct DOUBLE PRECISION NOT NULL DEFAULT 0,
    peer_users INTEGER NOT NULL DEFAULT 0,
    sample_requests BIGINT NOT NULL DEFAULT 0,
    sample_input_tokens BIGINT NOT NULL DEFAULT 0,
    CHECK (excluded_until >= excluded_from)
);

CREATE INDEX IF NOT EXISTS idx_account_cache_filter_periods_scope
    ON account_cache_filter_periods (group_id, account_id, model, user_id, excluded_from, excluded_until);

CREATE INDEX IF NOT EXISTS idx_account_cache_filter_periods_active
    ON account_cache_filter_periods (group_id, excluded_until DESC);

COMMENT ON TABLE account_cache_filter_states IS
    'Short lived detector state for cache outliers; does not contain prompt or response text.';
COMMENT ON TABLE account_cache_filter_periods IS
    'Historical cache-only exclusion intervals, used to recompute monitor cache rates without changing usage totals.';
