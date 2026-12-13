BEGIN;


ALTER TABLE events
ADD COLUMN venue_id UUID NOT NULL;


ALTER TABLE events
ADD CONSTRAINT fk_events_venue
FOREIGN KEY (venue_id)
REFERENCES venues(id)
ON DELETE RESTRICT;


CREATE INDEX idx_events_venue_id
ON events(venue_id);


ALTER TABLE events
DROP COLUMN venue;

ALTER TABLE events 
ADD COLUMN ends_at TIMESTAMPTZ NOT NULL, 
ADD COLUMN description TEXT,
ADD CONSTRAINT chk_time CHECK(ends_at>start_at);

COMMIT;