ALTER TABLE trips
    DROP COLUMN IF EXISTS depart_block_min,
    DROP COLUMN IF EXISTS arrive_block_min,
    DROP COLUMN IF EXISTS local_mode,
    DROP COLUMN IF EXISTS arrival_transfer,
    DROP COLUMN IF EXISTS return_depart_min,
    DROP COLUMN IF EXISTS return_route_id,
    DROP COLUMN IF EXISTS outbound_depart_min,
    DROP COLUMN IF EXISTS outbound_route_id;

DROP TABLE IF EXISTS transport_provider_discoveries;
DROP TABLE IF EXISTS transport_provider_snapshots;
DROP TABLE IF EXISTS transport_providers;
DROP TABLE IF EXISTS local_transport_options;
DROP TABLE IF EXISTS intercity_routes;
DROP TABLE IF EXISTS transport_arrival_points;
DROP TABLE IF EXISTS destination_transport_profiles;
