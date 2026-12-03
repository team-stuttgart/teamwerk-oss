# Design: Spielerentwicklung

## Context

- **Vorbild Coachboard** (Einzel-HTML + Firestore, außerhalb des Repos): Sammlungen `players`, `evaluations` (`playerId`, `roundId`, `trainer`, `scores{Kompetenz→1..10}`, `notes`, `goal`), `rounds` (`title`, `date`, `status`). Kompetenzen als Konstante `SKILLS`, Trainer als feste Namensliste, Rundenpflege nur durch einen Admin. Übernommen wird das fachliche Modell, nicht der Code und keine Daten (das Original enthält echte Namen).
- **TeamWERK** kennt Kader je Saison (`kader`, `kader_members`, `kader_extended_members`, `kind='team'|'practice'`), den Stab mit Rechten (`kader_staff_rights`, `appdb.StaffOf`), Rechte-Blöcke mit `claims.Can`/`CanAny`/`CanInKader`, Live-Updates über `hub` und Spielerstatistik aus Spielberichten (`spieler-saisonstatistik`).
- Vorbilder für einen neuen Block samt Seed und Domänen-Package: Change `kinderschutz-nachweise` (Migration `096`), Zugriff über aktive Saison: `internal/trainingdiary/access.go`.
- Höchste Migration ist `098`.

## Goals / Non-Goals

**Goals:**
- Kompetenzen sind Daten des Vereins, nicht Code. Historie bleibt stabil, wenn sich das Profil ändert.
- Bewertende sind Konten, nicht Namen; jeder schreibt nur seine eigene Spalte.
- Zugriff ausschließlich über den Block `spielerentwicklung`, ohne Funktionsnamen im Code.
- Ein Domänen-Package ohne Querimporte.

**Non-Goals:** mehrere Profile (Torhüter o. ä.), einstellbare Skala, Freigabe an Spieler/Eltern als eigene Funktion, Übungsgruppen, Benachrichtigungen, Export, Import aus dem Coachboard, Löschfristen.

## Decisions

### D1 — Datenmodell (Migration `099_spielerentwicklung`)

```sql
CREATE TABLE competencies (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  label TEXT NOT NULL CHECK (length(label) BETWEEN 1 AND 60),
  description TEXT NOT NULL DEFAULT '',
  sort_order INTEGER NOT NULL,
  archived_at DATETIME NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE UNIQUE INDEX ux_competencies_label_active ON competencies(lower(label)) WHERE archived_at IS NULL;

CREATE TABLE development_rounds (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  kader_id INTEGER NOT NULL REFERENCES kader(id) ON DELETE CASCADE,
  title TEXT NOT NULL, held_on TEXT NOT NULL,           -- "2006-01-02"
  status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
  created_by INTEGER NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  closed_at DATETIME NULL);
CREATE INDEX idx_development_rounds_kader ON development_rounds(kader_id);

CREATE TABLE development_round_competencies (           -- eingefrorenes Profil
  round_id INTEGER NOT NULL REFERENCES development_rounds(id) ON DELETE CASCADE,
  competency_id INTEGER NOT NULL REFERENCES competencies(id),   -- RESTRICT: 409 beim Löschen
  sort_order INTEGER NOT NULL,
  PRIMARY KEY (round_id, competency_id));

CREATE TABLE development_assessments (                  -- eine Spalte je Bewertendem
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  round_id INTEGER NOT NULL REFERENCES development_rounds(id) ON DELETE CASCADE,
  member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
  rater_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  observation TEXT NOT NULL DEFAULT '', next_goal TEXT NOT NULL DEFAULT '',
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (round_id, member_id, rater_user_id));
CREATE INDEX idx_development_assessments_member ON development_assessments(member_id);

CREATE TABLE development_scores (
  assessment_id INTEGER NOT NULL REFERENCES development_assessments(id) ON DELETE CASCADE,
  competency_id INTEGER NOT NULL REFERENCES competencies(id),
  score INTEGER NOT NULL CHECK (score BETWEEN 1 AND 10),
  PRIMARY KEY (assessment_id, competency_id));

CREATE TABLE player_development_profiles (
  member_id INTEGER PRIMARY KEY REFERENCES members(id) ON DELETE CASCADE,
  positions TEXT NOT NULL DEFAULT '[]',                 -- JSON-Array, ≤ 3, Werte aus fester Liste
  throwing_hand TEXT NOT NULL DEFAULT '' CHECK (throwing_hand IN ('','rechts','links','beidseitig')),
  strengths TEXT NOT NULL DEFAULT '', development_areas TEXT NOT NULL DEFAULT '', current_goal TEXT NOT NULL DEFAULT '',
  updated_by INTEGER NULL REFERENCES users(id) ON DELETE SET NULL,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP);
```

