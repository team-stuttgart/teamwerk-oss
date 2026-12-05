# sportprofil Specification

## Purpose
TBD - created by archiving change spielerentwicklung-integriert. Update Purpose after archive.

## Requirements

### Requirement: Positionen und Wurfhand am Mitglied
Das System SHALL je Mitglied genau ein Sportprofil führen: eine geordnete Liste von Positionen aus dem festen Katalog Torwart, Linksaußen, Rechtsaußen, Rückraum links, Rückraum Mitte, Rückraum rechts, Kreisläufer, Universal (die erste ist die Hauptposition, ohne Höchstzahl, ohne Duplikate) und die Wurfhand (rechts, links, beidseitig oder keine Angabe). Mitgliederliste, Mitglieder-Stammdaten, Kaderplanung, Spielerakte und Entwicklungsansicht SHALL dieses eine Profil anzeigen. Unbekannte oder doppelte Positionen SHALL mit 400 abgelehnt werden.

#### Scenario: Hauptposition
- **WHEN** ein Trainer Rückraum Mitte, Kreisläufer und Universal in dieser Reihenfolge speichert
- **THEN** zeigen Akte, Mitgliederliste und Kaderplanung Rückraum Mitte als Hauptposition und alle drei Positionen

#### Scenario: Doppelte Position
- **WHEN** Kreisläufer zweimal gesendet wird
- **THEN** antwortet der Server mit 400

### Requirement: Pflege des Sportprofils
Das Sportprofil SHALL ändern dürfen, wer `mitglieder: write` vereinsweit trägt oder `kader: write` für einen Kader der aktiven Saison, dem das Mitglied im Stamm- oder erweiterten Kader angehört. Ein Mitglied außerhalb der eigenen Kader SHALL mit 404 abgelehnt werden, ein sichtbares Mitglied ohne Schreibrecht mit 403. Jede Änderung SHALL ohne Neuladen in den offenen Ansichten erscheinen.

#### Scenario: Trainer des Kaders
- **WHEN** der Trainer eines Kaders die Positionen eines Spielers seines Kaders ändert
- **THEN** speichert der Server sie und die Kaderplanung zeigt sie sofort

#### Scenario: Fremder Kader
- **WHEN** ein Trainer die Positionen eines Spielers aus einem anderen Kader ändern will
- **THEN** antwortet der Server mit 404

#### Scenario: Spieler selbst
- **WHEN** ein Spieler seine eigenen Positionen ändern will
- **THEN** antwortet der Server mit 403

### Requirement: Überführung der bisherigen Positionen
Bei der Umstellung SHALL das System die Positionen aus dem Entwicklungsprofil (in ihrer Reihenfolge) und aus der bisherigen Kommaliste des Mitglieds (ergänzend) zu einer Liste zusammenführen, die Bezeichnungen vereinheitlichen und die Wurfhand aus dem Entwicklungsprofil übernehmen. Keine bisher gespeicherte Position SHALL verloren gehen.

#### Scenario: Beide Quellen
- **WHEN** das Entwicklungsprofil Kreis, Rückraum Mitte und die Kommaliste Torwart, Kreisläufer enthält
- **THEN** lautet das Sportprofil Kreisläufer, Rückraum Mitte, Torwart
