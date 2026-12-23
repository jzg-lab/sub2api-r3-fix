-- Personal inbox state only. The site audit log records administrative actions.
CREATE TABLE IF NOT EXISTS call_risk_reviews (
    reviewer_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    signal_key text NOT NULL CHECK (length(signal_key) = 64),
    decision text NOT NULL CHECK (decision IN ('normal','snooze')),
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (reviewer_id,signal_key)
);
CREATE INDEX IF NOT EXISTS idx_call_risk_reviews_expiry ON call_risk_reviews(expires_at);
