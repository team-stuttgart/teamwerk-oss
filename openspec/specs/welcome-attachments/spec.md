# welcome-attachments Specification

## Purpose
TBD - created by archiving change opensource-2-entbranding. Update Purpose after archive.

## Requirements

### Requirement: Welcome-Mail-Anhänge im Dokumente-Bereich wählbar
Der Vorstand MUST im Dokumente-Bereich (`/dokumente`) Dateien als Begrüßungs-Anhang markieren können. Die Begrüßungsmail MUST genau die so markierten Dateien aus dem Dokumenten-Store anhängen — nicht länger eingebettete PDFs. Die Markierungs-Route MUST `vorstand` (bzw. `admin`) verlangen und einen `Broadcast` auslösen.

#### Scenario: Vorstand markiert Datei als Begrüßungs-Anhang
- **WHEN** ein Nutzer mit Vereinsfunktion `vorstand` eine Datei als Begrüßungs-Anhang markiert
- **THEN** wird die Markierung gespeichert, `Broadcast` ausgelöst und Erfolg (200/204) zurückgegeben

#### Scenario: Nicht-Vorstand darf nicht markieren
- **WHEN** ein Nutzer ohne `vorstand`/`admin` die Markierungs-Route aufruft
- **THEN** antwortet der Server mit 403

#### Scenario: Begrüßungsmail hängt genau die markierten Dokumente an
- **WHEN** eine Begrüßungsmail versendet wird und Dateien markiert sind
- **THEN** enthält die Mail genau diese Dateien als Anhang

#### Scenario: Keine Markierung, keine Anhänge
- **WHEN** keine Datei markiert ist
- **THEN** wird die Begrüßungsmail ohne Anhang und ohne Fehler versendet
