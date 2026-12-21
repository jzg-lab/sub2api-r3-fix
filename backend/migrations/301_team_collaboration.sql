-- Team funding is separate from both personal billing sources. A key always
-- belongs to the membership that created it, including after leave and rejoin.
SET LOCAL lock_timeout = '5s';
CREATE TABLE teams (
    id bigserial PRIMARY KEY,
    name varchar(100) NOT NULL CHECK (btrim(name) <> ''),
    description varchar(1000) NOT NULL DEFAULT '',
    owner_user_id bigint NOT NULL REFERENCES users(id),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','disabled')),
    max_members integer NOT NULL DEFAULT 20 CHECK (max_members BETWEEN 1 AND 10000),
    max_api_keys integer NOT NULL DEFAULT 50 CHECK (max_api_keys BETWEEN 1 AND 10000),
    allow_member_key_creation boolean NOT NULL DEFAULT true,
    balance numeric(20,8) NOT NULL DEFAULT 0,
    frozen_balance numeric(20,8) NOT NULL DEFAULT 0 CHECK (frozen_balance >= 0),
    daily_limit_usd numeric(20,8) CHECK (daily_limit_usd > 0),
    monthly_limit_usd numeric(20,8) CHECK (monthly_limit_usd > 0),
    daily_usage_usd numeric(20,8) NOT NULL DEFAULT 0,
    monthly_usage_usd numeric(20,8) NOT NULL DEFAULT 0,
    usage_day date,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE INDEX teams_owner ON teams(owner_user_id) WHERE deleted_at IS NULL;

CREATE TABLE team_members (
    id bigserial PRIMARY KEY,
    team_id bigint NOT NULL REFERENCES teams(id),
    user_id bigint NOT NULL REFERENCES users(id),
    role text NOT NULL CHECK (role IN ('owner','admin','member')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','removed')),
    quota_limit numeric(20,8) NOT NULL DEFAULT 0 CHECK (quota_limit >= 0),
    frozen_usd numeric(20,8) NOT NULL DEFAULT 0 CHECK (frozen_usd >= 0),
    quota_used numeric(20,8) NOT NULL DEFAULT 0,
    joined_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX team_members_current ON team_members(team_id,user_id) WHERE status <> 'removed';
CREATE UNIQUE INDEX team_single_owner ON team_members(team_id) WHERE role='owner' AND status='active';
CREATE INDEX team_members_user ON team_members(user_id,team_id);
CREATE INDEX team_members_history ON team_members(team_id,id);

CREATE TABLE team_invitations (
    id bigserial PRIMARY KEY,
    team_id bigint NOT NULL REFERENCES teams(id),
    inviter_id bigint NOT NULL REFERENCES team_members(id),
    invitee_user_id bigint REFERENCES users(id),
    token_hash bytea NOT NULL UNIQUE,
    role text NOT NULL CHECK (role IN ('admin','member')),
    max_uses integer NOT NULL CHECK (max_uses BETWEEN 1 AND 10000),
    used_count integer NOT NULL DEFAULT 0 CHECK (used_count BETWEEN 0 AND max_uses),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','revoked','declined')),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX team_invites_team ON team_invitations(team_id,id);
CREATE INDEX team_invites_inbox ON team_invitations(invitee_user_id) WHERE status='pending';
CREATE UNIQUE INDEX team_direct_pending ON team_invitations(team_id,invitee_user_id) WHERE status='pending';

CREATE TABLE team_wallet_ledger (
    id bigserial PRIMARY KEY,
    team_id bigint NOT NULL REFERENCES teams(id),
    actor_user_id bigint NOT NULL REFERENCES users(id),
    action text NOT NULL CHECK (action IN ('deposit','withdraw','admin_adjust','refund')),
    amount numeric(20,8) NOT NULL CHECK (amount <> 0),
    team_balance_after numeric(20,8) NOT NULL,
    ref_id varchar(128) NOT NULL,
    note varchar(500) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(team_id,ref_id)
);
CREATE INDEX team_ledger_history ON team_wallet_ledger(team_id,id);

ALTER TABLE api_keys ADD COLUMN team_member_id bigint REFERENCES team_members(id),
    ADD COLUMN team_concurrency integer NOT NULL DEFAULT 0 CHECK (team_concurrency >= 0),
    DROP CONSTRAINT api_keys_billing_source_check,
    ADD CONSTRAINT api_keys_billing_source_check CHECK (
        (team_member_id IS NULL AND (billing_source IS NULL OR billing_source IN ('balance','subscription')))
        OR (team_member_id IS NOT NULL AND billing_source IS NOT DISTINCT FROM 'team')
    ) NOT VALID;
-- Checked for new writes only. The retired constraint already covered all existing rows.
CREATE TABLE team_requests (
    id bigserial PRIMARY KEY,
    team_id bigint NOT NULL REFERENCES teams(id),
    api_key_id bigint NOT NULL REFERENCES api_keys(id),
    estimate numeric(20,8) NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL
);
CREATE INDEX team_requests_active ON team_requests(team_id,expires_at);
