-- Destinations on request: a traveller looks a place up (Google Geocoding), and if it is not in our notebook the app
-- prepares it in the background (place discovery only: no curated stays, transport, templates or photo).

ALTER TABLE destinations
    ADD COLUMN origin VARCHAR(12) NOT NULL DEFAULT 'curated' CHECK (origin IN ('curated', 'requested'));

CREATE INDEX idx_destinations_origin ON destinations (origin, status);

-- One row per requested destination. Its coordinates and bounds (in destinations) come from Google Geocoding, which is
-- Google content: kept at most 30 days, refreshed by place_id before geo_expires_at.
CREATE TABLE destination_requests (
    destination_id UUID PRIMARY KEY REFERENCES destinations (id) ON DELETE CASCADE,
    google_place_id VARCHAR(255) NOT NULL UNIQUE,
    prep_state VARCHAR(10) NOT NULL DEFAULT 'queued' CHECK (prep_state IN ('queued', 'running', 'ready', 'failed')),
    prep_error VARCHAR(40) NOT NULL DEFAULT '',
    prep_started_at TIMESTAMPTZ,
    geo_fetched_at TIMESTAMPTZ NOT NULL,
    geo_expires_at TIMESTAMPTZ NOT NULL,
    requested_by UUID REFERENCES users (id) ON DELETE SET NULL,
    last_viewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT ck_destination_requests_geo_ttl CHECK (geo_expires_at <= geo_fetched_at + INTERVAL '30 days')
);

CREATE INDEX idx_destination_requests_work ON destination_requests (prep_state, prep_started_at);
CREATE INDEX idx_destination_requests_geo ON destination_requests (geo_expires_at);
CREATE INDEX idx_destination_requests_user ON destination_requests (requested_by, created_at);

-- Geocoding results by normalised query, so the same search does not call Google twice (≤ 30 days, Google content).
CREATE TABLE geocode_cache (
    query_key VARCHAR(200) PRIMARY KEY,
    found BOOLEAN NOT NULL,
    google_place_id VARCHAR(255) NOT NULL DEFAULT '',
    name VARCHAR(200) NOT NULL DEFAULT '',
    province VARCHAR(200) NOT NULL DEFAULT '',
    types JSONB NOT NULL DEFAULT '[]',
    lat DOUBLE PRECISION NOT NULL DEFAULT 0,
    lng DOUBLE PRECISION NOT NULL DEFAULT 0,
    low_lat DOUBLE PRECISION NOT NULL DEFAULT 0,
    low_lng DOUBLE PRECISION NOT NULL DEFAULT 0,
    high_lat DOUBLE PRECISION NOT NULL DEFAULT 0,
    high_lng DOUBLE PRECISION NOT NULL DEFAULT 0,
    fetched_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT ck_geocode_cache_ttl CHECK (expires_at <= fetched_at + INTERVAL '30 days')
);

CREATE INDEX idx_geocode_cache_place ON geocode_cache (google_place_id) WHERE found;
CREATE INDEX idx_geocode_cache_expires ON geocode_cache (expires_at);
