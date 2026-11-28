DROP INDEX IF EXISTS idx_trip_members_pending_email;
DROP INDEX IF EXISTS uq_trip_members_email;
ALTER TABLE trip_members DROP COLUMN IF EXISTS email;
