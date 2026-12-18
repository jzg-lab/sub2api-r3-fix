-- Keep previously credited draws exactly as paid. Enforce the new cap on new draws.
ALTER TABLE user_daily_mystery_boxes
    DROP CONSTRAINT user_daily_mystery_boxes_check,
    ADD CONSTRAINT daily_mystery_box_capped_reward CHECK (
        reward BETWEEN LEAST(recharge * 0.01, 5000) AND LEAST(recharge * 0.10, 5000)
    ) NOT VALID;
