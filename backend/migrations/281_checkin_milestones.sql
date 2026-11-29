-- Preserve which milestone bonuses were included in the day's credit.
ALTER TABLE user_daily_checkins
    ADD COLUMN IF NOT EXISTS milestone_days integer[] NOT NULL DEFAULT '{}';
