-- Player accounts (US-05). Clerk holds the sign-in; this table holds what a
-- booking needs. Name and mobile number are empty until the player adds them.
CREATE TABLE players (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    clerk_user_id text NOT NULL UNIQUE,
    name          text NOT NULL DEFAULT '',
    email         text NOT NULL,
    mobile_number text NOT NULL DEFAULT ''
                  CHECK (mobile_number = '' OR mobile_number ~ '^\+639[0-9]{9}$'),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
