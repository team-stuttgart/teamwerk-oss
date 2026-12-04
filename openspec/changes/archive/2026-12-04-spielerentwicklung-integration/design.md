# Design: Spielerentwicklung im Alltag verankern

## Context

Basis ist der archivierte Change `2026-12-04-spielerentwicklung` (Migration `099`,
Block `spielerentwicklung`, `internal/development`). Entschieden: Varianten A, B, C
vom Board „Spielerentwicklung integrieren“. D (Freigabe an Spieler/Eltern) entfällt.

## Goals / Non-Goals

**Goals**
- Trainer finden die Entwicklung dort, wo sie ohnehin arbeiten (Mein Team, Start, Termin).
- Bewertung mit Kontext statt aus der Erinnerung.
- Ein Ort je Spieler für den Stab (Akte), ohne neue Rechte.

**Non-Goals**
- Keine Sicht für Spieler und Eltern, auch nicht auf das eigene Ziel (Variante D).
- Keine Push-Erinnerung „Runde endet“ (bräuchte neue Event-Kategorie; später).
- Keine neue Aggregat-API für die Akte; sie ruft die vorhandenen Endpunkte.

## Decisions

### D1 — Notizen (Migration `100_entwicklungsnotizen`)

```sql
CREATE TABLE development_notes (
  id                  INTEGER PRIMARY KEY,
  member_id           INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
  kader_id            INTEGER NOT NULL REFERENCES kader(id) ON DELETE CASCADE,
  author_user_id      INTEGER REFERENCES users(id) ON DELETE SET NULL,
  training_session_id INTEGER REFERENCES training_sessions(id) ON DELETE SET NULL,
  game_id             INTEGER REFERENCES games(id) ON DELETE SET NULL,
  competency_id       INTEGER REFERENCES competencies(id),
  noted_on            DATE NOT NULL,
  text                TEXT NOT NULL CHECK (length(text) BETWEEN 1 AND 500),
  created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at          DATETIME,
  CHECK (training_session_id IS NULL OR game_id IS NULL)
);
CREATE INDEX idx_development_notes_member ON development_notes(member_id, noted_on);
```

- `kader_id` ist der Kader, in dessen Namen notiert wurde (Rechteprüfung
  `CanInKader(spielerentwicklung, write, kader_id)`); der Spieler muss zum Zeitpunkt
  im Stamm- oder erweiterten Kader sein.
- Ein Termin ist optional; wenn angegeben, muss er zum Kader gehören (sonst 400).
  `noted_on` = Termindatum, sonst heute.
- Kompetenz optional, nicht archiviert (sonst 400). Benutzte Kompetenz bleibt
  über das vorhandene 409 beim Löschen geschützt (die Prüfung zählt Notizen mit).
- Ändern und Löschen nur durch den Autor (wie Bewertungsspalten). Admin nicht ausgenommen.
- **Löschfrist:** Scheduler-Job `development-notes-retention` löscht täglich (über
  `runHourly`-Muster, Tageslauf) Notizen mit `noted_on < date('now','-12 months')`.
  Notizen sind Gedächtnisstütze bis zur nächsten Runde; die Runde selbst hält die
  Beobachtung dauerhaft fest. Gotcha-Doku wird aktualisiert („Keine Löschfrist“ gilt
  dann nur noch für Bewertungen und Profil).

### D2 — Lesen von Notizen und Zielen

`memberAccess` (vorhanden) entscheidet: vereinsweites Lesen oder ein Kader der aktiven
Saison des Spielers mit `spielerentwicklung: read`. Spieler und Eltern haben den Block
nicht → 404. Keine Sonderregel „eigene Daten“.

### D3 — Routen

| Methode | Pfad | Tier |
|---|---|---|
| GET | `/api/members/{id}/development-notes` | Authenticated, Objektprüfung `memberAccess` |
| POST | `/api/members/{id}/development-notes` | `RequirePermission(spielerentwicklung, write)` + `CanInKader` |
| PUT/DELETE | `/api/development-notes/{id}` | `RequirePermission(…, write)`, nur Autor |
| GET | `/api/development-rounds/{id}/players/{memberId}/context` | `RequirePermission(…, read)` + Kader der Runde |
| GET | `/api/training-sessions/{id}/development-goals` | `RequirePermission(…, read)` + Kader des Trainings |

Alle Mutationen broadcasten `player-development` (Audience: Stab des Kaders).

