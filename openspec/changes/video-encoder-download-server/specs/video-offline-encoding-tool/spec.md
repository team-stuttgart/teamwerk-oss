# Spec Delta

## REMOVED Requirements

### Requirement: Verteilung über GitHub Releases
**Reason**: Das Repository ist seit dem 11.10.2026 privat; öffentliche Release-Links liefern Filmenden 404.
**Migration**: Die Binaries werden vom TeamWERK-Server ausgeliefert (Requirement „Verteilung über den TeamWERK-Server“). GitHub-Releases bleiben die Quelle, aus der der Server befüllt wird.

## ADDED Requirements

### Requirement: Verteilung über den TeamWERK-Server
Die Tool-Binaries für Windows und macOS SHALL vom TeamWERK-Server ausgeliefert werden und nur angemeldeten Nutzern zugänglich sein. Der Download-Bereich auf `/videos` SHALL für jede auf dem Server vorhandene Datei einen kurzlebigen, an Nutzer und Dateinamen gebundenen Link anbieten; keine Download-URL SHALL auf ein Ziel außerhalb der eigenen Instanz zeigen.

#### Scenario: Angemeldeter Nutzer lädt das Tool
- **WHEN** ein angemeldeter Nutzer auf `/videos` das Download-Menü öffnet und „Tool für Windows herunterladen“ wählt
- **THEN** lädt der Browser die Windows-Binary vom TeamWERK-Server herunter

#### Scenario: Ohne Anmeldung kein Download
- **WHEN** die Download-Liste ohne gültige Anmeldung abgerufen wird
- **THEN** antwortet der Server mit 401

#### Scenario: Link ist an die Datei gebunden
- **WHEN** ein Download-Link für eine Datei mit dem Namen einer anderen Datei, ohne Token, mit manipuliertem oder abgelaufenem Token aufgerufen wird
- **THEN** antwortet der Server mit 403 und liefert keine Daten

#### Scenario: Unterbrochener Download lässt sich fortsetzen
- **WHEN** der Browser einen unterbrochenen Download innerhalb der Gültigkeit mit einem `Range`-Header fortsetzt
- **THEN** antwortet der Server mit 206 und dem angeforderten Teil

#### Scenario: Fehlende Datei
- **WHEN** für eine Plattform keine Datei auf dem Server liegt
- **THEN** zeigt das Menü für diese Plattform „derzeit nicht verfügbar“ statt eines Links

#### Scenario: Neues Release aktualisiert die Dateien
- **WHEN** ein neues Release mit Tool-Binaries veröffentlicht wird
- **THEN** ersetzt der Release-Workflow die Dateien auf dem Server vollständig durch die neue Version
- **AND** es wird zu keinem Zeitpunkt eine Mischung aus alter und neuer Version ausgeliefert
