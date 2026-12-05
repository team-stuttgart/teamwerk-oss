# API & Datenbank — Quelle der Wahrheit ist der Code

**Routen:** Die maßgebliche Liste steht in `internal/app/router.go` (`BuildRouter`, nach Auth-Tier gruppiert). Dort nachschlagen statt aus dem Gedächtnis — eine Doku-Kopie würde driften.

**Schema:** Maßgeblich sind die Migrations in `internal/db/migrations/` (`*.up.sql`). Dort die Tabellen/Spalten/CHECK-Constraints lesen.

## Namens- & Sprachkonvention

- **Backend-API-Routen: englisch**, lowercase/kebab-case, generische REST-Struktur `/api/{resource}/{id}/{action}` (z.B. `/api/members/{id}/bank-details`). Bestehende deutsche Ausnahmen (`/api/mitfahrgelegenheiten`) nicht als Vorbild nehmen.
- **Frontend-Routen (`App.tsx`, sichtbare Pfade): deutsch** (z.B. `/admin/saisons`, `/admin/beitragslauf`).
- Alle Frontend-API-Calls relativ zu `/api/` (Prefix in `lib/api.ts`: `baseURL: '/api'`).

## Auth-Tiers (wo gehört eine neue Route hin?)

| Tier | Zugriff |
|---|---|
| Public | Login, Register, Passwort-Reset, Beitrittsantrag, Downloads |
| Authenticated | alle Eingeloggten (Profil, Dienstbörse, Spiele, Chat, BWHV-Staffeln: Tabelle/Spielplan/Ranglisten/Spielbericht/Saisonstatistik, …) |
| Trainer + sportliche_leitung | Slots, Anfragen, Training |
| Vorstand (+ Trainer/sL) | Spiele, Kader, Duty-Slots, Saisons (lesen), Venues (CRUD), `/api/practice-groups` (Übungsgruppen) |
| Vorstand | Mitglieder-CRUD, Verein, Teams, Nutzer, Einladungen, Duty-Types/-Templates, H4A-Spielimport (`POST /api/games/import/h4a/preview` + `/apply`), Massen-Dienstregeneration (`POST /api/duty-slots/bulk-regen/preview` + `/apply`), BWHV-Staffel-Katalog (`GET /api/bwhv/staffel-katalog`) und manueller Abruf (`POST /api/staffeln/{id}/poll`) |
| Vorstand + Kassierer | Mitglieder lesen, `PUT /members/{id}/bank-details` (Feld-Whitelist), Fee-Run |
| Admin only | Impersonate |

## Schema-Konventionen (nicht-ableitbar)

