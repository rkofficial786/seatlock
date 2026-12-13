BEGIN;

CREATE TABLE booking_seats(
    booking_id UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    seat_id UUID NOT NULL REFERENCES seats(id) ON DELETE RESTRICT,
    price_paise BIGINT NOT NULL,


    CONSTRAINT pk_booking_seats PRIMARY KEY(booking_id,seat_id),
    CONSTRAINT chck_price_paise CHECK(price_paise>0)
);

CREATE INDEX idx_booking_seats_seat_id ON booking_seats(seat_id);

COMMIT;