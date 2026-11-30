-- Admin monitoring (E8-S9): who uses the app, what Google calls cost, and whether the API is healthy.
-- No search text, IP address or trip content is recorded.

-- "Last seen" is updated at most every few minutes per user; one row per active day (Vietnam time) gives daily users.
ALTER TABLE users ADD COLUMN last_seen_at TIMESTAMPTZ;
UPDATE users SET last_seen_at = last_login_at;
CREATE INDEX idx_users_last_seen ON users (last_seen_at);
CREATE INDEX idx_users_created ON users (created_at);

CREATE TABLE user_active_days (
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day DATE NOT NULL,
    PRIMARY KEY (user_id, day)
);
CREATE INDEX idx_user_active_days_day ON user_active_days (day);

-- Calls the app refused to make because a limit was reached (a counter: a crawler must not be able to fill a table).
ALTER TABLE google_api_usage ADD COLUMN refused INT NOT NULL DEFAULT 0;

-- One row per Google operation made (bounded by the limits above); kept 90 days. attempts = calls counted against the
-- limit: every retry is a call too.
CREATE TABLE google_api_calls (
    id BIGSERIAL PRIMARY KEY,
    called_at TIMESTAMPTZ NOT NULL,
    sku VARCHAR(60) NOT NULL,
    purpose VARCHAR(20) NOT NULL,
    outcome VARCHAR(10) NOT NULL CHECK (outcome IN ('ok', 'not_found', 'error', 'limited')),
    error_code VARCHAR(40) NOT NULL DEFAULT '', -- a short code, never Google's message or a URL
    attempts SMALLINT NOT NULL DEFAULT 1,
    duration_ms INT NOT NULL DEFAULT 0,
    user_id UUID REFERENCES users (id) ON DELETE SET NULL
);
CREATE INDEX idx_google_api_calls_time ON google_api_calls (called_at);
CREATE INDEX idx_google_api_calls_user ON google_api_calls (user_id, called_at) WHERE user_id IS NOT NULL;

-- API traffic per hour and route pattern ("/api/v1/trips/:id", never the real path); kept 90 days.
CREATE TABLE api_request_stats (
    hour TIMESTAMPTZ NOT NULL,
    method VARCHAR(10) NOT NULL,
    route VARCHAR(120) NOT NULL,
    status SMALLINT NOT NULL,
    requests INT NOT NULL DEFAULT 0,
    total_ms BIGINT NOT NULL DEFAULT 0,
    max_ms INT NOT NULL DEFAULT 0,
    PRIMARY KEY (hour, method, route, status)
);
