-- Published core settings are immutable. Changes to schedule, budget and
-- publication state are recorded in the same transaction as the current row.
CREATE TABLE IF NOT EXISTS activity_campaigns (
    id BIGSERIAL PRIMARY KEY,
    revision BIGINT NOT NULL DEFAULT 1 CHECK (revision > 0),
    state TEXT NOT NULL DEFAULT 'draft' CHECK (state IN ('draft', 'published', 'paused')),
    group_id BIGINT REFERENCES groups(id),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL CHECK (ends_at > starts_at),
    budget BIGINT NOT NULL CHECK (budget > 0),
    issued BIGINT NOT NULL DEFAULT 0 CHECK (issued BETWEEN 0 AND budget),
    settings JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (state = 'draft' OR group_id IS NOT NULL)
);

CREATE TABLE IF NOT EXISTS activity_revisions (
    campaign_id BIGINT NOT NULL REFERENCES activity_campaigns(id),
    revision BIGINT NOT NULL,
    changed_by BIGINT NOT NULL REFERENCES users(id),
    snapshot JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (campaign_id, revision)
);
