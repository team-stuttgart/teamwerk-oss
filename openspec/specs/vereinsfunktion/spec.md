# vereinsfunktion Specification

## Purpose

Diese Spezifikation beschreibt die Capability `vereinsfunktion`. (Automatisch normalisiert; Purpose bei Bedarf verfeinern.)

## Requirements

### Requirement: Phantom club functions are rejected

The system SHALL reject any club function value that is not the key of a row in `club_functions`. The former canonical set (`spieler`, `trainer`, `vorstand`, `vorstand_beisitzer`, `kassierer`, `sportliche_leitung`, `medien`) is seeded as rows with these keys; further functions are created at runtime (capability `vereinsfunktion-verwaltung`). The historically-referenced but never-defined function `sportvorstand` is invalid and MUST NOT be checked anywhere in code (backend `HasFunction`, frontend `hasFunction`).

The function `medien` gates Spielbericht-Freigabe via its seeded right `spielberichte: write` (siehe `funktionsrechte`).

#### Scenario: Database rejects sportvorstand insert
- **WHEN** any code attempts `INSERT INTO member_club_functions (member_id, function) VALUES (?, 'sportvorstand')` and no `club_functions` row has key `sportvorstand`
- **THEN** the insert fails with a foreign key error

#### Scenario: Database accepts medien insert
- **WHEN** any code attempts `INSERT INTO member_club_functions (member_id, function) VALUES (?, 'medien')`
- **THEN** the insert succeeds

#### Scenario: Database accepts a runtime-created function
- **WHEN** a function with key `jugendleitung` was created and code inserts it for a member
- **THEN** the insert succeeds

#### Scenario: Backend never queries for sportvorstand
- **WHEN** the codebase is grepped for `HasFunction("sportvorstand")` or equivalent string literal
- **THEN** zero matches are found

#### Scenario: Frontend never queries for sportvorstand
- **WHEN** the frontend codebase is grepped for `hasFunction(user, 'sportvorstand')` or equivalent
- **THEN** zero matches are found

### Requirement: Parent status is not a club function

The system SHALL keep parent status (`is_parent`) as a JWT claim that is derived at login time from the existence of `family_links` rows, and SHALL NOT model `elternteil` as a club function. The key `elternteil` SHALL be reserved: creating a function whose generated or given key is `elternteil` MUST be rejected. Code that needs to check „is this user a parent" MUST read `claims.IsParent`, not a function or a right block.

#### Scenario: Parent user has empty club_functions and is_parent true
- **WHEN** a user has `family_links` rows but no linked member with club functions
- **THEN** the JWT contains no club functions, no rights and `is_parent: true`

#### Scenario: elternteil is never stored as a club function
- **WHEN** anyone tries to create a club function with key `elternteil`, or code inserts `elternteil` into `member_club_functions`
- **THEN** the request is rejected with 400 or the insert fails with a foreign key error

#### Scenario: Backend never checks HasFunction("elternteil")
- **WHEN** the codebase is grepped for `HasFunction("elternteil")` or equivalent
- **THEN** zero matches are found; parent gates use `claims.IsParent` instead

### Requirement: Eigenschaften einer Funktion
Jede Funktion SHALL die Eigenschaften Geltungsbereich (`verein` oder `mannschaft`), „extern erlaubt“, „Leitungsgruppe“, „Chat-Sichtbarkeit als Default“, „zählt als Spieler“ und „Systemfunktion“ tragen.

#### Scenario: Funktion abrufen
- **WHEN** ein Admin `GET /api/club-functions` aufruft
- **THEN** trägt jede Funktion alle sechs Eigenschaften

### Requirement: Fachlogik nutzt Eigenschaften statt Namen
Fachlogik, die heute an Funktionsnamen hängt, SHALL die Eigenschaften verwenden: Status `extern` erlaubt nur Funktionen mit „extern erlaubt“, die Leitungs-Chatgruppe umfasst die Träger von „Leitungsgruppe“, die Zielgruppe „Spieler“, Anwesenheit und Trainingstagebuch richten sich nach „zählt als Spieler“.

#### Scenario: Externes Mitglied
- **WHEN** einem Mitglied mit Status `extern` eine Funktion ohne „extern erlaubt“ zugewiesen wird
- **THEN** wird die Funktion beim Speichern verworfen, wie heute bei `vorstand`

#### Scenario: Neue Leitungsfunktion
- **WHEN** der Admin einer neuen Funktion „Jugendleitung“ die Eigenschaft „Leitungsgruppe“ gibt und sie einem Mitglied zuweist
- **THEN** wird das Mitglied Teil der Leitungs-Chatgruppe

### Requirement: Systemfunktionen
Die Funktionen `spieler` und `trainer` SHALL Systemfunktionen sein: nicht archivierbar, Schlüssel, Geltungsbereich und „zählt als Spieler“ unveränderlich; ihre Rechte-Blöcke SHALL änderbar bleiben. `trainer` SHALL mannschaftsgebunden sein, die Zuordnung zu Kadern erfolgt über `kader_staff`.

#### Scenario: Rechte des Trainers ändern
- **WHEN** der Admin der Funktion `trainer` das Recht `videos: write` gibt
- **THEN** dürfen alle Trainer Videos ihrer zugeordneten Mannschaften bearbeiten

#### Scenario: Geltungsbereich des Trainers ändern
- **WHEN** jemand den Geltungsbereich von `trainer` auf vereinsweit setzen will
- **THEN** antwortet der Server mit 409
