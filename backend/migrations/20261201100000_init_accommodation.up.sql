-- Epic 4: curated areas, places to stay found on Google, booking-link clicks, and each trip's stay.
-- Only google_place_id is stored permanently; name, location, phone and rating of a discovered stay live in
-- accommodation_snapshots and expire within 30 days (Google Maps Platform terms). A stay's area is derived from
-- the snapshot's location when read, never stored.

CREATE TABLE accommodation_areas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    code VARCHAR(60) NOT NULL,
    name_vi VARCHAR(200) NOT NULL,
    name_en VARCHAR(200) NOT NULL DEFAULT '',
    description_vi TEXT NOT NULL DEFAULT '',
    description_en TEXT NOT NULL DEFAULT '',
    lat DOUBLE PRECISION NOT NULL,
    lng DOUBLE PRECISION NOT NULL,
    radius_km NUMERIC(4, 1) NOT NULL CHECK (radius_km > 0),
    pros JSONB NOT NULL DEFAULT '[]',
    cons JSONB NOT NULL DEFAULT '[]',
    types JSONB NOT NULL DEFAULT '[]',
    prices JSONB NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(prices) = 'object'), -- tier → {min,max}, double room/night
    position SMALLINT NOT NULL DEFAULT 0,
    UNIQUE (destination_id, code)
);

CREATE TABLE accommodations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    source VARCHAR(10) NOT NULL CHECK (source IN ('curated', 'google')),
    type VARCHAR(20) NOT NULL CHECK (type IN ('hotel', 'homestay', 'villa', 'hostel', 'resort', 'glamping')),
    google_place_id VARCHAR(255),
    name VARCHAR(200) NOT NULL DEFAULT '',           -- curated only
    phone VARCHAR(40) NOT NULL DEFAULT '',           -- curated only
    zalo VARCHAR(40) NOT NULL DEFAULT '',
    website VARCHAR(500) NOT NULL DEFAULT '',
    check_in_min SMALLINT CHECK (check_in_min BETWEEN 0 AND 1439),
    check_out_min SMALLINT CHECK (check_out_min BETWEEN 0 AND 1439),
    price_min_vnd BIGINT CHECK (price_min_vnd >= 0),  -- curated, usual unit per night
    price_max_vnd BIGINT CHECK (price_max_vnd >= price_min_vnd),
    capacity_per_unit SMALLINT CHECK (capacity_per_unit > 0),
    whole_unit BOOLEAN NOT NULL DEFAULT false,
    amenities JSONB NOT NULL DEFAULT '[]',
    editorial_boost SMALLINT NOT NULL DEFAULT 0 CHECK (editorial_boost BETWEEN -2 AND 2),
    hidden BOOLEAN NOT NULL DEFAULT false,
    verified_at DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (source = 'google' OR name <> ''),
    CHECK (source = 'curated' OR google_place_id IS NOT NULL)
);

CREATE UNIQUE INDEX uq_accommodations_google ON accommodations (destination_id, google_place_id)
    WHERE google_place_id IS NOT NULL;

CREATE TABLE accommodation_snapshots (
    accommodation_id UUID PRIMARY KEY REFERENCES accommodations (id) ON DELETE CASCADE,
    name VARCHAR(300) NOT NULL,
    address TEXT NOT NULL DEFAULT '',
    phone VARCHAR(40) NOT NULL DEFAULT '',
    website VARCHAR(500) NOT NULL DEFAULT '',
    maps_uri VARCHAR(500) NOT NULL DEFAULT '',
    lat DOUBLE PRECISION,
    lng DOUBLE PRECISION,
    rating NUMERIC(2, 1),
    user_rating_count INT,
    price_level VARCHAR(40),
    primary_type VARCHAR(60) NOT NULL DEFAULT '',
    fetched_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (expires_at <= fetched_at + INTERVAL '30 days')
);

CREATE INDEX idx_accommodation_snapshots_expiry ON accommodation_snapshots (expires_at);

CREATE TABLE accommodation_discoveries (
    destination_id UUID PRIMARY KEY REFERENCES destinations (id) ON DELETE CASCADE,
    discovered_at TIMESTAMPTZ NOT NULL
);

-- Booking-link clicks (E4-S4); no personal data, only which channel and (optionally) which trip.
CREATE TABLE accommodation_clicks (
    id BIGSERIAL PRIMARY KEY,
    accommodation_id UUID NOT NULL REFERENCES accommodations (id) ON DELETE CASCADE,
    channel VARCHAR(20) NOT NULL CHECK (channel IN ('agoda', 'booking', 'traveloka')),
    trip_id UUID REFERENCES trips (id) ON DELETE SET NULL,
    affiliate BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_accommodation_clicks_created ON accommodation_clicks (created_at);

ALTER TABLE trips
    ADD COLUMN stay_accommodation_id UUID REFERENCES accommodations (id) ON DELETE SET NULL,
    ADD COLUMN stay_room_option VARCHAR(20) NOT NULL DEFAULT '',
    ADD COLUMN stay_booked BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN stay_actual_total_vnd BIGINT CHECK (stay_actual_total_vnd >= 0);
