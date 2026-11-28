-- Epic 3: transport catalog (curated routes, arrival points, local prices, providers) and each trip's choice.
-- Curated data is permanent. Google content about discovered rental providers lives only in
-- transport_provider_snapshots and expires within 30 days (Google Maps Platform terms).

CREATE TABLE destination_transport_profiles (
    destination_id UUID PRIMARY KEY REFERENCES destinations (id) ON DELETE CASCADE,
    warnings JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(warnings) = 'array'),
    rainy_months JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(rainy_months) = 'array'),
    walkable_center BOOLEAN NOT NULL DEFAULT false,
    provider_slugs JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(provider_slugs) = 'array'), -- apps and taxis here
    note_vi TEXT NOT NULL DEFAULT '',
    note_en TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE transport_arrival_points (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    code VARCHAR(60) NOT NULL,
    kind VARCHAR(20) NOT NULL CHECK (kind IN ('airport', 'bus_station', 'train_station', 'drop_off', 'pier')),
    name_vi VARCHAR(200) NOT NULL,
    name_en VARCHAR(200) NOT NULL DEFAULT '',
    lat DOUBLE PRECISION NOT NULL,
    lng DOUBLE PRECISION NOT NULL,
    transfers JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(transfers) = 'array'), -- E3-S5, first = default
    position SMALLINT NOT NULL DEFAULT 0,
    UNIQUE (destination_id, code)
);

CREATE TABLE intercity_routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(120) NOT NULL UNIQUE,
    origin_city VARCHAR(20) NOT NULL CHECK (origin_city IN ('hcm', 'hanoi')),
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    mode VARCHAR(20) NOT NULL CHECK (mode IN ('sleeper_bus', 'limousine', 'flight', 'train', 'ferry', 'combo')),
    title_vi VARCHAR(200) NOT NULL DEFAULT '',
    title_en VARCHAR(200) NOT NULL DEFAULT '',
    duration_min INT NOT NULL CHECK (duration_min > 0),
    departures_out JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(departures_out) = 'array'),   -- minutes of day
    departures_back JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(departures_back) = 'array'),
    price_min_vnd BIGINT NOT NULL CHECK (price_min_vnd >= 0),                                      -- per person, one way
    price_max_vnd BIGINT NOT NULL CHECK (price_max_vnd >= price_min_vnd),
    arrival_point_id UUID REFERENCES transport_arrival_points (id) ON DELETE SET NULL,
    pickup_vi TEXT NOT NULL DEFAULT '',
    pickup_en TEXT NOT NULL DEFAULT '',
    pros JSONB NOT NULL DEFAULT '[]',
    cons JSONB NOT NULL DEFAULT '[]',
    provider_slugs JSONB NOT NULL DEFAULT '[]',
    note_vi TEXT NOT NULL DEFAULT '',
    note_en TEXT NOT NULL DEFAULT '',
    verified_at DATE,                                -- admin's last check; NULL or > 90 days = needs review
    position SMALLINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_intercity_routes_lookup ON intercity_routes (destination_id, origin_city, position);

CREATE TABLE local_transport_options (
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    mode VARCHAR(20) NOT NULL CHECK (mode IN ('ride_hailing', 'taxi', 'motorbike_rental', 'car_with_driver')),
    vehicle VARCHAR(20) NOT NULL CHECK (vehicle IN ('bike', 'motorbike', 'car_4', 'car_7', 'van_16', 'coach_29', 'coach_45')),
    price_unit VARCHAR(10) NOT NULL CHECK (price_unit IN ('per_km', 'per_day')),
    price_min_vnd BIGINT NOT NULL CHECK (price_min_vnd >= 0),
    price_max_vnd BIGINT NOT NULL CHECK (price_max_vnd >= price_min_vnd),
    min_fare_vnd BIGINT NOT NULL DEFAULT 0 CHECK (min_fare_vnd >= 0),
    requirements JSONB NOT NULL DEFAULT '[]',
    note_vi TEXT NOT NULL DEFAULT '',
    note_en TEXT NOT NULL DEFAULT '',
    verified_at DATE,
    PRIMARY KEY (destination_id, mode, vehicle)
);

