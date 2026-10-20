## Why

Trainingsspiele haben keinen offiziellen Spielbericht (kein BWHV). Ergebnis, Torfolge und Strafen gehen verloren, und die Spiele verfälschen Auswertungen, weil sie wie Verbandsspiele zählen. Der Verein will sie beim Anlegen kennzeichnen und mit einer optionalen Anzeigetafel festhalten, die der Zeitnehmer bedient.

## What Changes

- **Trainingsspiel-Kennzeichen:** `games.is_training` (0/1, Default 0), im Formular wählbar. Ein Trainingsspiel bleibt ein normales Spiel (Heim/Auswärts, Gegner, Zusagen, Dienste, Video-Dienst). `event_type` bleibt unverändert (`generisch` heißt „Sonstiges“ und ist kein Spiel).
- **Keine Auswertung:** Trainingsspiele zählen nicht in Anwesenheits-/Mitgliedsstatistik, Dienst-Bilanz und -Fairness, Spiel-Zählungen im Dashboard. Ein Arch-Test hält das fest.
- **Anzeigetafel:** Je Trainingsspiel optional ein Scoreboard mit frei konfigurierbaren Spielabschnitten (Name + Minuten, beliebig viele), Toren, 7m (getroffen / nicht getroffen), Gelber Karte, 2-Minuten-Strafe, Roter und Blauer Karte, Timeout, Spieluhr und Rückgängig. Mannschaften sind aus dem Termin vorbelegt und änderbar.
- **Bedienung über Dienst:** `duty_types.grants_scoreboard` (Vorbild `grants_video_upload`). Wer für das Spiel einen solchen Dienst trägt (Zeitnehmer), bedient die Tafel; Trainer und Admin dürfen notfalls ebenfalls. Genau ein Bediener gleichzeitig (Schreibsperre, Übernahme möglich).
- **Lesesicht:** Alle anderen sehen auf `/termine/spiel/{id}` den aktuellen Stand live (SSE). Die Karte steht dort, wo bei Verbandsspielen der Spielbericht steht.
- **Abschluss:** Ab dem Tag nach `games.date` ist die Tafel serverseitig schreibgeschützt.
- Kein Push/Chat des Endstands.

## Capabilities

### New Capabilities
- `game-scoreboard`: Anzeigetafel für Trainingsspiele (Abschnitte, Ereignisse, Bediener-Sperre, Dienst-Recht, Live-Sicht, Abschluss am Tagesende).

### Modified Capabilities
- `games`: Kennzeichen `is_training` beim Anlegen/Bearbeiten, Ausgabe in der API.
- `attendance-statistics`: Trainingsspiele fließen nicht in Spiel-Auswertungen ein.
- `game-edit-modal`: Schalter „Trainingsspiel“ im Formular.

## Impact

- **DB:** Migration `087_trainingsspiel_scoreboard` (`games.is_training`, `duty_types.grants_scoreboard`, Tabellen `game_scoreboards`, `scoreboard_periods`, `scoreboard_events`).
- **Backend:** `internal/games` (Feld), neues Package `internal/scoreboard` (Routen, Recht, Sperre), `internal/duties` (Diensttyp-Merkmal), Filter `is_training = 0` in `internal/attendance`, `internal/dutyfairness`, `internal/dashboard`, `internal/absences` (nach Inventur), `internal/arch` (Klassifizierung des Packages, Auswertungs-Gate), `internal/app/router.go`.
- **Frontend:** `GameEditModal`, `TermineDetailPage` (Panel statt Spielbericht-Hinweis, Stempel in Kalender/Liste), neue Seite Vollbild-Tafel, Diensttyp-Formular.
- **Nicht betroffen:** BWHV-Spielberichte (`bwhv_games`), Beitragslauf, Rechte-Katalog (kein neuer Block: Recht hängt am Dienst wie beim Video-Upload).
- **Prototyp und Entscheidungen:** vboard `b_1faf029863b2d8bc` (Frames 1–7).