Dazu die sieben Startkompetenzen (`sort_order` 1–7) und der Block-Seed nach Muster `096`:
`INSERT INTO club_function_permissions (function_id, block, level) SELECT p.function_id, 'spielerentwicklung', 'write' FROM club_function_permissions p WHERE p.block = 'training' AND p.level = 'write' AND NOT EXISTS (…)`. Der Geltungsbereich steckt in der Funktion selbst, deshalb keine Einschränkung auf `scope`.

- **Bewertender = `users.id`**, nicht `members.id`: Rechte hängen am Konto, und ein Admin ohne Mitglied darf ebenfalls bewerten. Der Anzeigename kommt wie überall über das verknüpfte Mitglied, sonst `users.name`. Ein geschlossenes Konto erscheint mit seinem pseudonymisierten Namen, die Werte bleiben.
- **Bewertung zweigeteilt** (Kopf + Werte) statt JSON-Spalte: Durchschnitte rechnet SQL (`AVG(score)` gruppiert nach Kompetenz), und der FK auf `competencies` macht das 409 beim Löschen ohne Zusatzprüfung möglich.
- **Eingefrorene Kompetenzen nur als IDs** mit eigener Reihenfolge, die Bezeichnung kommt live aus `competencies`. So korrigiert eine Umbenennung (Tippfehler) auch alte Runden, ein Archivieren entfernt aber nichts. Alternative „Bezeichnung mitkopieren“ verworfen: zwei Wahrheiten für dieselbe Kompetenz.
- **Positionen als JSON-Text** am Profil statt Zwischentabelle: höchstens drei Werte aus einer festen Liste, nie Abfragekriterium. `members.position` bleibt unangetastet (Stammdaten, Freitext), das Entwicklungsprofil ist trainerintern.
- **Entwicklungsprofil je Mitglied, nicht je Kader:** es wandert mit dem Spieler in die nächste Saison.

### D2 — Rechte-Block

Katalog-Eintrag `{Spielerentwicklung, "Spielerentwicklung", HasRead: true, TeamCapable: true, SensitiveFrom: Read}` am Ende der Liste. `rights.Seed`: `trainer` und `sportliche_leitung` bekommen `Spielerentwicklung: Write` (deckungsgleich mit der Migration, `TestSeed_EntsprichtMigrationen`). Personas und `web/src/test/personaRights.generated.json` nachziehen.

Capabilities in `internal/policy/rules.go`: `player_development_read` (`CanAny(read)`), `player_development_write` (`CanAny(write)`), `competencies_manage` (`Can(write)`, vereinsweit). Nav-Eintrag „Spielerentwicklung“ → `/spielerentwicklung` bei `CanAny(read)`.

Risiko Tokengröße: ein 20. Block vergrößert `perm`/`tk`. `TestToken_Groesse` (Grenze 1280 Byte) wird mitgeprüft. Reißt er, ist das eine Entscheidung des Nutzers (wie beim 19. Block), keine stille Anhebung.

### D3 — Zugriff (`internal/development/access.go`)

