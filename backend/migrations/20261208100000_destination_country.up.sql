-- Destinations outside Vietnam (E1-S12): the country decides the search region and whether prices (VND) apply, and the
-- time zone makes "open now" local. Existing destinations are all Vietnamese.

ALTER TABLE destinations
    -- ISO 3166-1 alpha-2; '' when Google gives no country (open sea, disputed islands).
    ADD COLUMN country_code VARCHAR(2) NOT NULL DEFAULT 'VN' CHECK (country_code ~ '^([A-Z]{2})?$'),
    -- Our own lookup (IANA zone.tab, by country and position): kept permanently.
    ADD COLUMN time_zone VARCHAR(64) NOT NULL DEFAULT 'Asia/Ho_Chi_Minh',
    -- Google's answer, more exact in countries with several zones. Google content: kept at most 30 days.
    ADD COLUMN google_time_zone VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN google_time_zone_fetched_at TIMESTAMPTZ,
    ADD COLUMN google_time_zone_expires_at TIMESTAMPTZ,
    ADD CONSTRAINT ck_destinations_google_time_zone_ttl CHECK (
        google_time_zone = '' OR (google_time_zone_fetched_at IS NOT NULL AND google_time_zone_expires_at IS NOT NULL
            AND google_time_zone_expires_at <= google_time_zone_fetched_at + INTERVAL '30 days'));

ALTER TABLE geocode_cache
    ADD COLUMN country_code VARCHAR(2) NOT NULL DEFAULT '' CHECK (country_code ~ '^([A-Z]{2})?$');

-- Cached searches were restricted to Vietnam: "Bangkok" may be remembered as not found, and none has a country.
DELETE FROM geocode_cache;
