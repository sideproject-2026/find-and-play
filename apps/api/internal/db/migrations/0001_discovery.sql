-- Discovery schema (FP-102). Hours are Philippine wall-clock hours; a value
-- above 24 is past midnight, so 26 means 2 AM the next day.
CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE cities (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug       text NOT NULL UNIQUE,
    name       text NOT NULL,
    region     text NOT NULL DEFAULT 'NCR',
    sort_order int  NOT NULL
);

CREATE TABLE venues (
    id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug             text NOT NULL UNIQUE,
    name             text NOT NULL,
    description      text NOT NULL DEFAULT '',
    address_line     text NOT NULL,
    barangay         text NOT NULL DEFAULT '',
    postal_code      text NOT NULL DEFAULT '',
    city_id          bigint NOT NULL REFERENCES cities (id),
    latitude         double precision NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude        double precision NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    location         geography(Point, 4326) GENERATED ALWAYS AS
                     (ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)::geography) STORED,
    status           text NOT NULL DEFAULT 'draft'
                     CHECK (status IN ('draft', 'pending', 'approved', 'rejected', 'suspended')),
    rejection_reason text,
    approved_at      timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX venues_city_status_idx ON venues (city_id, status);
CREATE INDEX venues_location_idx ON venues USING gist (location);

CREATE TABLE courts (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    venue_id   bigint NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    name       text NOT NULL,
    setting    text NOT NULL CHECK (setting IN ('indoor', 'outdoor')),
    surface    text NOT NULL CHECK (surface IN ('concrete', 'sports_tile', 'wood', 'other')),
    has_lights boolean NOT NULL DEFAULT false,
    notes      text NOT NULL DEFAULT '',
    is_active  boolean NOT NULL DEFAULT true,
    sort_order int NOT NULL DEFAULT 0,
    UNIQUE (venue_id, name)
);

-- The row in effect on a date is the latest effective_from on or before it (BR-17).
CREATE TABLE venue_hours (
    venue_id       bigint NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    day_of_week    int NOT NULL CHECK (day_of_week BETWEEN 0 AND 6), -- 0 is Sunday
    is_closed      boolean NOT NULL DEFAULT false,
    open_hour      int CHECK (open_hour BETWEEN 0 AND 23),
    close_hour     int CHECK (close_hour BETWEEN 1 AND 26),
    effective_from date NOT NULL,
    PRIMARY KEY (venue_id, day_of_week, effective_from),
    CHECK (is_closed OR (open_hour IS NOT NULL AND close_hour IS NOT NULL AND close_hour > open_hour))
);

-- Peak wins where a peak and an off-peak rule both cover an hour.
CREATE TABLE rate_rules (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    venue_id       bigint NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    band           text NOT NULL CHECK (band IN ('off_peak', 'peak')),
    days_mask      int NOT NULL DEFAULT 127 CHECK (days_mask BETWEEN 1 AND 127), -- bit 0 is Sunday
    start_hour     int NOT NULL CHECK (start_hour BETWEEN 0 AND 25),
    end_hour       int NOT NULL CHECK (end_hour BETWEEN 1 AND 26),
    price_php      int NOT NULL CHECK (price_php >= 0),
    effective_from date NOT NULL,
    effective_to   date,
    CHECK (end_hour > start_hour),
    CHECK (effective_to IS NULL OR effective_to >= effective_from)
);
CREATE INDEX rate_rules_venue_idx ON rate_rules (venue_id);

CREATE TABLE venue_closures (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    venue_id   bigint NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    court_id   bigint REFERENCES courts (id) ON DELETE CASCADE, -- null: whole venue
    date       date NOT NULL,
    start_hour int CHECK (start_hour BETWEEN 0 AND 25), -- null: all day
    end_hour   int CHECK (end_hour BETWEEN 1 AND 26),
    reason     text NOT NULL DEFAULT '',
    CHECK ((start_hour IS NULL) = (end_hour IS NULL)),
    CHECK (end_hour > start_hour)
);
CREATE INDEX venue_closures_venue_date_idx ON venue_closures (venue_id, date);

CREATE TABLE amenities (
    id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code  text NOT NULL UNIQUE,
    label text NOT NULL
);

CREATE TABLE venue_amenities (
    venue_id   bigint NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    amenity_id bigint NOT NULL REFERENCES amenities (id),
    PRIMARY KEY (venue_id, amenity_id)
);

CREATE TABLE venue_photos (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    venue_id    bigint NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    storage_key text NOT NULL,
    width       int NOT NULL,
    height      int NOT NULL,
    caption     text NOT NULL DEFAULT '',
    sort_order  int NOT NULL DEFAULT 0,
    is_cover    boolean NOT NULL DEFAULT false
);
CREATE UNIQUE INDEX venue_photos_one_cover_idx ON venue_photos (venue_id) WHERE is_cover;

CREATE TABLE booking_channels (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    venue_id   bigint NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('messenger', 'phone', 'website', 'viber', 'instagram')),
    value      text NOT NULL,
    label      text NOT NULL DEFAULT '',
    sort_order int NOT NULL DEFAULT 0
);
CREATE INDEX booking_channels_venue_idx ON booking_channels (venue_id);

-- Metro Manila only: 16 cities and Pateros (BR-02).
INSERT INTO cities (slug, name, sort_order)
SELECT slug, name, row_number() OVER (ORDER BY name)
FROM (VALUES
    ('caloocan', 'Caloocan'), ('las-pinas', 'Las Piñas'), ('makati', 'Makati'),
    ('malabon', 'Malabon'), ('mandaluyong', 'Mandaluyong'), ('manila', 'Manila'),
    ('marikina', 'Marikina'), ('muntinlupa', 'Muntinlupa'), ('navotas', 'Navotas'),
    ('paranaque', 'Parañaque'), ('pasay', 'Pasay'), ('pasig', 'Pasig'),
    ('pateros', 'Pateros'), ('quezon-city', 'Quezon City'), ('san-juan', 'San Juan'),
    ('taguig', 'Taguig'), ('valenzuela', 'Valenzuela')
) AS c (slug, name);

INSERT INTO amenities (code, label) VALUES
    ('parking', 'Parking'), ('showers', 'Showers'), ('restrooms', 'Restrooms'),
    ('paddle_rental', 'Paddle rental'), ('ball_rental', 'Ball rental'), ('coaching', 'Coaching'),
    ('cafe', 'Cafe'), ('air_conditioning', 'Air conditioning'), ('lockers', 'Lockers'), ('wifi', 'Wi-Fi');