- `kaderAccess(claims, kaderID, level)`: `claims.CanInKader(spielerentwicklung, level, kaderID)`. Der Kader muss existieren und `kind='team'` sein; sonst 404 (bzw. 409 beim Anlegen einer Runde für eine Übungsgruppe, damit die Ursache erkennbar ist, aber erst **nach** bestandener Rechteprüfung, Gotcha „Validierung vor Autorisierung“).
- `memberAccess(claims, memberID, level)`: `claims.Can(level)` vereinsweit **oder** es gibt einen Kader der aktiven Saison (`seasons.is_active=1`), dem das Mitglied über `kader_members` oder `kader_extended_members` angehört und für den `CanInKader(level)` gilt. Die Kader-IDs dafür liefert eine SQL-Abfrage, die Rechteprüfung läuft in Go über das Token (keine `StaffOf`-SQL nötig, da `CanInKader` die Kaderliste im Token kennt). Wie beim Trainingstagebuch entzieht ein Kaderwechsel den Zugriff ohne Nachpflege.
- Runden-Objektrouten laden `kader_id` der Runde und prüfen dann `kaderAccess`; fremde Runde → 404.
- Alle Fehler über `httpx.WriteError`, Domänen-Codes als Literale: `round_closed` (409), `competency_in_use` (409), `competency_duplicate` (409), `no_competencies` (409), `practice_group` (409).

### D4 — Routen

| Route | Router-Tier | Prüfung im Handler |
|---|---|---|
| `GET /api/competencies` (`?archived=1`) | `RequirePermission(spielerentwicklung, read)` | – |
| `POST /api/competencies` | `RequireClubPermission(spielerentwicklung, write)` | Länge, Duplikat → 409 |
| `PUT /api/competencies/order` | `RequireClubPermission(…, write)` | Liste = genau alle nicht archivierten IDs, sonst 400 |
| `PUT /api/competencies/{id}` | `RequireClubPermission(…, write)` | `label`, `description`, `archived`; 404 |
| `DELETE /api/competencies/{id}` | `RequireClubPermission(…, write)` | FK-Verletzung → 409 `competency_in_use` |
| `GET /api/player-development/kader` | `RequirePermission(…, read)` | Kader der aktiven Saison (`?season_id=` optional), gefiltert per `CanInKader(read)`, mit Spielerzahl und Zahl offener Runden |
| `GET /api/kader/{id}/development-rounds` | `RequirePermission(…, read)` | `kaderAccess(read)`; liefert auch die Kaderspieler (Reiter „Spieler“) |
| `POST /api/kader/{id}/development-rounds` | `RequirePermission(…, write)` | `kaderAccess(write)`; friert Kompetenzen in einer Transaktion ein |
| `GET /api/development-rounds/{id}` | `RequirePermission(…, read)` | Runde, Kompetenzen, Spieler mit Bewertungszahl und Gesamtdurchschnitt, `can_write` |
| `PUT /api/development-rounds/{id}` | `RequirePermission(…, write)` | `title`, `held_on`, `status` (`closed_at` setzen/leeren) |
| `DELETE /api/development-rounds/{id}` | `RequirePermission(…, write)` | `RowsAffected` |
| `GET /api/development-rounds/{id}/players/{memberId}` | `RequirePermission(…, read)` | Spieler im Kader, sonst 404; alle Spalten + Durchschnitte |
| `PUT /api/development-rounds/{id}/players/{memberId}/assessment` | `RequirePermission(…, write)` | eigene Spalte (Upsert über `UNIQUE`), Werte ersetzen; leer → Spalte löschen; geschlossen → 409 |
| `GET /api/members/{id}/development` (`?rater=<userId>`) | Authenticated | `memberAccess(read)`, sonst 404 |
| `PUT /api/members/{id}/development-profile` | Authenticated | `memberAccess(write)`; read-only → 403, kein Zugriff → 404 |

Die Mitglieder-Routen liegen im Authenticated-Tier, damit ein Fremder 404 statt 403 bekommt (Objektrechte-Matrix). Jede Mutation broadcastet `player-development`; der Payload ist nur der Event-Name, gefiltert wird beim erneuten Laden durch die Rechteprüfung. Neue `{id}`-Routen bekommen Fixtures in `internal/permissions/object_matrix_test.go`.

### D5 — Aggregation

