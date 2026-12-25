# 2026-12-25

- corrected `README.md`: profiles, picture storage and demo data

- added profiles API
  - `PATCH /api/users/me`, `GET /api/users/:id`, `POST /api/auth/password` (logs out the other devices)
  - private profiles: only admins and confirmed teammates see them, everyone else sees "Anonim" in matches
  - `PUT` / `DELETE /api/users/me/avatar`, `GET /api/avatars/:file`: pictures are resized to 512x512 and kept in an S3 bucket
  - guests can see the participants of a match
- added `storage` service (SeaweedFS); needs the new `S3_*` lines from `.env.example` in `.env`
- added profile popup, pictures and edit forms in `src-client/`

- added admin API (admins only)
  - `GET /api/admin/users`, `PATCH /api/admin/users/:id`: search users, change name, email or role
  - `POST /api/admin/users/:id/deactivate` and `/reactivate`: accounts are never deleted (migration 000005)
  - `GET /api/admin/matches`: all matches, filter by state
  - `DELETE /api/matches/:id/registrations/:userId`: remove a player, the next one waiting gets the slot
- added "Administrare" page in `src-client/`

- added demo data in `src/seeds/seed.sql`: an admin, 40 players, 22 matches with sign-ups and waitlists
  - load it with `docker compose run --rm seed` (accounts and usage are in `README.md`)
  - CI loads it twice and checks it with `src/seeds/tests/seed_test.sql`

- added sign-ups: join as goalkeeper or field player, withdraw, waitlist per position
  - `POST` and `GET /api/matches/:id/registrations`, `DELETE /api/matches/:id/registrations/me`, `GET /api/users/me/registrations`
  - when a confirmed player withdraws, the first person waiting for that position gets the slot
  - matches include `my_registration` for the logged-in user
- added join / withdraw buttons, participants list and "Înscrierile mele" page in `src-client/`

- added SQL injection test for the match list (`TestListMatchesSQLInjection`)

# 2026-12-24

- added matches API: list with filters, sorting and paging, details, create, edit, cancel, delete
  - `GET /api/users/me/matches` and `GET /api/cities`
  - only the organizer or an admin can manage a match; organizers cannot delete one that has sign-ups
  - free slots and cost per player are computed from `registrations` (sign-up endpoints come next)
- added match pages in `src-client/`: browse, my matches, create / edit form

- added CI (GitHub Actions): backend, database and frontend checks, plus `src/migrations/tests/schema_test.sql`
- added JWT auth: `POST /api/auth/register`, `POST /api/auth/login`, `GET /api/auth/me`
  - `AuthRequired` and `RequireRole` middleware
  - `POST /api/auth/logout`: revokes all the user's tokens through `users.token_version` (migration 000004)
  - routes moved from `main.go` to `src/internal/router/`
  - SQL logs no longer include values (password hashes, emails)
- added integration tests on a separate `lasintetic_test` database (`go test -short ./...` skips them)
- added login / register / account page in `src-client/`

# 2026-11-26

- created frontend in `src-client/` (React 19 + TypeScript + Tailwind v4, scaffolded with Vite 8)

- setup backend structure in `src/` (Go 1.25 + Gin + GORM + PostgreSQL + JWT + bcrypt)
  - `src/cmd/api/main.go` 
    - entry point: loads config, connects to the DB, wires the handlers, starts Gin, shuts down gracefully
  - `src/internal/config/config.go` 
    - reads and validates env vars (PG_*, PORT, ENV, JWT_*) and builds the DB connection string
  - `src/internal/database/postgres.go`
    - opens the GORM connection to PostgreSQL, sets pool limits and pings at startup
  - `src/internal/apperror/apperror.go`
    - HTTP-agnostic domain errors (invalid, unauthorized, forbidden, not found, conflict, internal) returned by services
  - `src/internal/httpx/response.go` 
    - standard JSON envelope and mapping of apperror kinds to HTTP status codes
    - success: `{"data": ..., "meta": {...}}` (meta only for paginated lists)
    - error: `{"error": {"code": "...", "message": "...", "details": ...}}`
  - `src/internal/middleware/recovery.go`
    - turns panics into a standard JSON 500 response
  - `src/internal/handlers/`
    - `GET /api/health`: reports API status and database reachability
  - `src/internal/models/user.go`
    - GORM `User` entity plus the Role and Position enums, mapped to the `users` table
  - `src/internal/services/` 
    - business-logic layer (sign-ups, waitlist, cost per player)
  - `src/internal/repositories/`
    - data-access layer (all GORM queries go here)- `src-client/` (React 19 + TypeScript + Tailwind v4, scaffolded with Vite 8)