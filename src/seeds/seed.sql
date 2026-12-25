-- Demo data for development. Never load it into a public database: the password below is known.
-- Every account uses the password "parola123". Admin: admin@demo.test
-- Run with: docker compose run --rm seed

SELECT EXISTS (SELECT 1 FROM users WHERE email = 'admin@demo.test') AS already_seeded \gset
\if :already_seeded
    \echo 'Demo data is already loaded, nothing to do.'
    \quit
\endif

CREATE TEMP TABLE seed_players (
    n        INT GENERATED ALWAYS AS IDENTITY,
    name     TEXT,
    email    TEXT,
    position player_position,
    bio      TEXT
) ON COMMIT DROP;

INSERT INTO seed_players (name, email, position, bio) VALUES
    ('Andrei Popescu',      'andrei.popescu',      'goalkeeper', 'Portar de când mă știu. Vin cu mănușile mele.'),
    ('Vlad Munteanu',       'vlad.munteanu',       'goalkeeper', NULL),
    ('Ioana Rusu',          'ioana.rusu',          'goalkeeper', 'Am apărat la echipa facultății.'),
    ('Cosmin Lupu',         'cosmin.lupu',         'goalkeeper', NULL),
    ('Mihai Ionescu',       'mihai.ionescu',       'field',      'Organizez meciuri în Copou, de obicei seara.'),
    ('Radu Ciobanu',        'radu.ciobanu',        'field',      'Fundaș, joc simplu și fără faulturi.'),
    ('Ana Vasilescu',       'ana.vasilescu',       'field',      'Mijlocaș. Caut meciuri în timpul săptămânii.'),
    ('Ștefan Moraru',       'stefan.moraru',       'field',      NULL),
    ('Alexandru Gheorghiu', 'alexandru.gheorghiu', 'field',      'Atacant, stângaci.'),
    ('Denisa Pavel',        'denisa.pavel',        'field',      NULL),
    ('Tudor Balan',         'tudor.balan',         'field',      'Student la informatică, joc de două ori pe săptămână.'),
    ('Bogdan Chiriac',      'bogdan.chiriac',      'field',      NULL),
    ('Paul Dascălu',        'paul.dascalu',        'field',      'Vin și în ultimul moment dacă lipsește cineva.'),
    ('Răzvan Apostol',      'razvan.apostol',      'field',      NULL),
    ('Sorin Bejan',         'sorin.bejan',         'field',      NULL),
    ('Iulia Cozma',         'iulia.cozma',         'field',      'Joc din liceu, mai ales pe bandă.'),
    ('George Stan',         'george.stan',         'goalkeeper', 'Portar, sector 3. Prefer meciurile de după ora 20.'),
    ('Florin Dobre',        'florin.dobre',        'goalkeeper', NULL),
    ('Larisa Neagu',        'larisa.neagu',        'goalkeeper', NULL),
    ('Cristian Marin',      'cristian.marin',      'field',      'Organizez în fiecare marți, nivel mediu.'),
    ('Daniel Tudose',       'daniel.tudose',       'field',      NULL),
    ('Elena Barbu',         'elena.barbu',         'field',      'Mijlocaș central.'),
    ('Marius Enache',       'marius.enache',       'field',      NULL),
    ('Robert Sandu',        'robert.sandu',        'field',      'Fost junior la un club din Giulești.'),
    ('Adrian Voicu',        'adrian.voicu',        'field',      NULL),
    ('Teodora Manole',      'teodora.manole',      'field',      NULL),
    ('Ionuț Preda',         'ionut.preda',         'field',      'Alerg mult, șutez rar.'),
    ('Victor Oprea',        'victor.oprea',        'field',      NULL),
    ('Horea Mureșan',       'horea.muresan',       'goalkeeper', NULL),
    ('Dan Pop',             'dan.pop',             'goalkeeper', 'Portar de nevoie, dar îmi place.'),
    ('Raluca Oltean',       'raluca.oltean',       'goalkeeper', NULL),
    ('Sergiu Rotaru',       'sergiu.rotaru',       'field',      'Organizez în Mărăști și în Gheorgheni.'),
    ('Lucian Crișan',       'lucian.crisan',       'field',      NULL),
    ('Oana Bota',           'oana.bota',           'field',      'Atacant. Joc și în campionatul firmelor.'),
    ('Călin Moldovan',      'calin.moldovan',      'field',      NULL),
    ('Rareș Suciu',         'rares.suciu',         'field',      NULL),
    ('Emil Câmpean',        'emil.campean',        'field',      'Fundaș central.'),
    ('Anca Todoran',        'anca.todoran',        'field',      NULL),
    ('Mircea Bologa',       'mircea.bologa',       'field',      NULL),
    ('Tiberiu Lazăr',       'tiberiu.lazar',       'field',      'Joc duminica dimineața.');

