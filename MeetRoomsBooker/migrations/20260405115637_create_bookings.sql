-- +goose Up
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
