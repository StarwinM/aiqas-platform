-- AIQAS prototype: core event flow
-- publish event -> register -> ticket -> confirm attendance -> report

CREATE TABLE users (
    id         BIGSERIAL PRIMARY KEY,
    email      TEXT NOT NULL UNIQUE,
    full_name  TEXT NOT NULL,
    role       TEXT NOT NULL CHECK (role IN ('student', 'organizer', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE clubs (
    id   BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

-- Which organizers may manage which club's events (server-side scope).
CREATE TABLE club_organizers (
    club_id BIGINT NOT NULL REFERENCES clubs (id),
    user_id BIGINT NOT NULL REFERENCES users (id),
    PRIMARY KEY (club_id, user_id)
);

CREATE TABLE sessions (
    token      TEXT PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE events (
    id               BIGSERIAL PRIMARY KEY,
    club_id          BIGINT NOT NULL REFERENCES clubs (id),
    title            TEXT NOT NULL CHECK (length(btrim(title)) > 0),
    description      TEXT NOT NULL DEFAULT '',
    location         TEXT NOT NULL CHECK (length(btrim(location)) > 0),
    starts_at        TIMESTAMPTZ NOT NULL,
    capacity         INT NOT NULL CHECK (capacity > 0),
    -- Number of active registrations. Changed only together with a
    -- registration row, inside the same transaction.
    registered_count INT NOT NULL DEFAULT 0,
    status           TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'cancelled')),
    created_by       BIGINT NOT NULL REFERENCES users (id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at     TIMESTAMPTZ,
    -- Second line of defence against overbooking.
    CONSTRAINT events_capacity_respected CHECK (registered_count >= 0 AND registered_count <= capacity)
);

CREATE TABLE registrations (
    id           BIGSERIAL PRIMARY KEY,
    event_id     BIGINT NOT NULL REFERENCES events (id),
    user_id      BIGINT NOT NULL REFERENCES users (id),
    status       TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
    ticket_code  TEXT NOT NULL UNIQUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    cancelled_at TIMESTAMPTZ
);

-- A student can hold at most one active registration per event.
CREATE UNIQUE INDEX registrations_one_active_per_student
    ON registrations (event_id, user_id)
    WHERE status = 'active';

-- One row per registration: a repeated scan cannot create a second check-in.
CREATE TABLE attendance (
    registration_id BIGINT PRIMARY KEY REFERENCES registrations (id),
    event_id        BIGINT NOT NULL REFERENCES events (id),
    checked_in_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    checked_in_by   BIGINT NOT NULL REFERENCES users (id)
);

-- Every scan attempt, including rejected and repeated ones (audit trail).
CREATE TABLE scan_log (
    id          BIGSERIAL PRIMARY KEY,
    event_id    BIGINT NOT NULL REFERENCES events (id),
    ticket_code TEXT NOT NULL,
    result      TEXT NOT NULL,
    scanned_by  BIGINT NOT NULL REFERENCES users (id),
    scanned_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX registrations_event_idx ON registrations (event_id);
CREATE INDEX attendance_event_idx ON attendance (event_id);
CREATE INDEX scan_log_event_idx ON scan_log (event_id);
