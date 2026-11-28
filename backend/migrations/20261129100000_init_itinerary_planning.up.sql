-- Epic 2: trips, their itinerary (structured items), version history, curated templates and generation logs.
-- Google content is never stored here: items reference places by id; names, hours and locations are read live.

CREATE TABLE trips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    owner_id UUID,                                  -- Epic 8 accounts; anonymous drafts use the edit token
    edit_token_hash CHAR(64) NOT NULL,              -- hex SHA-256 of the token held in an httpOnly cookie
    start_date DATE NOT NULL,
    days SMALLINT NOT NULL CHECK (days BETWEEN 1 AND 10),
    nights SMALLINT NOT NULL CHECK (nights >= 0 AND nights <= days),
    origin_city VARCHAR(20) NOT NULL CHECK (origin_city IN ('hcm', 'hanoi', 'other')),
    party_size SMALLINT NOT NULL CHECK (party_size BETWEEN 1 AND 30),
    budget_level VARCHAR(20) NOT NULL CHECK (budget_level IN ('budget', 'mid', 'premium')),
    pace VARCHAR(20) NOT NULL CHECK (pace IN ('relaxed', 'balanced', 'packed')),
    interests JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(interests) = 'array'),
    must_visit_place_ids JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(must_visit_place_ids) = 'array'),
    arrive_min SMALLINT NOT NULL CHECK (arrive_min BETWEEN 0 AND 1439),
    depart_min SMALLINT NOT NULL CHECK (depart_min BETWEEN 1 AND 1439),
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'planned', 'ongoing', 'completed')),
    itinerary_version INT NOT NULL DEFAULT 0,
    generated_source VARCHAR(20) CHECK (generated_source IN ('llm', 'template', 'heuristic')),
    notices JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_trips_owner ON trips (owner_id) WHERE owner_id IS NOT NULL;

-- Current itinerary. A day is (trip_id, day_index); its date is start_date + day_index.
CREATE TABLE itinerary_items (
    id UUID PRIMARY KEY,
    trip_id UUID NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    day_index SMALLINT NOT NULL CHECK (day_index >= 0),
    position SMALLINT NOT NULL CHECK (position >= 0),
    type VARCHAR(20) NOT NULL
        CHECK (type IN ('activity', 'meal', 'transport', 'accommodation', 'free_time', 'custom')),
    kind VARCHAR(20) NOT NULL DEFAULT '',
    start_min SMALLINT NOT NULL CHECK (start_min BETWEEN 0 AND 1440),
    end_min SMALLINT NOT NULL CHECK (end_min BETWEEN 0 AND 1440),
    place_id UUID REFERENCES places (id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL DEFAULT '',        -- traveller's text for custom items only
    note_vi TEXT NOT NULL DEFAULT '',
    note_en TEXT NOT NULL DEFAULT '',
    lat DOUBLE PRECISION,                           -- traveller's own pin for custom items
    lng DOUBLE PRECISION,
    cost_min_vnd BIGINT CHECK (cost_min_vnd >= 0), -- per person, overrides the estimate
    cost_max_vnd BIGINT CHECK (cost_max_vnd >= 0),
    locked BOOLEAN NOT NULL DEFAULT false,
    UNIQUE (trip_id, day_index, position)
);

CREATE INDEX idx_itinerary_items_place ON itinerary_items (place_id) WHERE place_id IS NOT NULL;

-- Full copies of the itinerary after each change; the last 20 are kept (undo + history).
CREATE TABLE itinerary_versions (
    trip_id UUID NOT NULL REFERENCES trips (id) ON DELETE CASCADE,
    version INT NOT NULL,
    reason VARCHAR(20) NOT NULL CHECK (reason IN ('generate', 'regenerate_day', 'edit', 'restore')),
    source VARCHAR(20),
    days JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (trip_id, version)
);

-- Curated templates (E2-S2); items reference places by search key and are resolved when seeded.
CREATE TABLE itinerary_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(100) NOT NULL UNIQUE,
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    days SMALLINT NOT NULL CHECK (days BETWEEN 1 AND 10),
    nights SMALLINT NOT NULL CHECK (nights >= 0 AND nights <= days),
    name_vi VARCHAR(200) NOT NULL,
    name_en VARCHAR(200) NOT NULL DEFAULT '',
    description_vi TEXT NOT NULL DEFAULT '',
    description_en TEXT NOT NULL DEFAULT '',
    pace VARCHAR(20) NOT NULL CHECK (pace IN ('relaxed', 'balanced', 'packed')),
    interests JSONB NOT NULL DEFAULT '[]',
    items JSONB NOT NULL DEFAULT '[]',
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    issues JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_itinerary_templates_lookup ON itinerary_templates (destination_id, days, status);

-- One row per generation attempt: quality review and LLM token cost (no personal data is sent or stored).
CREATE TABLE itinerary_generations (
    id BIGSERIAL PRIMARY KEY,
    trip_id UUID REFERENCES trips (id) ON DELETE SET NULL,
    source VARCHAR(20) NOT NULL CHECK (source IN ('llm', 'template', 'heuristic')),
    template_slug VARCHAR(100),
    model VARCHAR(100),
    prompt TEXT,
    response TEXT,
    input_tokens INT NOT NULL DEFAULT 0,
    output_tokens INT NOT NULL DEFAULT 0,
    cost_usd NUMERIC(10, 5) NOT NULL DEFAULT 0,
    duration_ms INT NOT NULL DEFAULT 0,
    repair_rounds SMALLINT NOT NULL DEFAULT 0,
    accepted BOOLEAN NOT NULL DEFAULT false,
    fallback_reason TEXT,
    issues JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_itinerary_generations_created ON itinerary_generations (created_at);
