-- Distinguish observed cache reads from sticky-session billing substitutions.
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS force_cache_billing BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN usage_logs.force_cache_billing IS
    'True when input tokens were reclassified as cache reads for sticky-session failover billing.';
