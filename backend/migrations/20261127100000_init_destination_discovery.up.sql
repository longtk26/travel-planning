CREATE TABLE destinations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(100) NOT NULL UNIQUE,
    slug_en VARCHAR(100) NOT NULL UNIQUE,
    name_vi VARCHAR(200) NOT NULL,
    name_en VARCHAR(200) NOT NULL DEFAULT '',
    tagline_vi TEXT NOT NULL DEFAULT '',
    tagline_en TEXT NOT NULL DEFAULT '',
    intro_vi TEXT NOT NULL DEFAULT '',
    intro_en TEXT NOT NULL DEFAULT '',
    province VARCHAR(100) NOT NULL DEFAULT '',
    center_lat DOUBLE PRECISION NOT NULL,
    center_lng DOUBLE PRECISION NOT NULL,
    bounds_low_lat DOUBLE PRECISION NOT NULL,
    bounds_low_lng DOUBLE PRECISION NOT NULL,
    bounds_high_lat DOUBLE PRECISION NOT NULL,
    bounds_high_lng DOUBLE PRECISION NOT NULL,
    hero_image_url TEXT NOT NULL DEFAULT '',
    best_months JSONB NOT NULL DEFAULT '[]',
    typical_weather JSONB NOT NULL DEFAULT '[]',
    top_areas JSONB NOT NULL DEFAULT '[]',
    budget_per_day_min_vnd BIGINT NOT NULL DEFAULT 0,
    budget_per_day_max_vnd BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'coming_soon', 'published')),
    search_key TEXT NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE places (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    -- Google ToS: place_id may be stored indefinitely.
    google_place_id VARCHAR(255) UNIQUE,
    name VARCHAR(255) NOT NULL,
    search_key TEXT NOT NULL,
    category VARCHAR(20) NOT NULL
        CHECK (category IN ('attraction', 'food', 'cafe', 'viewpoint', 'market', 'nightlife', 'nature')),
    tags JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(tags) = 'array'),
    suggested_duration_min INT CHECK (suggested_duration_min > 0),
    best_time_of_day VARCHAR(20) CHECK (best_time_of_day IN ('morning', 'afternoon', 'evening', 'night', 'any')),
    ticket_price_vnd BIGINT CHECK (ticket_price_vnd >= 0),
    avg_spend_vnd BIGINT CHECK (avg_spend_vnd >= 0),
    area VARCHAR(100),
    address TEXT,
    editorial_note_vi TEXT,
    editorial_note_en TEXT,
    editorial_boost SMALLINT NOT NULL DEFAULT 0 CHECK (editorial_boost BETWEEN -2 AND 2),
    hidden BOOLEAN NOT NULL DEFAULT false,
    needs_review BOOLEAN NOT NULL DEFAULT false,
    review_reason TEXT,
    -- Ranking (E1-S5): final score and its breakdown.
    score DOUBLE PRECISION,
    weighted_rating DOUBLE PRECISION,
    score_rating DOUBLE PRECISION,
    score_review_count INT,
    score_mean_rating DOUBLE PRECISION,
    score_confidence DOUBLE PRECISION,
    eligible BOOLEAN NOT NULL DEFAULT false,
    score_computed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_places_destination_rank ON places (destination_id, hidden, score DESC NULLS LAST);
CREATE INDEX idx_places_destination_search_key ON places (destination_id, search_key);
CREATE INDEX idx_places_tags ON places USING GIN (tags);

-- Google content: cached at most 30 days (Google Maps Platform terms), then refreshed or deleted.
CREATE TABLE place_google_snapshots (
    place_id UUID PRIMARY KEY REFERENCES places (id) ON DELETE CASCADE,
    rating DOUBLE PRECISION,
    user_rating_count INT,
    price_level VARCHAR(40),
    business_status VARCHAR(40),
    opening_hours JSONB,
    lat DOUBLE PRECISION,
    lng DOUBLE PRECISION,
    photos JSONB NOT NULL DEFAULT '[]',
    fetched_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (expires_at <= fetched_at + INTERVAL '30 days')
);

CREATE INDEX idx_place_google_snapshots_expires_at ON place_google_snapshots (expires_at);

-- Opening hours as minute-of-week intervals (Asia/Ho_Chi_Minh) for the "open now" filter.
CREATE TABLE place_opening_periods (
    id BIGSERIAL PRIMARY KEY,
    place_id UUID NOT NULL REFERENCES place_google_snapshots (place_id) ON DELETE CASCADE,
    open_minute INT NOT NULL CHECK (open_minute >= 0 AND open_minute < 10080),
    close_minute INT NOT NULL CHECK (close_minute > open_minute AND close_minute <= 10080)
);

CREATE INDEX idx_place_opening_periods_lookup ON place_opening_periods (place_id, open_minute, close_minute);

CREATE TABLE google_api_usage (
    usage_date DATE NOT NULL,
    sku VARCHAR(60) NOT NULL,
    calls INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (usage_date, sku)
);
