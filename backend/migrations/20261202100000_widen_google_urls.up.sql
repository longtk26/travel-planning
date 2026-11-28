-- Google returns websites and Maps URLs of any length (e.g. booking-site links with long tracking queries); a
-- VARCHAR(500) made one long URL roll back a destination's whole discovery batch. Google-sourced text has no limit.
ALTER TABLE accommodation_snapshots
    ALTER COLUMN name TYPE TEXT,
    ALTER COLUMN website TYPE TEXT,
    ALTER COLUMN maps_uri TYPE TEXT;

ALTER TABLE transport_provider_snapshots
    ALTER COLUMN name TYPE TEXT,
    ALTER COLUMN website TYPE TEXT,
    ALTER COLUMN maps_uri TYPE TEXT;
