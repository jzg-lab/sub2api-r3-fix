-- Seek each account/model and read just the newest N requests for that line.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_cache_filter_line_window
ON usage_logs (group_id, account_id,
    (COALESCE(NULLIF(TRIM(requested_model), ''), NULLIF(TRIM(model), ''), 'unknown')),
    created_at DESC, id DESC)
WHERE group_id IS NOT NULL AND account_id > 0 AND user_id > 0 AND actual_cost > 0
    AND COALESCE(request_type,0) NOT IN (4,6) AND NOT force_cache_billing;
