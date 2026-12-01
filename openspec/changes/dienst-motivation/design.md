# Design: Dienst-Motivation

## Context

- **Dienst-Bilanz:** `dutyfairness.Compute(ctx, db, seasonID)` liefert je Stammkader-
  Position (Mitglied × Team) `Geleistet` und `Vorhersage` sowie je Team das `Soll`
  (Gesamtsumme der Slots / Spieleranzahl). Zuweisungen hängen an `user_id`, die Zurechnung
  zum Kind ist eine Regel im Snapshot.
- **Vorbild Ergebnis-Meldung:** Erkennen im Cron-Prozess, Versand über `notify.Send`
  (synchron, `syncNotifyAllowlist`), Anzeige als Sheet in `AppShell` über einen Feed, den
  der Client beim Start, bei Fokus und bei Push-Nachricht des Service Workers abfragt.
- **Funktionsschlüssel sind Daten.** Prüfungen laufen über Blöcke oder Eigenschaften, nie
  über Namen im Code (`TestNoClubFunctionNamesInCode`).
- **Höchste Migration ist `097`.**

## Goals / Non-Goals

**Goals:**
- Familien unter der Schwelle konkret und freundlich zu einem freien Dienst einladen.
- Höchstens eine Einladung je Konto und Mindestabstand, abschaltbar für Nutzer und Verein.
- Ein Danke nach dem Eintragen.
- Beide Oberflächen (klassisch mit und ohne Eckfahne, matchday) und Instanz-Branding nur
  über `brand-*`-Tokens.

**Non-Goals:**
- Mails, Ranglisten oder persönliche Zahlen in der Einladung.
- Einladungen für Aushilfe im erweiterten Kader (kein Soll) oder Übungsgruppen.
- Wochenrückblick (Variante D), auf dem Board verworfen.

## Decisions

### D1 Eigenes Domain-Package `internal/dutynudge`
Lauf, Feed, Antwort und Einstellungen liegen zusammen. Es importiert nur Foundation
(`dutyfairness`, `notify`, `push`, `httpx`, `auth`, `hub`, `timez`, `db`). Der Claim selbst
bleibt in `duties`: das Frontend trägt über `POST /api/duty-board/{slotId}/claim` ein und
meldet danach `accepted`. So gibt es keinen zweiten Schreibweg für Zuweisungen.

### D2 Tabelle `duty_nudges`
```sql
CREATE TABLE duty_nudges (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind         TEXT NOT NULL CHECK (kind IN ('teamziel','einladung','countdown')),
  team_id      INTEGER REFERENCES teams(id) ON DELETE CASCADE,
  game_id      INTEGER REFERENCES games(id) ON DELETE CASCADE,
  slot_id      INTEGER REFERENCES duty_slots(id) ON DELETE SET NULL,
  day          TEXT,              -- YYYY-MM-DD (Countdown: der Spieltag)
  dedup_key    TEXT NOT NULL,
  created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  seen_at      DATETIME,
  response     TEXT CHECK (response IN ('accepted','declined')),
  responded_at DATETIME,
  UNIQUE (user_id, dedup_key)
);
```
Die Zeile ist Mindestabstand (jüngstes `created_at` je Konto), Idempotenz
(`dedup_key` je Anlass, `INSERT OR IGNORE`) und Feed (`seen_at IS NULL`). Der Inhalt der
Karte wird beim Lesen live gerechnet (freie Plätze ändern sich bis zum Öffnen).

### D3 Empfänger
1. Aktive Saison, Snapshot der Dienst-Bilanz.
2. Position unter Schwelle: `Soll > 0` und `Geleistet + Vorhersage < Schwelle% × Soll`.
3. Konten der Position: das eigene Konto des Mitglieds und die Eltern (`family_links`),
   neuer Zugriff `Snapshot.AccountsOf(memberID)`.
4. Nur Konten mit `can_login = 1` und `closed_at IS NULL`.
5. Ausgenommen, wenn das eigene Mitglied des Kontos eine Funktion aus der Liste
   `dienst_motivation_ausgenommen` trägt (`member_club_functions`). Die Liste ist Daten
   (Funktionsschlüssel in `system_settings`), kein Name im Code. Seed: Trainer, Vorstand,
   sportliche Leitung, Spieler.
6. Mindestabstand: kein `duty_nudges`-Eintrag des Kontos in den letzten N Tagen.

Ein Konto mit mehreren Positionen unter der Schwelle sammelt deren Teams.

### D4 Varianten und Auswahl
Kandidaten je Konto (nur aktivierte Varianten), jeweils mit passendem freien Dienst:
freie Plätze (`slots_filled < slots_total`), Zielgruppe leer oder mit `eltern`, Slot
gehört zum Spiel bzw. Team des Kontos oder ist generisch an einem Spiel des Teams.