- Je Spieler und Runde: `AVG(score)` je Kompetenz über alle Bewertenden; Gesamtdurchschnitt = Mittel der Kompetenz-Durchschnitte, die einen Wert haben (nicht Mittel aller Einzelwerte, sonst zählt ein Bewertender mit mehr ausgefüllten Feldern stärker). Rundung erst in der Anzeige (eine Nachkommastelle, Komma).
- Verlauf: eine Abfrage über `development_assessments` des Mitglieds, gruppiert nach Runde, sortiert nach `held_on`, `id`; mit `?rater=` nur dessen Werte.
- Kompetenzprofil: jüngste Runde mit `status='closed'`, in der der Spieler Werte hat; Reihenfolge der Runde.
- Vergleich der Bewertenden: je `rater_user_id` Anzahl Bewertungen mit Werten und Mittel der Gesamtdurchschnitte.
- Berechnung in einer reinen Go-Funktion (`aggregate.go`) über geladene Zeilen, mit Tabellen-Tests; Datenmengen sind klein (ein Kader, wenige Runden).

### D6 — Frontend

- `SpielerentwicklungPage.tsx` (lazy, `/spielerentwicklung`): `PageHeader` mit Kaderwahl (`Select`), Tabs „Runden“, „Spieler“, „Kompetenzen“ (nur mit `competencies_manage`).
  - **Runden:** Liste mit Status-`Stamp`, „Neue Runde“ (Header-Control, nur `player_development_write`), Abschließen/Öffnen/Bearbeiten/Löschen im `ActionMenu`; Löschen bestätigt wie auf den übrigen Seiten per `window.confirm` (nennt die Zahl der Bewertungen).
  - **Runde geöffnet:** Spielerliste mit „n Bewertungen“ und Ø; Auswahl öffnet die Matrix: Zeilen = Kompetenzen, Spalten = Bewertende + eigene Spalte (`Select` 1–10, nur offen bearbeitbar) + Ø; darunter Beobachtung und nächstes Ziel der eigenen Spalte, die der anderen lesend. Auf Mobile eine Karte je Kompetenz statt Tabelle.
  - **Spieler:** Kader-Spielerliste mit Hauptposition und letztem Ø, Link zur Detailseite.
  - **Kompetenzen:** Liste mit Umbenennen/Beschreibung (`EditModal`), Hoch/Runter (`ChevronUp`/`ChevronDown`), Archivieren/Wiederherstellen, Löschen (409 → Hinweis „wird verwendet, bitte archivieren“).
- `SpielerEntwicklungDetailPage.tsx` (lazy, `/spielerentwicklung/spieler/:memberId`): Entwicklungsprofil (bearbeitbar mit `can_write`), Verlaufsdiagramm als SVG (Linie über Runden, Skala 1–10, Farben ausschließlich `var(--color-brand-*)`, offene Runden gestrichelt), Filter Bewertender, Kompetenzbalken der letzten abgeschlossenen Runde, Vergleichschips, Beobachtungsliste.
- `useLiveUpdates(e => e === 'player-development' && reload())` auf beiden Seiten. Nur `components/ui` und Konstanten; Icons aus `lucide-react`. Fehlercodes in `web/src/lib/errors.ts`.

## Risks / Trade-offs

- [Sensible Einschätzungen über Minderjährige] → Block sensibel ab `read`, nur Admin vergibt ihn; keine Push-Texte, kein Export; Lesen nur im eigenen Kader der aktiven Saison oder vereinsweit. Eine Löschfrist (etwa nach Austritt) ist ein Folge-Change; bis dahin löscht das Entfernen des Mitglieds per CASCADE.
- [Trainer der Vorsaison verliert Zugriff] → gewollt (wie Trainingstagebuch); vereinsweite Leser (sportliche Leitung) behalten den Überblick.
- [Kader ändert sich nach Rundenende] → Bewertungen ehemaliger Kaderspieler bleiben gespeichert und im Verlauf des Spielers sichtbar; die Rundenansicht zeigt nur die aktuellen Kaderspieler. Akzeptiert, weil Runden üblicherweise innerhalb einer Saison laufen; die Spec beschreibt das Verhalten.
- [Tokengröße] siehe D2.
- [Löschen einer Runde mit Bewertungen] → Bestätigungsdialog nennt die Zahl der Bewertungen; keine Wiederherstellung.
