BEGIN;

CREATE TABLE bookings(
id UUID NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
status VARCHAR(25) NOT NULL DEFAULT 'pending',
total_paise BIGINT NOT NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

CONSTRAINT chk_booking_sts CHECK (status IN ('pending','confirmed','cancelled','expired')),
CONSTRAINT chk_booking_price CHECK (total_paise >= 0)


);

CREATE INDEX idx_bookings_user_id ON bookings(user_id);


COMMIT;