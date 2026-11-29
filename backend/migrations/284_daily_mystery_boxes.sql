CREATE TABLE user_daily_mystery_boxes (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day date NOT NULL,
    recharge numeric NOT NULL CHECK (recharge > 0),
    reward numeric(20,8) NOT NULL CHECK (reward BETWEEN recharge * 0.01 AND recharge * 0.02),
    PRIMARY KEY (user_id, day)
);
