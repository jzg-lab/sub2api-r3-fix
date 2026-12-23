-- Registration evidence is scoped to the campaign. Ordinary registration,
-- affiliate attribution and wallet balances have independent lifecycles.
ALTER TABLE activity_campaigns ADD COLUMN IF NOT EXISTS reserved BIGINT NOT NULL DEFAULT 0
    CHECK (reserved >= 0 AND reserved <= budget - issued);

CREATE TABLE IF NOT EXISTS activity_members (
    campaign_id BIGINT NOT NULL REFERENCES activity_campaigns(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    inviter_id BIGINT REFERENCES users(id),
    invite_code TEXT NOT NULL DEFAULT upper(substr(replace(gen_random_uuid()::text,'-',''),1,12)),
    newcomer_applied BOOLEAN NOT NULL DEFAULT false,
    state TEXT NOT NULL CHECK (state IN ('pending','review','approved','rejected')),
    risk TEXT NOT NULL DEFAULT '',
    method TEXT NOT NULL DEFAULT '',
    ip_tag TEXT NOT NULL DEFAULT '',
    device_tag TEXT NOT NULL DEFAULT '',
    email_tag TEXT NOT NULL DEFAULT '',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    applied_at TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    ordinal INTEGER CHECK (ordinal > 0),
    PRIMARY KEY (campaign_id,user_id),
    UNIQUE (campaign_id,invite_code),
    FOREIGN KEY (campaign_id,inviter_id) REFERENCES activity_members(campaign_id,user_id),
    CHECK (user_id <> inviter_id),
    CHECK (NOT newcomer_applied OR inviter_id IS NOT NULL),
    CHECK ((state = 'approved') = (verified_at IS NOT NULL)),
    CHECK ((state = 'approved' AND newcomer_applied) = (ordinal IS NOT NULL)),
    UNIQUE (campaign_id,inviter_id,ordinal)
);
CREATE INDEX IF NOT EXISTS idx_activity_members_review ON activity_members(campaign_id,state,joined_at);
CREATE INDEX IF NOT EXISTS idx_activity_members_user ON activity_members(user_id,campaign_id);
CREATE INDEX IF NOT EXISTS idx_activity_members_network ON activity_members(campaign_id,ip_tag);
CREATE INDEX IF NOT EXISTS idx_activity_members_device ON activity_members(campaign_id,device_tag);
CREATE UNIQUE INDEX IF NOT EXISTS uq_activity_member_inbox ON activity_members(campaign_id,email_tag) WHERE email_tag <> '';

-- One lot for each side of a successful invitation. The inviter can unlock
-- later. Only a granted lot has a running expiration clock.
CREATE TABLE IF NOT EXISTS activity_grants (
    id BIGSERIAL PRIMARY KEY,
    campaign_id BIGINT NOT NULL,
    newcomer_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('newcomer','inviter')),
    tokens BIGINT NOT NULL CHECK (tokens > 0),
    hours INTEGER NOT NULL CHECK (hours > 0),
    used BIGINT NOT NULL DEFAULT 0 CHECK (used >= 0 AND used <= tokens),
    held BIGINT NOT NULL DEFAULT 0 CHECK (held >= 0 AND held <= tokens - used),
    state TEXT NOT NULL CHECK (state IN ('waiting','active','frozen','revoked','lapsed')),
    granted_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (campaign_id,user_id) REFERENCES activity_members(campaign_id,user_id),
    FOREIGN KEY (campaign_id,newcomer_id) REFERENCES activity_members(campaign_id,user_id),
    CHECK ((kind='newcomer') = (user_id=newcomer_id)),
    CHECK ((granted_at IS NULL) = (expires_at IS NULL)),
    CHECK (state='revoked' OR ((state IN ('waiting','lapsed')) = (granted_at IS NULL))),
    CHECK (expires_at IS NULL OR expires_at > granted_at),
    UNIQUE (campaign_id,newcomer_id,kind)
);
CREATE INDEX IF NOT EXISTS idx_activity_grants_user ON activity_grants(campaign_id,user_id,state,expires_at,id);
CREATE INDEX IF NOT EXISTS idx_activity_grants_waiting ON activity_grants(campaign_id,user_id) WHERE state='waiting';

CREATE TABLE IF NOT EXISTS activity_reviews (
    id BIGSERIAL PRIMARY KEY,
    campaign_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    grant_id BIGINT REFERENCES activity_grants(id),
    reviewer_id BIGINT NOT NULL REFERENCES users(id),
    decision TEXT NOT NULL CHECK (decision IN ('approve','reject','freeze','unfreeze','revoke')),
    reason TEXT NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 500),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (campaign_id,user_id) REFERENCES activity_members(campaign_id,user_id)
);
CREATE INDEX IF NOT EXISTS idx_activity_reviews_campaign ON activity_reviews(campaign_id,id DESC);
