-- A replaceable snapshot, never a ban on future requests. Keep these amounts
-- separate from historical monitor facts so recovery needs no fact rebuild.
CREATE TABLE IF NOT EXISTS account_cache_filter_buckets (
    group_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    model TEXT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    bucket_start TIMESTAMPTZ NOT NULL,
    platform TEXT NOT NULL,
    input_tokens BIGINT NOT NULL,
    read_tokens BIGINT NOT NULL,
    requests BIGINT NOT NULL,
    peer_mean DOUBLE PRECISION NOT NULL,
    peer_users INTEGER NOT NULL,
    evaluated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (group_id, account_id, model, user_id, bucket_start)
);