INSERT INTO users (name, email, password_hash, role, bio, preferred_position, created_at, updated_at)
SELECT name, email || '@demo.test', '$2a$10$kxYCE8vlet510tWt4y8Up.DXPCxA3KDR2Is/qty9ruekqdg3Kx9ia', role, bio, position, joined_at, joined_at
FROM (
    SELECT 0 AS n, 'Administrator' AS name, 'admin' AS email, 'admin'::user_role AS role,
           NULL AS bio, NULL::player_position AS position, now() - interval '120 days' AS joined_at
    UNION ALL
    SELECT n, name, email, 'member', bio, position, now() - interval '120 days' + n * interval '30 hours'
    FROM seed_players
) accounts
ORDER BY n;

-- day is relative to today, and hour is Romanian time. The last three columns count sign-ups:
-- goalkeepers over 2 and field players over 8 land on the waitlist, and "left" field players withdrew.
CREATE TEMP TABLE seed_matches (
    n             INT GENERATED ALWAYS AS IDENTITY,
    organizer     TEXT,
    city          TEXT,
    venue         TEXT,
    day           INT,
    hour          TIME,
    minutes       INT,
    price         INT,
    cancel_reason TEXT,
    goalkeepers   INT,
    field         INT,
    "left"        INT
) ON COMMIT DROP;

INSERT INTO seed_matches (organizer, city, venue, day, hour, minutes, price, cancel_reason, goalkeepers, field, "left") VALUES
    -- past
    ('mihai.ionescu',  'Iași',        'Arena Copou',            -45, '19:00', 90,  27000, NULL, 2,  8, 1),
    ('sergiu.rotaru',  'Cluj-Napoca', 'Sintetic Mărăști',       -30, '20:00', 60,  24000, NULL, 2,  8, 0),
    ('cristian.marin', 'București',   'Baza Sportivă Titan',    -21, '21:00', 60,  35000, NULL, 2,  9, 0),
    ('mihai.ionescu',  'Iași',        'Arena Copou',            -14, '19:00', 90,  27000, NULL, 3,  8, 0),
    ('ana.vasilescu',  'Iași',        'Teren Nicolina',          -7, '18:30', 60,  18000, 'Terenul este inundat după ploaie.', 1, 5, 0),
    ('cristian.marin', 'București',   'Baza Sportivă Titan',     -3, '21:00', 60,  35000, NULL, 2,  7, 1),
    -- upcoming; the first one is the example from README.md
    ('mihai.ionescu',  'Iași',        'Arena Copou',              2, '19:00', 90,  30000, NULL, 3,  7, 0),
    ('ana.vasilescu',  'Iași',        'Teren Nicolina',           3, '18:30', 60,  18000, NULL, 3, 11, 1),
    ('cristian.marin', 'București',   'Baza Sportivă Titan',      4, '21:00', 60,  35000, NULL, 2,  9, 0),
    ('sergiu.rotaru',  'Cluj-Napoca', 'Sintetic Mărăști',         5, '20:00', 60,  24000, NULL, 1,  6, 1),
    ('tudor.balan',    'Iași',        'Sintetic Tătărași',        6, '17:00', 60,  20000, NULL, 1,  5, 0),
    ('elena.barbu',    'București',   'Arena Pipera',             8, '20:30', 90,  45000, NULL, 2,  4, 0),
    ('oana.bota',      'Cluj-Napoca', 'Teren Gheorgheni',         9, '19:30', 60,  22000, 'Nu s-au strâns destui jucători.', 0, 3, 0),
    ('mihai.ionescu',  'Iași',        'Arena Copou',             11, '19:00', 90,  27000, NULL, 0,  8, 0),
    ('sergiu.rotaru',  'Cluj-Napoca', 'Teren Gheorgheni',        13, '10:00', 120, 40000, NULL, 2,  3, 0),
    ('robert.sandu',   'București',   'Sintetic Drumul Taberei', 16, '19:00', 60,  28000, NULL, 1,  2, 0),
    ('paul.dascalu',   'Iași',        'Sintetic Tătărași',       20, '20:00', 60,  20000, NULL, 0,  4, 0),
    ('tiberiu.lazar',  'Cluj-Napoca', 'Sintetic Mărăști',        27, '10:00', 90,  30000, NULL, 1,  1, 0),
    ('cristian.marin', 'București',   'Baza Sportivă Titan',     35, '21:00', 60,  35000, NULL, 0,  2, 0),
    ('ana.vasilescu',  'Iași',        'Teren Nicolina',          42, '18:30', 60,  18000, NULL, 1,  0, 0),
    ('elena.barbu',    'București',   'Arena Pipera',            50, '20:30', 90,  45000, NULL, 0,  0, 0),
    ('mihai.ionescu',  'Iași',        'Arena Copou',             60, '19:00', 90,  27000, NULL, 0,  0, 0);