CREATE TABLE transport_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(100) UNIQUE,                               -- curated providers only
    destination_id UUID REFERENCES destinations (id) ON DELETE CASCADE, -- NULL = nationwide
    source VARCHAR(10) NOT NULL CHECK (source IN ('curated', 'google')),
    type VARCHAR(30) NOT NULL CHECK (type IN ('bus_operator', 'airline', 'train', 'ferry', 'booking_platform',
        'motorbike_rental', 'car_rental', 'car_with_driver', 'taxi', 'ride_hailing')),
    name VARCHAR(200) NOT NULL DEFAULT '',                  -- curated only; Google names live in the snapshot
    phone VARCHAR(40) NOT NULL DEFAULT '',
    zalo VARCHAR(40) NOT NULL DEFAULT '',
    website VARCHAR(500) NOT NULL DEFAULT '',
    booking_url VARCHAR(500) NOT NULL DEFAULT '',
    app_url VARCHAR(500) NOT NULL DEFAULT '',               -- app deep link, "{name}" = drop-off
    ios_store_url VARCHAR(500) NOT NULL DEFAULT '',
    android_store_url VARCHAR(500) NOT NULL DEFAULT '',
    google_place_id VARCHAR(255),                           -- may be stored indefinitely
    delivers_to_hotel BOOLEAN,
    deposit_vi TEXT NOT NULL DEFAULT '',
    deposit_en TEXT NOT NULL DEFAULT '',
    price_min_vnd BIGINT CHECK (price_min_vnd >= 0),
    price_max_vnd BIGINT CHECK (price_max_vnd >= 0),
    price_unit VARCHAR(20) NOT NULL DEFAULT '',
    note_vi TEXT NOT NULL DEFAULT '',
    note_en TEXT NOT NULL DEFAULT '',
    verified BOOLEAN NOT NULL DEFAULT false,
    verified_at DATE,
    hidden BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (source = 'google' OR slug IS NOT NULL),
    CHECK (source = 'curated' OR (google_place_id IS NOT NULL AND destination_id IS NOT NULL))
);

CREATE UNIQUE INDEX uq_transport_providers_google ON transport_providers (destination_id, google_place_id)
    WHERE google_place_id IS NOT NULL;

CREATE TABLE transport_provider_snapshots (
    provider_id UUID PRIMARY KEY REFERENCES transport_providers (id) ON DELETE CASCADE,
    name VARCHAR(300) NOT NULL,
    address TEXT NOT NULL DEFAULT '',
    phone VARCHAR(40) NOT NULL DEFAULT '',
    website VARCHAR(500) NOT NULL DEFAULT '',
    maps_uri VARCHAR(500) NOT NULL DEFAULT '',
    rating NUMERIC(2, 1),
    user_rating_count INT,
    fetched_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (expires_at <= fetched_at + INTERVAL '30 days')
);

CREATE INDEX idx_transport_provider_snapshots_expiry ON transport_provider_snapshots (expires_at);

-- When rental providers were last discovered per destination (re-run before snapshots expire).
CREATE TABLE transport_provider_discoveries (
    destination_id UUID PRIMARY KEY REFERENCES destinations (id) ON DELETE CASCADE,
    discovered_at TIMESTAMPTZ NOT NULL
);

-- The trip's transport choice (E3-S1/S2/S5). Arrive/depart blocks are the transfer + boarding time around the
-- intercity arrival and departure, derived from the choice when it is saved.
ALTER TABLE trips
    ADD COLUMN outbound_route_id UUID REFERENCES intercity_routes (id) ON DELETE SET NULL,
    ADD COLUMN outbound_depart_min SMALLINT CHECK (outbound_depart_min BETWEEN 0 AND 1439),
    ADD COLUMN return_route_id UUID REFERENCES intercity_routes (id) ON DELETE SET NULL,
    ADD COLUMN return_depart_min SMALLINT CHECK (return_depart_min BETWEEN 0 AND 1439),
    ADD COLUMN arrival_transfer VARCHAR(20) NOT NULL DEFAULT '',
    ADD COLUMN local_mode VARCHAR(20) NOT NULL DEFAULT ''
        CHECK (local_mode IN ('', 'ride_hailing', 'taxi', 'motorbike_rental', 'car_with_driver')),
    ADD COLUMN arrive_block_min SMALLINT NOT NULL DEFAULT 30 CHECK (arrive_block_min BETWEEN 15 AND 360),
    ADD COLUMN depart_block_min SMALLINT NOT NULL DEFAULT 30 CHECK (depart_block_min BETWEEN 15 AND 360);
