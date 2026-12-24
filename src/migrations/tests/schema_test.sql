-- Checks the rules enforced by the schema. Everything is rolled back at the end.
-- Run from the repo root with psql -v ON_ERROR_STOP=1; the first failure exits non-zero.
\set ON_ERROR_STOP on
-- Hide empty result sets; notices and errors still print.
\o /dev/null

BEGIN;

-- Runs stmt and fails unless it is rejected by exactly the expected constraint or unique index.
CREATE FUNCTION pg_temp.expect_violation(label text, expected text, stmt text) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    actual text;
BEGIN
    BEGIN
        EXECUTE stmt;
    EXCEPTION WHEN integrity_constraint_violation THEN
        GET STACKED DIAGNOSTICS actual = CONSTRAINT_NAME;
        IF actual IS DISTINCT FROM expected THEN
            RAISE EXCEPTION 'FAIL: %: rejected by "%", expected "%"', label, actual, expected;
        END IF;
        RAISE NOTICE 'ok: %', label;
        RETURN;
    END;
    RAISE EXCEPTION 'FAIL: %: accepted, expected "%" to reject it', label, expected;
END $$;

-- Negative ids cannot collide with rows created through the sequences.
INSERT INTO users (id, name, email, password_hash) VALUES
    (-1, 'Organizer', 'organizer@schema.test', 'x'),
    (-2, 'Player',    'player@schema.test',    'x');

INSERT INTO matches (id, organizer_id, venue, city, starts_at, ends_at, total_price) VALUES
    (-1, -1, 'Arena', 'Iasi', now() + interval '1 day', now() + interval '25 hours', 30000);

INSERT INTO registrations (id, match_id, user_id, position, status) VALUES
    (-1, -1, -2, 'goalkeeper', 'confirmed');

DO $$ BEGIN
    ASSERT (SELECT role = 'member' AND is_public FROM users WHERE id = -1), 'FAIL: user defaults';
    ASSERT (SELECT format = '5v5' AND status = 'scheduled' FROM matches WHERE id = -1), 'FAIL: match defaults';
    RAISE NOTICE 'ok: valid rows accepted, defaults applied';
END $$;

SELECT pg_temp.expect_violation('duplicate email, different case', 'users_email_lower_uq',
    $$INSERT INTO users (name, email, password_hash) VALUES ('Copy', 'PLAYER@schema.test', 'x')$$);

SELECT pg_temp.expect_violation('match ends when it starts', 'matches_time_range_ck',
    $$UPDATE matches SET ends_at = starts_at WHERE id = -1$$);

SELECT pg_temp.expect_violation('total price of 0', 'matches_total_price_ck',
    $$UPDATE matches SET total_price = 0 WHERE id = -1$$);

SELECT pg_temp.expect_violation('cancelled without cancelled_at', 'matches_cancelled_ck',
    $$UPDATE matches SET status = 'cancelled' WHERE id = -1$$);

SELECT pg_temp.expect_violation('cancelled_at on a scheduled match', 'matches_cancelled_ck',
    $$UPDATE matches SET cancelled_at = now() WHERE id = -1$$);

SELECT pg_temp.expect_violation('match with an unknown organizer', 'matches_organizer_id_fkey',
    $$UPDATE matches SET organizer_id = -99 WHERE id = -1$$);

SELECT pg_temp.expect_violation('second active sign-up for the same match', 'registrations_active_match_user_uq',
    $$INSERT INTO registrations (match_id, user_id, position, status) VALUES (-1, -2, 'field', 'waitlisted')$$);

UPDATE registrations SET status = 'withdrawn' WHERE id = -1;
INSERT INTO registrations (id, match_id, user_id, position, status) VALUES (-2, -1, -2, 'field', 'confirmed');

DO $$ BEGIN
    ASSERT (SELECT count(*) = 2 FROM registrations WHERE match_id = -1), 'FAIL: withdrawn sign-up not kept';
    RAISE NOTICE 'ok: sign-up again after withdrawing, history kept';
END $$;

UPDATE matches SET status = 'cancelled', cancelled_at = now(), cancel_reason = 'rain' WHERE id = -1;

DO $$ BEGIN
    ASSERT (SELECT count(*) = 2 FROM registrations WHERE match_id = -1), 'FAIL: cancelling removed sign-ups';
    RAISE NOTICE 'ok: cancelling keeps the sign-ups';
END $$;

DELETE FROM users WHERE id = -1;

DO $$ BEGIN
    ASSERT NOT EXISTS (SELECT 1 FROM matches WHERE id = -1), 'FAIL: matches left after deleting the organizer';
    ASSERT NOT EXISTS (SELECT 1 FROM registrations WHERE match_id = -1), 'FAIL: sign-ups left after deleting the match';
    RAISE NOTICE 'ok: deleting a user removes their matches and the sign-ups';
END $$;

ROLLBACK;
