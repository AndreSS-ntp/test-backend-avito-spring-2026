-- +goose Up
CREATE TABLE IF NOT EXISTS rooms (
    id          UUID PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    capacity    INTEGER,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS schedules (
    id           UUID PRIMARY KEY,
    room_id      UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    days_of_week INTEGER[] NOT NULL,
    start_time   VARCHAR(5) NOT NULL,
    end_time     VARCHAR(5) NOT NULL,
    UNIQUE (room_id)
);

CREATE TABLE IF NOT EXISTS slots (
    id         UUID PRIMARY KEY,
    room_id    UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    start_time TIMESTAMPTZ NOT NULL,
    end_time   TIMESTAMPTZ NOT NULL,
    UNIQUE (room_id, start_time)
);

CREATE INDEX IF NOT EXISTS idx_slots_room_start ON slots (room_id, start_time);

CREATE TABLE IF NOT EXISTS bookings (
    id              UUID PRIMARY KEY,
    slot_id         UUID NOT NULL REFERENCES slots(id),
    user_id         UUID NOT NULL,
    status          VARCHAR(10) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
    conference_link TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_active_slot ON bookings (slot_id) WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings (user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_bookings_user_id;
DROP INDEX IF EXISTS idx_bookings_active_slot;
DROP TABLE IF EXISTS bookings;
DROP INDEX IF EXISTS idx_slots_room_start;
DROP TABLE IF EXISTS slots;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS rooms;
