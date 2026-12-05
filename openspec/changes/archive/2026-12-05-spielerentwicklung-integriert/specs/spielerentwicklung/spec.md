## ADDED Requirements

### Requirement: Runden in Mein Team verwalten
Der Reiter „Entwicklung“ in Mein Team SHALL die Runden des Kaders auflisten und Nutzern mit `spielerentwicklung: write` im Kader erlauben, eine Runde anzulegen, zu bearbeiten, abzuschließen, wieder zu öffnen und zu löschen. Aus jeder Spielerzeile SHALL die Bewertungsmatrix der gewählten Runde erreichbar sein. Ein Link `/mein-team?team=<id>&tab=entwicklung&runde=<id>` SHALL die Mannschaft aufklappen, den Reiter wählen und die Runde öffnen.

#### Scenario: Runde anlegen
- **WHEN** ein Trainer im Reiter „Entwicklung“ „Neue Runde“ mit Bezeichnung und Datum speichert
- **THEN** erscheint die Runde offen in der Liste und auf seiner Startseite

#### Scenario: Nur lesend
- **WHEN** ein Nutzer mit `spielerentwicklung: read` im Kader den Reiter öffnet
- **THEN** sieht er Runden und Matrix, aber keine Schaltflächen zum Anlegen oder Abschließen

### Requirement: Weitere Mannschaften für vereinsweites Lesen
Wer `spielerentwicklung: read` vereinsweit trägt, SHALL in Mein Team nach den eigenen Mannschaften einen abgegrenzten Abschnitt „Weitere Mannschaften“ mit allen übrigen Mannschaften der aktiven Saison sehen. Diese Karten SHALL nur den Reiter „Entwicklung“ zeigen. Übungsgruppen SHALL dort nicht erscheinen. Nutzer ohne vereinsweites Lesen SHALL den Abschnitt nicht sehen.

#### Scenario: Sportliche Leitung
- **WHEN** die sportliche Leitung Mein Team öffnet
- **THEN** stehen unter ihren eigenen Mannschaften, durch eine Überschrift getrennt, alle weiteren Mannschaften mit dem Reiter „Entwicklung“

#### Scenario: Trainer
- **WHEN** ein Trainer mit dem Block nur im eigenen Kader Mein Team öffnet
- **THEN** gibt es keinen Abschnitt „Weitere Mannschaften“

## MODIFIED Requirements

### Requirement: Startseiten-Karte bei offener Runde
Die Startseite SHALL für jede offene Runde in einem Kader, in dem der Nutzer `spielerentwicklung: write` hat, eine Karte mit Kader, Runde und eigenem Fortschritt zeigen, die in Mein Team zur Runde im Reiter „Entwicklung“ führt. Ohne offene Runde oder ohne Schreibrecht SHALL keine Karte erscheinen.

#### Scenario: Offene Runde
- **WHEN** im Kader des Trainers eine Runde offen ist
- **THEN** liefert `GET /api/dashboard` sie in `developmentRounds` mit `ownAssessed` und `players`

#### Scenario: Abgeschlossen
- **WHEN** die Runde abgeschlossen wird
- **THEN** verschwindet die Karte

### Requirement: Trainerinternes Entwicklungsprofil
Das System SHALL je Spieler ein Entwicklungsprofil mit Stärken, Entwicklungsfeldern und aktuellem Entwicklungsziel (je höchstens 2000 Zeichen) führen. Positionen und Wurfhand SHALL nicht Teil des Entwicklungsprofils sein, sondern aus dem Sportprofil des Mitglieds kommen; die Entwicklungsansicht SHALL sie anzeigen und für Berechtigte dort bearbeitbar machen. Lesen SHALL nach denselben Regeln wie der Entwicklungsverlauf, ändern SHALL, wer `spielerentwicklung: write` vereinsweit oder für einen Kader der aktiven Saison des Spielers trägt. Das Profil SHALL festhalten, wer es zuletzt wann geändert hat.

#### Scenario: Profil pflegen
- **WHEN** ein Trainer des Kaders ein Entwicklungsziel speichert
- **THEN** sehen alle Leseberechtigten das Ziel mit dem Trainer als letztem Bearbeiter

#### Scenario: Unbekannte Position
- **WHEN** in der Entwicklungsansicht eine Position außerhalb des Katalogs gespeichert wird
- **THEN** antwortet der Server mit 400, weil die Positionen über das Sportprofil laufen

#### Scenario: Nur lesend
- **WHEN** ein Mitglied mit `spielerentwicklung: read` für den Kader das Profil ändern will
- **THEN** antwortet der Server mit 403

## REMOVED Requirements

### Requirement: Oberfläche Spielerentwicklung
**Reason**: Die eigene Seite entfällt. Runden und Matrix stehen in Mein Team, der Spieler in der Spielerakte, die Kompetenzen unter Einstellungen.
**Migration**: `/spielerentwicklung` leitet auf `/mein-team` um; Requirements „Runden in Mein Team verwalten“, „Weitere Mannschaften für vereinsweites Lesen“ und Spec `einstellungen`.

### Requirement: Menüplatz der Spielerentwicklung
**Reason**: Ohne eigene Seite gibt es keinen Menüeintrag. Die Capability `player_development_overview` bleibt und steuert „Weitere Mannschaften“ in Mein Team.
**Migration**: Zugang über Mein Team, Startseite, Termin und Spielerakte.
