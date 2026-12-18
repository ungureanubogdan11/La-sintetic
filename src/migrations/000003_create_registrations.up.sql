CREATE TYPE registration_status AS ENUM ('confirmed', 'waitlisted', 'withdrawn');

CREATE TABLE registrations (
    id         BIGSERIAL            PRIMARY KEY,
    match_id   BIGINT               NOT NULL REFERENCES matches (id) ON DELETE CASCADE,
    user_id    BIGINT               NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    position   player_position      NOT NULL,
    status     registration_status  NOT NULL,
    created_at TIMESTAMPTZ          NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ          NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX registrations_active_match_user_uq
    ON registrations (match_id, user_id)
    WHERE status <> 'withdrawn';

CREATE INDEX registrations_match_position_idx
    ON registrations (match_id, position, status, created_at);

CREATE INDEX registrations_user_id_idx ON registrations (user_id);