- **Geldbeträge in Cent** (z.B. `beitrags_saetze.betrag_eur`).
- **`player_memberships` ist eine View** über `kader_members` — kein direktes INSERT; stattdessen `INSERT INTO kader_members (kader_id, member_id) …`.
- **Beitragslauf-Protokoll ist keine Tabelle**, sondern append-only Textdatei pro Saison unter `BEITRAGSLAUF_DIR` (`./storage/beitragslauf-protokolle`) — ins Backup aufnehmen.
- **Status-Felder** sind CHECK-Constraints (z.B. `members.status`: `aktiv|verletzt|pausiert|ausgetreten|passiv|extern|anwaerter|foerderkind`) — maßgeblich ist die jüngste Migration, die die Tabelle neu aufbaut.
- **`venues.hall_number`** (BWHV-Hallennummer) und **`games.external_id`** (BWHV-Spielnummer) sind die Fremdschlüssel des H4A-Imports (Migration `042`). Beide nullable: `hall_number` mit **Partial-Unique-Index** (`WHERE hall_number IS NOT NULL` — nicht zuordenbare Nicht-BWHV-Orte bleiben NULL), `external_id` **ohne** UNIQUE (manuell angelegte Spiele koexistieren; die Eindeutigkeit prüft der Import fachlich).
- **`venues.latitude`/`longitude`** (Migration `075`, nullable) sind das Ziel des Apple-Karten-Links (`?daddr=lat,lon&dirflg=d`, **ohne** `q`/`name`: Apple behandelt die als Suche, die das Ziel ersetzt). Apple stellt bei jeder Adresssuche eine existierende Hausnummer über die PLZ (Lindenstraße 7, 54321 Musterbach → Nachbarbach/Drittbach); nur Koordinaten landen sicher. **Der Server ermittelt keine Koordinaten selbst** (das frühere Nominatim-Geocoding lieferte für viele Hallen nur die Straßenmitte, bis 1,3 km daneben, und ist entfernt). Quellen: **1.** das Formular (von Hand, z.B. aus Google Maps kopiert; „In Google Maps suchen“ öffnet die Halle), **2.** `hall_coordinates` (Migration `082`, offline mit dem Werkzeug `tools/geo` (`geo -hallen`, siehe dessen README) aus der BWHV-Hallenliste ermittelt, je Hallennummer; gilt nur bei gleicher PLZ und Straße, Straßenvergleich tolerant „Str.“/„Straße“). Import: `POST /api/venues/coordinates/import` (CSV von `geo -hallen`, Spalten `nummer,strasse,plz,lat,lon`, optional `quelle,genauigkeit,pruefen`), überträgt sofort auf passende Orte; der Hallenlisten-Import und ein geleertes Formular nehmen ebenfalls den Hallenpunkt. `venues.coordinates_source` hält die Herkunft (`manual` | `hall_list` | `geocoder`/`legacy` = Bestand vor 082): `manual` wird nie überschrieben, ein unverändert zurückgeschicktes Formular behält die Herkunft. Eine geänderte Adresse verwirft alte Koordinaten. Orte ohne Koordinaten markiert die Admin-Seite (Filter); ihr Apple-Link fällt auf die Textsuche zurück. `venues.geocoded_at` (076) ist seitdem ungenutzt.
- **`members.positions`** (JSON-Liste, erste = Hauptposition) und **`members.throwing_hand`** (Migration `101`) sind das Sportprofil; `members.position` gibt es nicht mehr. Katalog und Schreibweg: `domains/spielerentwicklung.md`.
- **`members.join_date`/`exit_date`** und **`seasons.is_inaugural`** steuern die Beitrags-Halbierung (Migration `014`): `join_date` ist App-Pflichtfeld (DB nullbar), `exit_date` Pflicht bei `status='ausgetreten'`. Regeln: `domains/finanzen.md` (SEPA-Beitragslauf).
- **`bwhv_games` ist kein `games`.** Der Staffel-Spielplan des Verbands (überwiegend fremde Vereine) lebt nur in `bwhv_games`; der Abruf legt **nie** eine `games`-Zeile an, verknüpft wird über `bwhv_games.game_id` ↔ `games.external_id`. `games` hat deshalb **keine Ergebnisspalten**. Details: `domains/bwhv.md`.
- **`result_announcements`** (Migration `090`) ist Idempotenz **und** Feed der Ergebnis-Meldung: eine Zeile je gemeldetem Endstand (`bwhv_game_id UNIQUE`) bzw. je Platzierung (Partial-Unique `staffel_id, team_id`), `notified_at` = Versand beansprucht. `AUTOINCREMENT`, weil `game_result_acks.last_id` ein Wasserstand ist. Details: `domains/bwhv.md`.
- **`kader.staffel`** trägt den Staffelcode (`gClassSname`, z.B. `mB-RL-BW`), nicht die Handball4All-Klassen-ID: die wechselt mit der Saison, der Code nicht. Nur an Kadern mit `kind='team'` (Übungsgruppen → HTTP 409).
- **`user_events`** (Migration `050`, Event-Log) hat **keinen** Fremdschlüssel auf Domänen-Objekte, nur ein Sprungziel `url`, das ins Leere zeigen darf. `category` ist ein `CHECK` über die Kategorien **ohne** `chat` (erweitert in `090` um `ergebnisse_eigene`/`ergebnisse_verein`, zuletzt in `098` um `dienst_einladungen`); eine neue Kategorie braucht eine Migration. Details: `domains/benachrichtigungen.md`.

**SQLite-Verbindungen** (`internal/db/db.go`): WAL, `synchronous=NORMAL` (kein fsync je Commit; nur ein Stromausfall des Hosts kann die letzten Commits kosten), `cache_size` 8 MB und `temp_store=MEMORY` je Verbindung, 16 Verbindungen im Leerlauf. Die Gesamtzahl bleibt unbegrenzt, weil Abfragen in Zeilenschleifen eine zweite Verbindung brauchen. `_txlock=immediate`: jede Transaktion beginnt mit `BEGIN IMMEDIATE`, sonst scheitert eine lesend beginnende Schreib-Transaktion bei gleichzeitigem Schreiber sofort mit `SQLITE_BUSY_SNAPSHOT`.

**iCal-Feed** (`internal/calendar`): reicht `feedPastDays` (365) Tage zurück, nach vorne unbegrenzt. Tests stellen die Uhr fest (`SetFeedClockForTest` in `main_test.go`), damit feste Testdaten nicht aus dem Fenster fallen. Jedes VEVENT trägt `SEQUENCE` aus `games.revision`/`training_sessions.revision` und `DTSTAMP`/`LAST-MODIFIED` aus `COALESCE(updated_at, created_at)`. Beide pflegen **Trigger** (Migration `094`, auch auf `game_lineup`), kein Go-Code. Baut eine spätere Migration `games`, `training_sessions` oder `game_lineup` neu auf (CREATE … / INSERT … SELECT / DROP / RENAME), muss sie die `*_kalender_revision`-Trigger neu anlegen, sonst sehen Kalender-Apps Änderungen wieder nicht (`TestFeed_NachtraeglichAufgestellt_ErhoehtSequence` fällt dann).

## Paginierung

`GET /api/members` und `GET /api/users`: `?search=&limit=50&offset=0` → `{ items: [...], total: N }`. Frontend: serverseitige Suche (auf Mobile `sticky top-0 z-10`) + „Mehr laden"-Button, kein clientseitiges `filter()`.
