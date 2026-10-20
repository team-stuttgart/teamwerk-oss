# Spec Delta

## ADDED Requirements

### Requirement: Trainingsspiel-Kennzeichen am Spiel

Das System SHALL an jedem Spiel ein Kennzeichen `is_training` (Default `false`) speichern und in allen Spiel-Antworten ausgeben. `POST /api/admin/games` und `PUT /api/admin/games/{id}` SHALL es nur für `event_type ∈ {heim, auswärts}` akzeptieren; für `generisch` MUST ein gesetztes Kennzeichen mit 400 abgelehnt werden. Ein Trainingsspiel bleibt in allen übrigen Merkmalen ein normales Spiel (Zusagen, Dienste, Treffzeit, Video-Dienst, Auto-Regen).

#### Scenario: Trainingsspiel anlegen
- **WHEN** `POST /api/admin/games` mit `event_type=heim` und `is_training=true` aufgerufen wird
- **THEN** wird das Spiel mit `is_training=true` gespeichert und in der Antwort ausgegeben
- **AND** die Dienst-Slots werden wie bei jedem Heimspiel aus der Vorlage erzeugt

#### Scenario: Kennzeichen nachträglich ändern
- **WHEN** `PUT /api/admin/games/{id}` `is_training` von `false` auf `true` setzt
- **THEN** zählt das Spiel ab sofort nicht mehr in Auswertungen

#### Scenario: Kennzeichen an generischem Termin
- **WHEN** `POST /api/admin/games` mit `event_type=generisch` und `is_training=true` aufgerufen wird
- **THEN** antwortet das System mit 400

#### Scenario: Kein Spielbericht für Trainingsspiele
- **WHEN** ein Nutzer die Termin-Detailseite eines Trainingsspiels öffnet
- **THEN** erscheint kein Spielbericht-Panel und kein Hinweis auf einen noch fehlenden Verbandsbericht

### Requirement: Trainingsspiele zählen nicht in Auswertungen

Das System SHALL Spiele mit `is_training = 1` aus jeder Auswertung ausschließen, die Spiele zählt oder als Spiel wertet (Anwesenheits- und Mitgliedsstatistik, Dienst-Bilanz und -Fairness, Spielzahlen im Dashboard). Planende Sichten (Kalender, Termine, Dienstbörse, Zusagen, Erinnerungen, Kalender-Export) SHALL Trainingsspiele weiterhin zeigen. Ein Architektur-Test MUST jede Abfrage auf `games` in einem Auswertungs-Package melden, die den Filter weder enthält noch begründet ausgenommen ist.

#### Scenario: Statistik ohne Trainingsspiel
- **WHEN** ein Mitglied an einem Trainingsspiel teilgenommen hat
- **THEN** erhöht dieses Spiel keine Spielzahl und keine Anwesenheitsquote in der Statistik

#### Scenario: Dienst-Bilanz
- **WHEN** ein Nutzer bei einem Trainingsspiel einen Dienst geleistet hat
- **THEN** fließt dieser Dienst nicht in Dienst-Bilanz und Fairness ein

#### Scenario: Kalender zeigt es weiter
- **WHEN** ein Mitglied den Kalender öffnet
- **THEN** erscheint das Trainingsspiel mit Stempel „Trainingsspiel“

#### Scenario: Neue Auswertung ohne Filter
- **WHEN** eine neue Abfrage auf `games` in einem Auswertungs-Package keinen `is_training`-Filter hat und nicht in der Ausnahmeliste steht
- **THEN** schlägt der Architektur-Test fehl
