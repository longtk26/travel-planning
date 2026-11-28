-- Epic 5 / E8-S1: accounts are Google accounts only. Replaces the template's username/password table (never used).

DROP TABLE IF EXISTS users;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_sub VARCHAR(255) NOT NULL UNIQUE,   -- Google's stable subject id
    email VARCHAR(320) NOT NULL,
    name VARCHAR(200) NOT NULL DEFAULT '',
    avatar_url TEXT NOT NULL DEFAULT '',
    locale VARCHAR(10) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_login_at TIMESTAMPTZ
);

-- One row per signed-in browser. The token itself lives only in the httpOnly cookie; it rotates, and the previous hash
-- stays valid for a short grace period after a rotation.
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    previous_token_hash CHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    rotated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    user_agent VARCHAR(300) NOT NULL DEFAULT ''
);

CREATE INDEX idx_user_sessions_previous ON user_sessions (previous_token_hash) WHERE previous_token_hash IS NOT NULL;
CREATE INDEX idx_user_sessions_user ON user_sessions (user_id);

ALTER TABLE trips ADD CONSTRAINT fk_trips_owner FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE SET NULL;
