DROP INDEX IF EXISTS idx_places_destination_visible;
ALTER TABLE places DROP COLUMN IF EXISTS source;
ALTER TABLE destinations
    DROP COLUMN IF EXISTS places_discovered_at,
    DROP COLUMN IF EXISTS radius_km;
