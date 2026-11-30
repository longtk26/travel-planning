DROP TABLE IF EXISTS api_request_stats;
DROP TABLE IF EXISTS google_api_calls;
ALTER TABLE google_api_usage DROP COLUMN IF EXISTS refused;
DROP TABLE IF EXISTS user_active_days;
DROP INDEX IF EXISTS idx_users_created;
DROP INDEX IF EXISTS idx_users_last_seen;
ALTER TABLE users DROP COLUMN IF EXISTS last_seen_at;