### D4 — Kontext der Matrix

Zeitraum: vom `held_on` der letzten **abgeschlossenen** Runde desselben Kaders vor
dieser Runde (sonst Beginn der Saison des Kaders) bis heute bzw. bis `held_on` der
Runde, wenn sie abgeschlossen ist.

```json
{ "since": "2026-09-15", "trainings": { "attended": 18, "total": 21 },
  "games": { "played": 6, "goals": 14 }, "diary": { "sessions": 9, "minutes": 540 },
  "notes": [ { "id": 3, "noted_on": "…", "text": "…", "competency": "…", "author": "…" } ] }
```

- Trainingsbeteiligung aus `training_attendance` über Trainings des Kaders (Anker
  `kader_id`), gleiche Zählweise wie `attendance.GetMemberStats`.
- Spiele/Tore aus `gamestats` (Mitglied-Zuordnung, Saison des Kaders); fehlt die
  Zuordnung, `games: null` und das UI zeigt „keine Spielstatistik“.
- Eigentraining aus `training_diary_entries` des Spielers im Zeitraum — der Stab des
  Kaders darf das Tagebuch ohnehin lesen (Spec `trainingstagebuch-sichtbarkeit`).
- Die Abfragen leben in `internal/development` als SQL; kein Import fremder
  Domänen-Packages (Arch-Test).

### D5 — Startseite

`internal/dashboard` ergänzt `development_rounds: [{round_id, kader_id, kader_name,
title, held_on, own_assessed, players}]` für offene Runden in Kadern, in denen der
Nutzer `spielerentwicklung: write` hat. Die SQL-Abfrage steht als exportierte Funktion
in `internal/development` (`OpenRoundsFor`); Dashboard ist Composition-nah — falls der
Arch-Test den Import verbietet, wandert sie nach `internal/db` als Helfer.

### D6 — Mein Team, Reiter „Entwicklung“

Sichtbar, wenn `user` die Capability `player_development_read` hat und der Kader der
gezeigten Mannschaft in `GET /api/player-development/kader` vorkommt. Inhalt kommt aus
`GET /api/kader/{id}/development-rounds`; dieser Endpunkt liefert je Spieler zusätzlich
`previous_average` (letzte abgeschlossene Runde davor) und `current_goal` (Profil), damit
Trend und Ziel ohne N+1 erscheinen.

### D7 — Menü

Nav-Eintrag `/spielerentwicklung` wechselt die Gruppe auf *Verwaltung* und hängt an
einer neuen Capability `player_development_overview` = `Can(spielerentwicklung, read)`
**vereinsweit**. Die Route selbst bleibt für Trainer erreichbar (Links aus Mein Team,
Start, Akte); `navRoutes` steuert nur das Menü.

### D8 — Spielerakte

- Route `/spieler/:memberId`, Reiter per `?tab=`. Öffnet nur, wenn
  `GET /api/members/{id}/development` 200 liefert; sonst „Kein Zugriff“.
- Reiter Anwesenheit (`/api/members/{id}/attendance-stats`), Statistik
  (`/api/members/{id}/saisonstatistik`), Tagebuch (`/api/members/{id}/training-diary`)
  erscheinen nur bei 200 ihres Endpunkts.
- Überblick: Kennzahlen aus genau diesen Antworten plus aktuelles Ziel; nichts
  darüber hinaus.
- `/spielerentwicklung/spieler/:id` → Redirect auf `/spieler/:id?tab=entwicklung`.

### D9 — Termin-Detail

- Training und Spiel: Abschnitt „Notizen“ für Nutzer mit Schreibrecht im Kader;
  je anwesendem bzw. zugesagtem Spieler „+ Notiz“ (Sheet: Text, optional Kompetenz).
- Training: Abschnitt „Ziele der Anwesenden“ (D3, nur mit Leserecht) vor der Liste.
- Spieler- und Elternsicht des Termins unverändert.

## Risks / Trade-offs

- **Notizfriedhof:** begrenzt durch 500 Zeichen und 12-Monats-Frist.
- **Mein Team wird voller:** Reiter nur für Berechtigte, Spieler sehen ihn nie.
- **Akte bündelt viel:** keine neue Datenquelle; Reiter-ACLs bleiben getrennt.
- **Kontext ungleich verfügbar:** Spielstatistik nur bei BWHV-Zuordnung; UI zeigt das ehrlich.