INSERT INTO matches (organizer_id, venue, city, starts_at, ends_at, total_price,
                     status, cancelled_at, cancel_reason, created_at, updated_at)
SELECT users.id, m.venue, m.city, t.starts_at, t.starts_at + m.minutes * interval '1 minute', m.price,
       CASE WHEN m.cancel_reason IS NULL THEN 'scheduled' ELSE 'cancelled' END::match_status,
       t.cancelled_at, m.cancel_reason, t.published_at, coalesce(t.cancelled_at, t.published_at)
FROM seed_matches m
JOIN users ON users.email = m.organizer || '@demo.test'
CROSS JOIN LATERAL (
    SELECT ((now() AT TIME ZONE 'Europe/Bucharest')::date + m.day + m.hour) AT TIME ZONE 'Europe/Bucharest' AS starts_at
) s
CROSS JOIN LATERAL (
    SELECT s.starts_at,
           least(s.starts_at, now()) - interval '4 days' - m.n * interval '2 hours' AS published_at,
           CASE WHEN m.cancel_reason IS NOT NULL THEN least(s.starts_at, now()) - interval '5 hours' END AS cancelled_at
) t
ORDER BY m.n;

-- Players sign up for matches in any city, for their preferred position, spread evenly until the match
-- starts, is cancelled, or now. The order differs from one match to the next.
INSERT INTO registrations (match_id, user_id, position, status, created_at, updated_at)
SELECT match_id, user_id, position,
       CASE
           WHEN place > signups THEN 'withdrawn'
           WHEN place > CASE position WHEN 'goalkeeper' THEN 2 ELSE 8 END THEN 'waitlisted'
           ELSE 'confirmed'
       END::registration_status,
       signed_up_at,
       CASE WHEN place > signups THEN signed_up_at + (closes_at - signed_up_at) / 2 ELSE signed_up_at END
FROM (
    SELECT c.*, c.published_at + (c.closes_at - c.published_at) * c.place / (c.signups + c.withdrawals + 1) AS signed_up_at
    FROM (
        SELECT matches.id AS match_id, users.id AS user_id, p.position,
               matches.created_at AS published_at,
               coalesce(matches.cancelled_at, least(matches.starts_at, now())) AS closes_at,
               CASE p.position WHEN 'goalkeeper' THEN m.goalkeepers ELSE m.field END AS signups,
               CASE p.position WHEN 'goalkeeper' THEN 0 ELSE m."left" END AS withdrawals,
               row_number() OVER (PARTITION BY m.n, p.position ORDER BY md5(m.n || p.email)) AS place
        FROM seed_matches m
        JOIN users organizers ON organizers.email = m.organizer || '@demo.test'
        JOIN matches ON matches.organizer_id = organizers.id
            AND matches.starts_at = ((now() AT TIME ZONE 'Europe/Bucharest')::date + m.day + m.hour) AT TIME ZONE 'Europe/Bucharest'
        CROSS JOIN seed_players p
        JOIN users ON users.email = p.email || '@demo.test'
    ) c
    WHERE c.place <= c.signups + c.withdrawals
) s
ORDER BY s.signed_up_at, s.match_id, s.user_id;

SELECT (SELECT count(*) FROM seed_players) + 1 AS accounts, (SELECT count(*) FROM seed_matches) AS matches \gset
\echo 'Loaded' :accounts 'accounts and' :matches 'matches. The demo password is at the top of src/seeds/seed.sql.'
