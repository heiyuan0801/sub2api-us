CREATE TABLE IF NOT EXISTS openmo_shared_groups (
    id TEXT PRIMARY KEY,
    name VARCHAR(60) NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    owner_user_id BIGINT NOT NULL REFERENCES users(id),
    next_seq BIGINT NOT NULL DEFAULT 0 CHECK (next_seq >= 0),
    revision BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    dissolved_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS openmo_groups_owner ON openmo_shared_groups(owner_user_id) WHERE dissolved_at IS NULL;

CREATE TABLE IF NOT EXISTS openmo_shared_group_members (
    group_id TEXT NOT NULL REFERENCES openmo_shared_groups(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id),
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    joined_seq BIGINT NOT NULL DEFAULT 0,
    last_read_seq BIGINT NOT NULL DEFAULT 0 CHECK (last_read_seq >= joined_seq),
    left_at TIMESTAMPTZ,
    removed BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (group_id, user_id)
);
CREATE INDEX IF NOT EXISTS openmo_members_current ON openmo_shared_group_members(user_id, group_id) WHERE left_at IS NULL;

CREATE TABLE IF NOT EXISTS openmo_shared_group_companions (
    id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL,
    owner_user_id BIGINT NOT NULL,
    local_bot_id VARCHAR(128) NOT NULL,
    name VARCHAR(40) NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
    avatar VARCHAR(64) NOT NULL DEFAULT '',
    avatar_color VARCHAR(24) NOT NULL DEFAULT '',
    description VARCHAR(120) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    removed_at TIMESTAMPTZ,
    FOREIGN KEY (group_id, owner_user_id) REFERENCES openmo_shared_group_members(group_id, user_id) ON DELETE CASCADE,
    UNIQUE (group_id, owner_user_id, id)
);
CREATE UNIQUE INDEX IF NOT EXISTS openmo_companions_local ON openmo_shared_group_companions(group_id, owner_user_id, local_bot_id) WHERE removed_at IS NULL;

CREATE TABLE IF NOT EXISTS openmo_shared_group_invites (
    id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL REFERENCES openmo_shared_groups(id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    created_by_user_id BIGINT NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    max_uses INTEGER NOT NULL CHECK (max_uses BETWEEN 1 AND 200),
    use_count INTEGER NOT NULL DEFAULT 0 CHECK (use_count BETWEEN 0 AND max_uses),
    revoked_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS openmo_group_invites_active ON openmo_shared_group_invites(group_id, expires_at) WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS openmo_shared_group_messages (
    id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL,
    seq BIGINT NOT NULL CHECK (seq > 0),
    client_msg_id VARCHAR(128) NOT NULL,
    sender_user_id BIGINT NOT NULL,
    sender_kind TEXT NOT NULL CHECK (sender_kind IN ('human','companion')),
    sender_companion_id TEXT,
    content_text TEXT NOT NULL CHECK (char_length(content_text) BETWEEN 1 AND 8000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((sender_kind = 'companion') = (sender_companion_id IS NOT NULL)),
    FOREIGN KEY (group_id, sender_user_id) REFERENCES openmo_shared_group_members(group_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (group_id, sender_user_id, sender_companion_id) REFERENCES openmo_shared_group_companions(group_id, owner_user_id, id),
    UNIQUE (group_id, seq),
    UNIQUE (group_id, sender_user_id, client_msg_id)
);
