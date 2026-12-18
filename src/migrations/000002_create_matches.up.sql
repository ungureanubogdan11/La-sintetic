CREATE TYPE match_format AS ENUM ('5v5');
CREATE TYPE match_status AS ENUM ('scheduled', 'cancelled');

CREATE TABLE matches (
    id            BIGSERIAL     PRIMARY KEY,
    organizer_id  BIGINT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    venue         VARCHAR(150)  NOT NULL,
    city          VARCHAR(100)  NOT NULL,
    starts_at     TIMESTAMPTZ   NOT NULL,
    ends_at       TIMESTAMPTZ   NOT NULL,
    format        match_format  NOT NULL DEFAULT '5v5',
    total_price   INTEGER       NOT NULL,
    status        match_status  NOT NULL DEFAULT 'scheduled',
    cancelled_at  TIMESTAMPTZ,
    cancel_reason VARCHAR(500),
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT now(),

    CONSTRAINT matches_total_price_ck CHECK (total_price > 0),
    CONSTRAINT matches_time_range_ck  CHECK (ends_at > starts_at),
    CONSTRAINT matches_cancelled_ck   CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL))
);

CREATE INDEX matches_scheduled_starts_at_idx ON matches (starts_at) WHERE status = 'scheduled';
CREATE INDEX matches_city_lower_idx          ON matches (lower(city));
CREATE INDEX matches_organizer_id_idx        ON matches (organizer_id);