| Variante | Auslöser | Dedup-Schlüssel |
|---|---|---|
| Einladung | Heimspiel eines Teams in 3–6 Tagen mit freiem Dienst. Gewählt wird der Dienst mit Anleitung, dann der kürzeste, dann der früheste | `einladung:game:<id>` |
| Countdown | Spieltag in 2–3 Tagen mit Heimspiel eines Teams und freiem Dienst | `countdown:<datum>` |
| Teamziel | ≥ 50 % der Slots des Teams in der Saison vergeben und freier Dienst in den nächsten 21 Tagen | `teamziel:<team>:<ISO-Woche>` |

Modus **gezielt**: die erste anwendbare in der Reihenfolge Einladung → Countdown →
Teamziel (die konkreteste zuerst). Modus **zufällig**: gleichverteilt unter den
anwendbaren (`rand` injizierbar für Tests).

### D5 Lauf
`dutynudge.SchedulerJob(db, cfg)` läuft bei jedem Cron-Tick, arbeitet aber nur, wenn die
Funktion an ist, die Ortszeit zwischen 17 und 20 Uhr liegt und der Tagesmarker
`dienst_motivation_lauf` heute noch nicht gesetzt ist (atomar wie der Kinderschutz-
Löschlauf). Je Konto höchstens eine Einladung: `INSERT OR IGNORE`, und nur bei neuer Zeile
`notify.Send(..., "dienst_einladungen", title, body, "/", NoEmail())`. Der Cron-Prozess
sendet synchron (Eintrag in `syncNotifyAllowlist`).

### D6 Feed und Antwort
`GET /api/duty-nudges/pending`: eigene Einladungen mit `seen_at IS NULL`, höchstens 7 Tage
alt, nur bei Anzeige-Schalter an. Je Einladung live: Mannschaft (Langname), Spiel (Datum,
Zeit, Gegner, Ort), bis zu drei freie passende Dienste (`slot_id`, Diensttyp, Zeit,
Stunden, Anleitung ja/nein) und je nach Variante Fortschritt (vergeben/gesamt).
Einladungen ohne freien Dienst fallen weg. Dazu `thanks` (Zahl der Kinder der Mannschaft
mit mindestens einem Dienst) und `thanks_enabled`.

`POST /api/duty-nudges/{id}/respond {response: accepted|declined|seen}` setzt `seen_at`
und bei accepted/declined `response`; fremde oder unbekannte ID → 404. Broadcast
`duty-nudges` an den eigenen Nutzer, damit andere Geräte das Sheet schließen.

### D7 Einstellungen
`system_settings`: `dienst_motivation_aktiv` (0/1, Default 0), `_varianten` (CSV),
`_modus` (`gezielt|zufall`), `_schwelle` (10–100, Default 60), `_abstand_tage` (7–60,
Default 14), `_danke` (0/1, Default 1), `_ausgenommen` (JSON-Liste von Schlüsseln).
`GET` liefert die Werte, die aktiven Vereinsfunktionen als Optionen und eine Vorschau
(`candidates`: Konten unter der Schwelle nach Ausnahmen, ohne Abstand und Varianten).
`PUT` validiert (unbekannte Variante oder Funktion → 400) und broadcastet
`duty-nudge-settings`.

### D8 Oberfläche
`DutyNudgeModal` nutzt `Sheet`/`Button`. Die Karten tragen eigene Marker
(`ui-nudge-card`, `ui-nudge-headline`, `ui-nudge-big`, `ui-nudge-bar`, `ui-nudge-dots`).
Klassisch: Ink-Fläche wie die Ergebnis-Karte. Matchday: Akzent-Fläche mit
Spielfeldlinien, Display-Schrift kursiv, wie `ui-result-card` (Regeln in
`matchday.css`). Die Eckfahne kommt über `MODAL` (`kachel`) von selbst. Dienste stehen als
Zeilen mit `DayBlock` und `data-type`. Das Sheet erscheint erst, wenn kein
Ergebnis-Modal und kein Changelog offen ist, damit nichts gestapelt wird.

## Risks / Trade-offs

- **Früh in der Saison liegen viele unter der Schwelle**, weil das Soll alle Slots der
  Saison zählt. Gegenmittel: Einladung nur mit konkretem Dienst, Mindestabstand, Default aus.
- **Zufallsmodus** ist schwer reproduzierbar, darum injizierbarer Zufall in den Tests.
- **Eltern mit eigenem Mitglied ohne Kader** werden über das Kind erfasst, nicht über sich.
