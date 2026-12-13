BEGIN;


ALTER TABLE events
DROP CONSTRAINT fk_events_venue;

ALTER TABLE events
DROP COLUMN venue_id;

ALTER TABLE events
ADD COLUMN venue TEXT NOT NULL;

DROP INDEX IF EXISTS idx_events_venue_id;  

ALTER TABLE events 
DROP COLUMN ends_at,
DROP COLUMN description;


COMMIT;