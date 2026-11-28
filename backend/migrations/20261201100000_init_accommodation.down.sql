ALTER TABLE trips
    DROP COLUMN IF EXISTS stay_actual_total_vnd,
    DROP COLUMN IF EXISTS stay_booked,
    DROP COLUMN IF EXISTS stay_room_option,
    DROP COLUMN IF EXISTS stay_accommodation_id;

DROP TABLE IF EXISTS accommodation_clicks;
DROP TABLE IF EXISTS accommodation_discoveries;
DROP TABLE IF EXISTS accommodation_snapshots;
DROP TABLE IF EXISTS accommodations;
DROP TABLE IF EXISTS accommodation_areas;
