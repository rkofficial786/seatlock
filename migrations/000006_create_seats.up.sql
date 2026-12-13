BEGIN;

CREATE TABLE seats(
    id UUID PRIMARY KEY NOT NULL DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    seat_number TEXT NOT NULL,
    price_paise BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'available',
    held_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_seat_status CHECK (status IN('available','held','booked')),
    CONSTRAINT uq_event_seat UNIQUE(event_id,seat_number),
    CONSTRAINT chk_seat_price CHECK(price_paise>=0),
    CONSTRAINT chk_seat_held CHECK ((status = 'held') = (held_until IS NOT NULL))
    
);

COMMIT;