-- Epic 7 (settle up). Epic 6's SePay fund was cut: the app never holds money nor reads bank accounts. Members share
-- where they want to be paid back for this trip only, and record the transfers they make to each other.

-- Bank details from a member's VietQR (or typed by hand), or the QR image itself when it is not a bank QR.
-- Personal data: visible to the trip's members only, deleted when the group is settled or 30 days after the trip.
CREATE TABLE trip_payouts (
    member_id UUID PRIMARY KEY REFERENCES trip_members (id) ON DELETE CASCADE,
    trip_id UUID NOT NULL REFERENCES trip_groups (trip_id) ON DELETE CASCADE,
    kind VARCHAR(10) NOT NULL CHECK (kind IN ('bank', 'image')),
    bank_bin VARCHAR(6),
    account_number VARCHAR(19),
    account_name VARCHAR(100) NOT NULL DEFAULT '',
    image BYTEA,
    image_type VARCHAR(20),
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (kind = 'bank' AND bank_bin IS NOT NULL AND account_number IS NOT NULL AND image IS NULL)
        OR (kind = 'image' AND image IS NOT NULL AND octet_length(image) <= 1048576 AND image_type IS NOT NULL)
    )
);

CREATE INDEX idx_trip_payouts_trip ON trip_payouts (trip_id);
CREATE INDEX idx_trip_payouts_expires ON trip_payouts (expires_at);

-- Money one member gave another: settle-up transfers, or cash handed to the treasurer before the trip.
CREATE TABLE trip_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id UUID NOT NULL REFERENCES trip_groups (trip_id) ON DELETE CASCADE,
    from_member_id UUID NOT NULL REFERENCES trip_members (id) ON DELETE CASCADE,
    to_member_id UUID NOT NULL REFERENCES trip_members (id) ON DELETE CASCADE,
    amount_vnd BIGINT NOT NULL CHECK (amount_vnd > 0),
    status VARCHAR(10) NOT NULL CHECK (status IN ('sent', 'confirmed')),
    note VARCHAR(200) NOT NULL DEFAULT '',
    created_by_member_id UUID REFERENCES trip_members (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    confirmed_at TIMESTAMPTZ,
    CHECK (from_member_id <> to_member_id)
);

CREATE INDEX idx_trip_payments_trip ON trip_payments (trip_id, created_at);
