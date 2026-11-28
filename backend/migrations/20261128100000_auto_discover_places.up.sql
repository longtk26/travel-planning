-- Destinations are a short curated list (name, province, center, radius); places are discovered from Google.
ALTER TABLE destinations
    ADD COLUMN radius_km DOUBLE PRECISION NOT NULL DEFAULT 12 CHECK (radius_km > 0 AND radius_km <= 60),
    ADD COLUMN places_discovered_at TIMESTAMPTZ;

-- curated: from a CSV (editorial fields are ours, never overwritten by discovery)
-- google:  found by discovery (name/address are Google content, refreshed on every discovery run)
ALTER TABLE places
    ADD COLUMN source VARCHAR(20) NOT NULL DEFAULT 'curated' CHECK (source IN ('curated', 'google'));

CREATE INDEX idx_places_destination_visible ON places (destination_id) WHERE hidden = false;
