DROP TABLE IF EXISTS geocode_cache;
DROP TABLE IF EXISTS destination_requests;
DROP INDEX IF EXISTS idx_destinations_origin;
ALTER TABLE destinations DROP COLUMN IF EXISTS origin;
