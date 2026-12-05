-- 270_team_workspaces.sql
-- Lightweight Team Workspaces: shared owner balance pool, per-member caps, invites, and team API key attribution.
CREATE TABLE IF NOT EXISTS teams (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    owner_user_id BIGINT NOT NULL,
    monthly_budget DECIMAL(20, 2) NOT NULL DEFAULT 0.00,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_teams_owner_user_id ON teams (owner_user_id);
CREATE INDEX IF NOT EXISTS idx_teams_status ON teams (status);

CREATE TABLE IF NOT EXISTS team_members (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'member',
    budget_limit DECIMAL(20, 2) NOT NULL DEFAULT 0.00,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_team_members_team_user UNIQUE (team_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_team_members_team_id ON team_members (team_id);
CREATE INDEX IF NOT EXISTS idx_team_members_user_id ON team_members (user_id);

CREATE TABLE IF NOT EXISTS team_invites (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL,
    inviter_user_id BIGINT NOT NULL,
    email VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'member',
    budget_limit DECIMAL(20, 2) NOT NULL DEFAULT 0.00,
    token VARCHAR(64) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_team_invites_team_id ON team_invites (team_id);
CREATE INDEX IF NOT EXISTS idx_team_invites_email ON team_invites (email);
CREATE INDEX IF NOT EXISTS idx_team_invites_status ON team_invites (status);

ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS team_id BIGINT;
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS member_user_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_api_keys_team_member ON api_keys (team_id, member_user_id);
