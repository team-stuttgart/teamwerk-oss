# API and database — the code is the source of truth

**Routes:** The authoritative list is in `internal/app/router.go` (`BuildRouter`, grouped by auth tier). Look it up there instead of relying on memory — a copy in the docs would drift.

**Schema:** The migrations in `internal/db/migrations/` (`*.up.sql`) are authoritative. Read tables, columns and CHECK constraints there.

## Naming and language

- **Backend API routes: English**, lowercase/kebab-case, generic REST structure `/api/{resource}/{id}/{action}` (e.g. `/api/members/{id}/bank-details`). Do not take existing German exceptions (`/api/mitfahrgelegenheiten`) as a model.
- **Frontend routes (`App.tsx`, visible paths): German** (e.g. `/einstellungen/finanzen`, `/beitragslauf`).
- All frontend API calls are relative to `/api/` (prefix in `lib/api.ts`: `baseURL: '/api'`).

## Auth tiers (where does a new route belong?)

The tiers are expressed as permission blocks, not role names. The table shows who gets through with the seed:

| Tier | Access |
|---|---|
| Public | login, register, password reset, membership request, downloads |
| Authenticated | everyone signed in (profile, duty board, games, chat, BWHV divisions: table/fixtures/rankings/match report/season statistics, …) |
| Coach + sporting director | slots, requests, training |
| Board (+ coach/sporting director) | games, squads, duty slots, seasons (read), venues (CRUD), `/api/practice-groups` |
| Board | member CRUD, club, teams, users, invitations, duty types/templates, H4A fixture import (`POST /api/games/import/h4a/preview` + `/apply`), bulk duty regeneration (`POST /api/duty-slots/bulk-regen/preview` + `/apply`), BWHV division catalogue (`GET /api/bwhv/staffel-katalog`) and manual polling (`POST /api/staffeln/{id}/poll`) |
| Board + treasurer | read members, `PUT /members/{id}/bank-details` (field whitelist), fee run |
| Admin only | impersonate |

## Schema conventions (not derivable)

- **Amounts in cents** (e.g. `beitrags_saetze.betrag_eur`).
- **`player_memberships` is a view** over `kader_members` — no direct INSERT; use `INSERT INTO kader_members (kader_id, member_id) …`.
- **The fee-run log is not a table** but an append-only text file per season under `BEITRAGSLAUF_DIR` (`./storage/beitragslauf-protokolle`) — include it in the backup.
- **Status fields** are CHECK constraints (e.g. `members.status`: `aktiv|verletzt|pausiert|ausgetreten|passiv|extern|anwaerter|foerderkind`) — the latest migration that rebuilds the table is authoritative.
- **`venues.hall_number`** (BWHV hall number) and **`games.external_id`** (BWHV match number) are the foreign keys of the H4A import (migration `042`). Both nullable: `hall_number` with a **partial unique index** (`WHERE hall_number IS NOT NULL` — venues outside BWHV stay NULL), `external_id` **without** UNIQUE (manually created games coexist; the import checks uniqueness itself).
- **`venues.latitude`/`longitude`** (migration `075`, nullable) are the target of the Apple Maps link (`?daddr=lat,lon&dirflg=d`, **without** `q`/`name`: Apple treats those as a search that replaces the target).
  - In every address search, Apple ranks an existing house number above the postcode (Lindenstraße 7, 54321 Musterbach → a neighbouring village); only coordinates arrive safely.
  - **The server never determines coordinates itself** (the former Nominatim geocoding returned only the middle of the street for many halls, up to 1.3 km off, and was removed). Sources: **1.** the form (by hand, e.g. copied from Google Maps), **2.** `hall_coordinates` (migration `082`, determined offline with `tools/geo` from the BWHV hall list, per hall number; valid only if postcode and street match, street comparison tolerates "Str."/"Straße").
  - Import: `POST /api/venues/coordinates/import` (CSV from `geo -hallen`, columns `nummer,strasse,plz,lat,lon`, optional `quelle,genauigkeit,pruefen`) applies immediately to matching venues; the hall list import and an emptied form use the hall point too.
  - `venues.coordinates_source` keeps the origin (`manual` | `hall_list` | `geocoder`/`legacy` = data from before 082): `manual` is never overwritten; a form sent back unchanged keeps its origin. A changed address discards old coordinates. Venues without coordinates are marked on the admin page (filter); their Apple link falls back to text search. `venues.geocoded_at` (076) has been unused since.
