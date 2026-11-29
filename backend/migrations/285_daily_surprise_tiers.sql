ALTER TABLE user_daily_mystery_boxes
    DROP CONSTRAINT user_daily_mystery_boxes_check,
    ADD COLUMN tier text CHECK (tier IN ('daily', 'double', 'rare', 'hidden')),
    ADD CHECK (reward BETWEEN recharge * 0.01 AND recharge * 0.10);
