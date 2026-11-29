-- Empty by default. Configuration, schedule and the last two observations belong to one group.
CREATE TABLE IF NOT EXISTS channel_monitor_v2_idle_probes (
    group_id BIGINT PRIMARY KEY REFERENCES groups(id) ON DELETE CASCADE,
    key_id BIGINT NOT NULL REFERENCES api_keys(id) ON DELETE CASCADE,
    platform TEXT NOT NULL,
    model VARCHAR(200) NOT NULL,
    next_check_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    lease UUID,
    checked_at TIMESTAMPTZ,
    outcome TEXT CHECK (outcome IN ('success', 'failure', 'unknown')),
    previous_failure_at TIMESTAMPTZ
);
