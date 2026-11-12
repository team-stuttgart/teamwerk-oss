# Proposal: Änderungen im Kalender-Abo erkennbar machen

## Why

Wird eine Spielerin des erweiterten Kaders nachträglich aufgestellt, ändert der Feed
Titel und Beschreibung des Spiels („nicht aufgestellt“ → „aufgestellt“). Kalender-Apps
übernahmen das teils tagelang nicht: jedes VEVENT trug nur `DTSTAMP` aus `created_at`,
kein `SEQUENCE` und kein `LAST-MODIFIED`. Für Apps, die eine neue Fassung an diesen
Feldern erkennen, sah der Termin unverändert aus. Dasselbe galt für verschobene
Anwurfzeiten, geänderte Treffzeiten und abgesagte Trainings. Außerdem gab der Feed kein
Abrufintervall vor; jede App nahm ihren eigenen Standard.

## What Changes

- **Revisionsstand je Termin:** `games` und `training_sessions` bekommen `revision`
  (zählt nur aufwärts) und `updated_at`. Trigger pflegen beide bei jeder Änderung, die der
  Feed zeigt, und bei jeder Änderung der Aufstellung (`game_lineup`). Der Bestand startet
  einmalig bei Revision 1, damit Apps auch frühere, bisher unsichtbare Änderungen einmal
  übernehmen.
- **Feed:** jedes VEVENT trägt `SEQUENCE:<revision>` und `LAST-MODIFIED`; `DTSTAMP` folgt
  dem Änderungszeitpunkt statt dem Anlagezeitpunkt. Ohne Änderung bleibt der Body gleich.
- **Abrufintervall:** `REFRESH-INTERVAL;VALUE=DURATION:PT1H` und `X-PUBLISHED-TTL:PT1H`.
- Nicht Teil: Dienste (ohne Revisionsstand, `SEQUENCE:0`), Änderungen an Hallen oder
  Kader-Zugehörigkeit, Google Kalender (ignoriert Abrufintervalle, Aktualisierung bleibt
  bei Google).

## Capabilities

### Modified Capabilities
- `ical-feed`: neue Anforderung „Änderungen sind für Kalender-Apps erkennbar“.

## Impact

- **DB:** Migration `094_kalender_revision` (additiv, Down entfernt Spalten und Trigger).
- **Backend:** `internal/calendar` (Abfragen, `renderICal`).
- **Last:** Apps, die das Intervall beachten, fragen höchstens stündlich ab.
