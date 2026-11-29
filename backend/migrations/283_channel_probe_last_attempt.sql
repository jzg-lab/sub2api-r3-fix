-- Track scheduling independently of the last conclusive health observation.
ALTER TABLE channel_monitor_v2_idle_probes ADD COLUMN IF NOT EXISTS last_attempt_at TIMESTAMPTZ;
UPDATE channel_monitor_v2_idle_probes SET last_attempt_at = checked_at WHERE last_attempt_at IS NULL;
