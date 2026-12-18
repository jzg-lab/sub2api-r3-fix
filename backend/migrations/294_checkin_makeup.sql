-- day is the date filled in. makeup_on is the Beijing day whose usage was spent.
ALTER TABLE user_daily_checkins
    ADD COLUMN IF NOT EXISTS makeup_on date CHECK (day BETWEEN makeup_on - 6 AND makeup_on),
    ADD COLUMN IF NOT EXISTS makeup_week_streak integer;

CREATE UNIQUE INDEX IF NOT EXISTS user_daily_checkins_one_makeup
    ON user_daily_checkins (user_id, makeup_on) WHERE makeup_on IS NOT NULL;
