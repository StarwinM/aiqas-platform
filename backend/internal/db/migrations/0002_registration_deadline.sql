-- FR-04: an event has an end time and a registration deadline.
-- Existing rows: assume a two-hour event with registration open until the start.

ALTER TABLE events
    ADD COLUMN ends_at               TIMESTAMPTZ,
    ADD COLUMN registration_deadline TIMESTAMPTZ;

UPDATE events
   SET ends_at = starts_at + interval '2 hours',
       registration_deadline = starts_at;

ALTER TABLE events
    ALTER COLUMN ends_at SET NOT NULL,
    ALTER COLUMN registration_deadline SET NOT NULL,
    ADD CONSTRAINT events_ends_after_start CHECK (ends_at > starts_at),
    ADD CONSTRAINT events_deadline_before_start CHECK (registration_deadline <= starts_at);
