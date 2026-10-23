## ADDED Requirements

### Requirement: Ergebnis-Kategorien mit Anzeige-Schalter

Das System SHALL die Präferenz-Kategorien `ergebnisse_eigene` („Ergebnisse meiner
Mannschaft") und `ergebnisse_verein` („Ergebnisse aller Mannschaften") kennen. Sie sind
persistierbar und über `GET`/`PUT /api/profile/notification-preferences` lesbar und
schreibbar.

Für diese beiden Kategorien SHALL das System neben `push` einen Schalter `display`
(Anzeige des Ergebnis-Modals in der App) führen. Ohne gespeicherte Präferenz gilt
`push=true` und `display=true`. Ein E-Mail-Schalter SHALL für diese Kategorien nicht
angeboten werden.

Das Profil SHALL im Abschnitt „Benachrichtigungen" eine Gruppe „Ergebnisse" mit zwei
Zeilen („Meine Mannschaft", „Alle Mannschaften") und je einem Schalter für Push und
Anzeige zeigen.

#### Scenario: Default ohne gespeicherte Präferenz
- **WHEN** ein Nutzer ohne gespeicherte Ergebnis-Präferenz `GET /api/profile/notification-preferences` aufruft
- **THEN** enthält die Antwort `ergebnisse_eigene` und `ergebnisse_verein` jeweils mit `push: true` und `display: true`

#### Scenario: Anzeige abschalten
- **WHEN** ein Nutzer `PUT /api/profile/notification-preferences` mit `ergebnisse_verein: { push: true, display: false }` aufruft
- **THEN** antwortet der Server mit HTTP 204 und ein erneutes `GET` liefert `display: false` für `ergebnisse_verein`

#### Scenario: Bestehende Kategorien unverändert
- **WHEN** ein Client `PUT /api/profile/notification-preferences` ohne `display`-Feld für die Kategorie `games` aufruft
- **THEN** antwortet der Server mit HTTP 204 und `games` verhält sich wie zuvor

#### Scenario: Profil zeigt die Ergebnis-Schalter
- **WHEN** ein Nutzer den Tab „Sonstiges" im Profil öffnet
- **THEN** sieht er die Gruppe „Ergebnisse" mit den Zeilen „Meine Mannschaft" und „Alle Mannschaften", je mit Schaltern für Push und Anzeige, alle eingeschaltet
