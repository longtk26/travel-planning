-- Epic 5: group trips, members (signed-in users or guests), the activity feed, and cost notes with their shares.

CREATE TABLE trip_groups (
    trip_id UUID PRIMARY KEY REFERENCES trips (id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    invite_code VARCHAR(32) UNIQUE,                  -- NULL = invite revoked
    invite_expires_at TIMESTAMPTZ,
    edit_permission VARCHAR(10) NOT NULL DEFAULT 'owner' CHECK (edit_permission IN ('owner', 'members')),
    max_members SMALLINT NOT NULL DEFAULT 30 CHECK (max_members BETWEEN 2 AND 100),
    created_by UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE trip_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id UUID NOT NULL REFERENCES trip_groups (trip_id) ON DELETE CASCADE,
    user_id UUID REFERENCES users (id) ON DELETE SET NULL,   -- NULL = guest (or a deleted account: "former member")
    display_name VARCHAR(80) NOT NULL,
    phone VARCHAR(30) NOT NULL DEFAULT '',
    role VARCHAR(10) NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'treasurer', 'member')),
    status VARCHAR(10) NOT NULL DEFAULT 'joined' CHECK (status IN ('joined', 'left')),
    member_code VARCHAR(8) NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    left_at TIMESTAMPTZ,
    claim_user_id UUID REFERENCES users (id) ON DELETE SET NULL, -- a user asking to take over this guest slot
    claimed_at TIMESTAMPTZ,
    UNIQUE (trip_id, member_code)
);

CREATE UNIQUE INDEX uq_trip_members_user ON trip_members (trip_id, user_id) WHERE user_id IS NOT NULL AND status = 'joined';
CREATE UNIQUE INDEX uq_trip_members_owner ON trip_members (trip_id) WHERE role = 'owner' AND status = 'joined';
CREATE UNIQUE INDEX uq_trip_members_treasurer ON trip_members (trip_id) WHERE role = 'treasurer' AND status = 'joined';
CREATE INDEX idx_trip_members_user ON trip_members (user_id) WHERE user_id IS NOT NULL;

CREATE TABLE trip_activities (
    id BIGSERIAL PRIMARY KEY,
    trip_id UUID NOT NULL REFERENCES trip_groups (trip_id) ON DELETE CASCADE,
    actor_name VARCHAR(120) NOT NULL DEFAULT '',
    kind VARCHAR(40) NOT NULL,
    params JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_trip_activities_trip ON trip_activities (trip_id, created_at DESC);

-- E5-S8: what the group really spent. place_id only (the place's Google name is read live); title is the member's text.
CREATE TABLE cost_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id UUID NOT NULL REFERENCES trip_groups (trip_id) ON DELETE CASCADE,
    day_index SMALLINT CHECK (day_index >= 0),
    place_id UUID REFERENCES places (id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL DEFAULT '',
    category VARCHAR(20) NOT NULL CHECK (category IN ('food', 'transport', 'accommodation', 'tickets', 'shopping', 'other')),
    amount_vnd BIGINT NOT NULL CHECK (amount_vnd > 0),
    paid_by_member_id UUID REFERENCES trip_members (id) ON DELETE SET NULL,
    split_mode VARCHAR(10) NOT NULL CHECK (split_mode IN ('equal', 'exact')),
    spent_on DATE NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_by_member_id UUID REFERENCES trip_members (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_cost_notes_trip ON cost_notes (trip_id, spent_on);

CREATE TABLE cost_note_shares (
    note_id UUID NOT NULL REFERENCES cost_notes (id) ON DELETE CASCADE,
    member_id UUID NOT NULL REFERENCES trip_members (id) ON DELETE CASCADE,
    amount_vnd BIGINT NOT NULL CHECK (amount_vnd >= 0),
    PRIMARY KEY (note_id, member_id)
);
