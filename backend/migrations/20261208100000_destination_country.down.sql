-- Searches cached without the Vietnam restriction must not outlive it.
DELETE FROM geocode_cache;
ALTER TABLE geocode_cache DROP COLUMN IF EXISTS country_code;
ALTER TABLE destinations
    DROP CONSTRAINT IF EXISTS ck_destinations_google_time_zone_ttl,
    DROP COLUMN IF EXISTS google_time_zone_expires_at,
    DROP COLUMN IF EXISTS google_time_zone_fetched_at,
    DROP COLUMN IF EXISTS google_time_zone,
    DROP COLUMN IF EXISTS time_zone,
    DROP COLUMN IF EXISTS country_code;
