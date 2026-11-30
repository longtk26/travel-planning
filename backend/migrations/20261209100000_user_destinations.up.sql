-- "Điểm đến của bạn" (E1-S13): the destinations prepared on request that a traveller asked for or opened, so they can
-- find them again from the homepage. Personal data: only the traveller sees their list, can remove entries, and it goes
-- with the account. Searches are never stored.

CREATE TABLE user_destinations (
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    destination_id UUID NOT NULL REFERENCES destinations (id) ON DELETE CASCADE,
    opened_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, destination_id)
);

CREATE INDEX idx_user_destinations_recent ON user_destinations (user_id, opened_at DESC);
CREATE INDEX idx_user_destinations_destination ON user_destinations (destination_id);

-- Until now only the first traveller to ask was remembered.
INSERT INTO user_destinations (user_id, destination_id, opened_at)
SELECT requested_by, destination_id, created_at FROM destination_requests WHERE requested_by IS NOT NULL;
