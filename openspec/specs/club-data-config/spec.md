# club-data-config Specification

## Purpose
TBD - created by archiving change opensource-8-vereinsdaten. Update Purpose after archive.

## Requirements

### Requirement: Eigene Vereinsnamen im Verbandsspielbetrieb gepflegt
Die Namen, unter denen die eigenen Mannschaften im Verbandsspielbetrieb geführt werden, MUST in der Instanz gepflegt werden und MUST NOT im Code festgelegt sein. Der Spielimport MUST eigene Spiele über diese gepflegten Namen erkennen; eine nur aus der H4A-Markierung abgeleitete Seite MUST mit einem Hinweis auf die fehlende Pflege versehen werden.

#### Scenario: Gepflegter Name erkennt eigene Spiele
- **WHEN** der Vorstand einen Vereinsnamen pflegt und der Spielimport eine Begegnung mit diesem Namen liest
- **THEN** wird die Begegnung als eigenes Spiel erkannt und die Heim-/Gastseite richtig zugeordnet

#### Scenario: Nicht gepflegter Name bekommt einen Hinweis
- **WHEN** eine Begegnung einen eigenen Namen trägt, der nicht gepflegt ist
- **THEN** zeigt die Vorschau die Zeile mit dem Hinweis, den Namen in den Einstellungen zu ergänzen

#### Scenario: Ohne Pflege meldet der Import die Lücke
- **WHEN** keine Vereinsnamen gepflegt sind und eine Import-Vorschau angefordert wird
- **THEN** antwortet der Server mit einem Fehler, der auf die fehlende Einstellung hinweist, statt eine leere Vorschau zu liefern

#### Scenario: Nur der Vorstand pflegt die Namen
- **WHEN** ein Nutzer ohne `vorstand`/`admin` die Namen ändern will
- **THEN** antwortet der Server mit 403

### Requirement: Datenschutzerklärung je Instanz
Die Datenschutzerklärung MUST je Instanz pflegbar sein und MUST NOT Verantwortlichen, Anschrift, Hoster oder Auftragsverarbeiter eines bestimmten Vereins im Code tragen. Ohne Pflege MUST eine Vorlage mit sichtbarem Hinweis erscheinen, dass der Verein sie noch nicht ausgefüllt hat.

#### Scenario: Gepflegter Text wird angezeigt
- **WHEN** der Vorstand die Datenschutzerklärung gepflegt hat und jemand die Seite ohne Anmeldung öffnet
- **THEN** sieht er den gepflegten Text

#### Scenario: Ungepflegt zeigt Vorlage mit Hinweis
- **WHEN** keine Datenschutzerklärung gepflegt ist
- **THEN** zeigt die Seite die Vorlage und den Hinweis „vom Verein noch nicht ausgefüllt“

### Requirement: Analytics nur bei Konfiguration
Web-Analytics MUST optional sein. Ohne konfigurierte Analytics-URL MUST weder ein Tracking-Skript geladen werden noch ein fremder Host in der Content-Security-Policy stehen.

#### Scenario: Ohne Konfiguration kein Fremd-Host
- **WHEN** keine Analytics-URL konfiguriert ist
- **THEN** enthält die CSP keinen Analytics-Host und das Frontend lädt kein Tracking-Skript

#### Scenario: Mit Konfiguration erlaubt
- **WHEN** eine Analytics-URL konfiguriert ist
- **THEN** erlaubt die CSP genau diesen Host
