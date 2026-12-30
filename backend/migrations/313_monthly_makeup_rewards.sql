-- Previous rules allowed crossing a month boundary. Preserve those claims.
ALTER TABLE user_daily_checkins
    DROP CONSTRAINT user_daily_checkins_check,
    ADD CONSTRAINT checkin_makeup_current_month CHECK (
        day BETWEEN date_trunc('month', makeup_on::timestamp)::date AND makeup_on
    ) NOT VALID,
    ADD COLUMN credited_at timestamptz;

-- Leave historical times and draw rates unknown instead of stamping the migration time.
ALTER TABLE user_daily_checkins ALTER COLUMN credited_at SET DEFAULT clock_timestamp();
ALTER TABLE user_daily_mystery_boxes
    ADD COLUMN credited_at timestamptz,
    ADD COLUMN rate_bps integer CHECK (rate_bps BETWEEN 100 AND 1000);
ALTER TABLE user_daily_mystery_boxes ALTER COLUMN credited_at SET DEFAULT clock_timestamp();
