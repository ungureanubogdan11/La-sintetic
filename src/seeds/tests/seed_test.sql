-- Checks that the demo data follows the rules of the app. Needs a database with only the demo data.
\set ON_ERROR_STOP on
\o /dev/null

BEGIN;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TEMP VIEW slots AS
SELECT m.id, m.starts_at, m.status, p.position,
       CASE p.position WHEN 'goalkeeper' THEN 2 ELSE 8 END AS capacity,
       count(*) FILTER (WHERE r.status = 'confirmed')  AS confirmed,
       count(*) FILTER (WHERE r.status = 'waitlisted') AS waitlisted
FROM matches m
CROSS JOIN unnest(enum_range(NULL::player_position)) p (position)
LEFT JOIN registrations r ON r.match_id = m.id AND r.position = p.position
GROUP BY m.id, p.position;

DO $$ BEGIN
    ASSERT (SELECT count(*) = 41 FROM users) AND (SELECT count(*) = 22 FROM matches),
        'FAIL: loading twice must not add anything';
    RAISE NOTICE 'ok: loaded once';

    ASSERT (SELECT array_agg(email::text) = '{admin@demo.test}' FROM users WHERE role = 'admin'), 'FAIL: one admin';
    ASSERT (SELECT bool_and(password_hash = crypt('parola123', password_hash)) FROM users), 'FAIL: demo password';
    RAISE NOTICE 'ok: accounts';

    ASSERT NOT EXISTS (SELECT 1 FROM slots WHERE confirmed > capacity), 'FAIL: more confirmed players than slots';
    ASSERT NOT EXISTS (SELECT 1 FROM slots WHERE waitlisted > 0 AND confirmed < capacity),
        'FAIL: somebody is waiting for a free slot';
    RAISE NOTICE 'ok: slots and waitlists';

    ASSERT NOT EXISTS (
        SELECT 1 FROM registrations r JOIN matches m ON m.id = r.match_id JOIN users u ON u.id = r.user_id
        WHERE r.created_at <= greatest(m.created_at, u.created_at)
           OR r.updated_at > least(m.starts_at, m.cancelled_at, now())
    ), 'FAIL: sign-up at an impossible time';
    ASSERT NOT EXISTS (
        SELECT 1 FROM registrations a JOIN registrations b USING (match_id, position)
        WHERE a.id < b.id AND (a.created_at > b.created_at OR a.status = 'waitlisted' AND b.status = 'confirmed')
    ), 'FAIL: the waitlist order does not match the sign-up order';
    ASSERT NOT EXISTS (
        SELECT 1 FROM matches m JOIN users u ON u.id = m.organizer_id
        WHERE m.created_at <= u.created_at OR m.created_at >= m.starts_at OR m.cancelled_at <= m.created_at
    ), 'FAIL: match published at an impossible time';
    RAISE NOTICE 'ok: times';

    ASSERT NOT EXISTS (
        SELECT 1
        FROM registrations a
        JOIN registrations b ON b.user_id = a.user_id AND b.id > a.id
        JOIN matches ma ON ma.id = a.match_id
        JOIN matches mb ON mb.id = b.match_id
        WHERE a.status <> 'withdrawn' AND b.status <> 'withdrawn'
          AND (ma.starts_at, ma.ends_at) OVERLAPS (mb.starts_at, mb.ends_at)
    ), 'FAIL: player in two matches at once';
    RAISE NOTICE 'ok: no overlapping matches';

    ASSERT (SELECT count(*) > 10 FROM matches WHERE status = 'scheduled' AND starts_at > now()), 'FAIL: over a page of upcoming matches';
    ASSERT EXISTS (SELECT 1 FROM matches WHERE ends_at < now() AND status = 'scheduled'), 'FAIL: a past match';
    ASSERT EXISTS (SELECT 1 FROM matches WHERE status = 'cancelled'), 'FAIL: a cancelled match';
    ASSERT EXISTS (SELECT 1 FROM registrations WHERE status = 'withdrawn'), 'FAIL: a withdrawn sign-up';
    ASSERT EXISTS (
        SELECT 1 FROM slots WHERE status = 'scheduled' AND starts_at > now()
        GROUP BY id HAVING bool_and(waitlisted > 0)
    ), 'FAIL: a full upcoming match with a waitlist';
    ASSERT EXISTS (
        SELECT 1 FROM slots WHERE status = 'scheduled' AND starts_at > now()
        GROUP BY id HAVING sum(confirmed) = 0
    ), 'FAIL: an empty upcoming match';
    ASSERT EXISTS (
        SELECT 1 FROM matches m
        JOIN slots g ON g.id = m.id AND g.position = 'goalkeeper' AND g.confirmed = 2 AND g.waitlisted = 1
        JOIN slots f ON f.id = m.id AND f.position = 'field' AND f.confirmed = 7
        WHERE m.starts_at > now() AND m.total_price = 30000
    ), 'FAIL: the example from README.md';
    RAISE NOTICE 'ok: every situation is present';
END $$;

ROLLBACK;
