-- Bookings and the 10-minute holds they start as (US-06). A booking keeps its
-- record when the player deletes their account, without saying who made it.
CREATE TABLE bookings (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    reference       text NOT NULL UNIQUE,
    venue_id        bigint NOT NULL REFERENCES venues (id),
    court_id        bigint NOT NULL REFERENCES courts (id),
    player_id       bigint REFERENCES players (id) ON DELETE SET NULL,
    date            date NOT NULL, -- the evening a slot after midnight belongs to
    status          text NOT NULL DEFAULT 'held'
                    CHECK (status IN ('held', 'confirmed', 'released', 'expired')),
    -- A hold past this time no longer counts, even while its status is still held.
    hold_expires_at timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    confirmed_at    timestamptz,
    ended_at        timestamptz, -- when the hold was released or found expired
    CHECK ((status = 'confirmed') = (confirmed_at IS NOT NULL))
);
CREATE INDEX bookings_venue_date_idx ON bookings (venue_id, date);
CREATE INDEX bookings_player_idx ON bookings (player_id);
CREATE INDEX bookings_held_idx ON bookings (court_id, hold_expires_at) WHERE status = 'held';

CREATE TABLE booking_slots (
    booking_id bigint NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    court_id   bigint NOT NULL REFERENCES courts (id),
    hour       int NOT NULL CHECK (hour BETWEEN 0 AND 25),
    -- The real start, so 1 AM after Monday evening and 1 AM on Tuesday are equal.
    starts_at  timestamptz NOT NULL,
    price_php  int NOT NULL CHECK (price_php >= 0), -- fixed when the hold starts (BR-10)
    is_active  boolean NOT NULL DEFAULT true,
    PRIMARY KEY (booking_id, hour)
);
-- One court and start time can never be taken twice (BR-04).
CREATE UNIQUE INDEX booking_slots_taken_idx ON booking_slots (court_id, starts_at) WHERE is_active;