- **`members.positions`** (JSON list, first = main position) and **`members.throwing_hand`** (migration `101`) are the sport profile; `members.position` no longer exists. Catalogue and write path: `domains/spielerentwicklung.md`.
- **`members.join_date`/`exit_date`** and **`seasons.is_inaugural`** control halving of fees (migration `014`): `join_date` is mandatory in the app (nullable in the DB), `exit_date` mandatory for `status='ausgetreten'`. Rules: `domains/finanzen.md`.
- **`bwhv_games` is not `games`.** The association's division fixtures (mostly other clubs) live only in `bwhv_games`; polling **never** creates a `games` row; they are linked via `bwhv_games.game_id` ↔ `games.external_id`. `games` therefore has **no result columns**. Details: `domains/bwhv.md`.
- **`result_announcements`** (migration `090`) is both idempotency **and** the feed of result notifications: one row per announced final score (`bwhv_game_id UNIQUE`) or per ranking (partial unique `staffel_id, team_id`), `notified_at` = sending claimed. `AUTOINCREMENT` because `game_result_acks.last_id` is a high-water mark. Details: `domains/bwhv.md`.
- **`kader.staffel`** holds the division code (`gClassSname`, e.g. `mB-RL-BW`), not the Handball4All class ID: the ID changes with the season, the code does not. Only on squads with `kind='team'` (practice groups → HTTP 409).
- **`user_events`** (migration `050`, event log) has **no** foreign key to domain objects, only a target `url` that may lead nowhere. `category` is a `CHECK` over the categories **without** `chat` (extended in `090` with `ergebnisse_eigene`/`ergebnisse_verein`, last in `098` with `dienst_einladungen`); a new category needs a migration. Details: `domains/benachrichtigungen.md`.

**SQLite connections** (`internal/db/db.go`): WAL, `synchronous=NORMAL` (no fsync per commit; only a power failure of the host can cost the last commits), `cache_size` 8 MB and `temp_store=MEMORY` per connection, 16 idle connections. The total stays unlimited because queries inside row loops need a second connection. `_txlock=immediate`: every transaction starts with `BEGIN IMMEDIATE`; otherwise a write transaction that begins by reading fails immediately with `SQLITE_BUSY_SNAPSHOT` when another writer is active.

**iCal feed** (`internal/calendar`): reaches back `feedPastDays` (365) days, unlimited into the future. Tests fix the clock (`SetFeedClockForTest` in `main_test.go`) so that fixed test data does not drop out of the window. Every VEVENT carries `SEQUENCE` from `games.revision`/`training_sessions.revision` and `DTSTAMP`/`LAST-MODIFIED` from `COALESCE(updated_at, created_at)`. Both are maintained by **triggers** (migration `094`, also on `game_lineup`), not Go code. If a later migration rebuilds `games`, `training_sessions` or `game_lineup` (CREATE … / INSERT … SELECT / DROP / RENAME), it must recreate the `*_kalender_revision` triggers, or calendar apps stop seeing changes (`TestFeed_NachtraeglichAufgestellt_ErhoehtSequence` then fails).

## Pagination

`GET /api/members` and `GET /api/users`: `?search=&limit=50&offset=0` → `{ items: [...], total: N }`. Frontend: server-side search (on mobile `sticky top-0 z-10`) + "Mehr laden" button, no client-side `filter()`.
