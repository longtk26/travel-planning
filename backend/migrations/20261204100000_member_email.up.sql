-- Epic 5: members are added by email. An email that belongs to an account is linked at once; otherwise the member
-- waits (no user, placeholder avatar) and is linked when that person signs in with Google using the email.
ALTER TABLE trip_members ADD COLUMN email VARCHAR(320);

CREATE UNIQUE INDEX uq_trip_members_email ON trip_members (trip_id, lower(email))
    WHERE email IS NOT NULL AND status = 'joined';
CREATE INDEX idx_trip_members_pending_email ON trip_members (lower(email))
    WHERE email IS NOT NULL AND user_id IS NULL AND status = 'joined';
