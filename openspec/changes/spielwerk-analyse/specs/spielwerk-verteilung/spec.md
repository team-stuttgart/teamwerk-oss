# Spec Delta

## ADDED Requirements

### Requirement: SpielWERK über den TeamWERK-Server verteilen
Die SpielWERK-App für macOS (Apple Silicon) SHALL vom TeamWERK-Server ausgeliefert werden, nur an angemeldete Nutzer. Die Download-Liste SHALL je vorhandener Datei einen kurzlebigen, an Nutzer und Dateinamen gebundenen Link anbieten, dessen Token weder als Encoder-Download- noch als Stream-Token gilt.

#### Scenario: Angemeldeter Nutzer lädt SpielWERK
- **WHEN** ein angemeldeter Nutzer auf `/videos` das Download-Menü öffnet und „SpielWERK für macOS (Apple Silicon)“ wählt
- **THEN** lädt der Browser die App vom TeamWERK-Server herunter

#### Scenario: Ohne Anmeldung
- **WHEN** die Download-Liste ohne gültige Anmeldung abgerufen wird
- **THEN** antwortet der Server mit 401

#### Scenario: Link an Datei und Zweck gebunden
- **WHEN** die Datei-Route ohne Token, mit manipuliertem, abgelaufenem, fremdem oder Encoder-Token aufgerufen wird
- **THEN** antwortet der Server mit 403

#### Scenario: Fortsetzbarer Download
- **WHEN** der Browser einen unterbrochenen Download innerhalb der Gültigkeit mit `Range` fortsetzt
- **THEN** antwortet der Server mit 206

#### Scenario: Neue Version veröffentlichen
- **WHEN** der Maintainer `make publish-spielwerk` für ein Release ausführt
- **THEN** ersetzt der Server die Dateien vollständig und liefert nie eine Mischung aus alter und neuer Version aus
