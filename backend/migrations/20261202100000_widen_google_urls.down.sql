ALTER TABLE accommodation_snapshots
    ALTER COLUMN name TYPE VARCHAR(300) USING left(name, 300),
    ALTER COLUMN website TYPE VARCHAR(500) USING left(website, 500),
    ALTER COLUMN maps_uri TYPE VARCHAR(500) USING left(maps_uri, 500);

ALTER TABLE transport_provider_snapshots
    ALTER COLUMN name TYPE VARCHAR(300) USING left(name, 300),
    ALTER COLUMN website TYPE VARCHAR(500) USING left(website, 500),
    ALTER COLUMN maps_uri TYPE VARCHAR(500) USING left(maps_uri, 500);
