## ADDED Requirements

### Requirement: Kategorie Dienst-Einladungen

Das System SHALL die Präferenz-Kategorie `dienst_einladungen` kennen, mit Schaltern für
Push und Anzeige (Sheet in der App) und ohne E-Mail-Schalter. Ohne gespeicherte Präferenz
gilt `push=true` und `display=true`. Das Profil SHALL eine Gruppe „Dienst-Einladungen“
mit beiden Schaltern zeigen.

#### Scenario: Default
- **WHEN** ein Nutzer ohne gespeicherte Präferenz `GET /api/profile/notification-preferences` aufruft
- **THEN** enthält die Antwort `dienst_einladungen` mit `push: true` und `display: true`

#### Scenario: Anzeige abschalten
- **WHEN** ein Nutzer `dienst_einladungen` mit `display: false` speichert
- **THEN** liefert `GET /api/duty-nudges/pending` für ihn eine leere Liste
