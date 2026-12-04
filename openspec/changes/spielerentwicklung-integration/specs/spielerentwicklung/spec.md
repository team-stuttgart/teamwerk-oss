## ADDED Requirements

### Requirement: Entwicklung in Mein Team
Mein Team SHALL für Nutzer mit `spielerentwicklung: read` im Kader der gezeigten Mannschaft einen Reiter „Entwicklung“ zeigen: die offene Runde mit dem eigenen Fortschritt (bewertete Spieler von allen), je Spieler den Durchschnitt der jüngsten Runde, den Trend gegenüber der vorherigen abgeschlossenen Runde und das aktuelle Entwicklungsziel. Spieler, Eltern und Nutzer ohne den Block SHALL den Reiter nicht sehen.

#### Scenario: Trainer sieht den Reiter
- **WHEN** ein Trainer mit `spielerentwicklung: write` im Kader Mein Team öffnet
- **THEN** erscheint der Reiter „Entwicklung“ mit der offenen Runde und „du: 6 von 18“

#### Scenario: Spieler sieht ihn nicht
- **WHEN** ein Spieler desselben Kaders Mein Team öffnet
- **THEN** gibt es keinen Reiter „Entwicklung“

### Requirement: Startseiten-Karte bei offener Runde
Die Startseite SHALL für jede offene Runde in einem Kader, in dem der Nutzer `spielerentwicklung: write` hat, eine Karte mit Kader, Runde und eigenem Fortschritt zeigen, die zur Bewertung führt. Ohne offene Runde oder ohne Schreibrecht SHALL keine Karte erscheinen.

#### Scenario: Offene Runde
- **WHEN** im Kader des Trainers eine Runde offen ist
- **THEN** liefert `GET /api/dashboard` sie in `development_rounds` mit `own_assessed` und `players`

#### Scenario: Abgeschlossen
- **WHEN** die Runde abgeschlossen wird
- **THEN** verschwindet die Karte

### Requirement: Menüplatz der Spielerentwicklung
Der Menüeintrag „Spielerentwicklung“ SHALL in der Gruppe „Verwaltung“ stehen und nur Nutzern mit vereinsweitem `spielerentwicklung: read` erscheinen. Die Seite SHALL für Trainer mit Recht im Kader weiter über Links erreichbar bleiben.

#### Scenario: Trainer ohne vereinsweites Recht
- **WHEN** ein Trainer mit dem Block nur im Kader das Menü öffnet
- **THEN** steht dort kein Eintrag „Spielerentwicklung“, der Link aus Mein Team öffnet die Seite trotzdem

### Requirement: Kontext in der Bewertung
Für einen Spieler einer Runde SHALL das System Kontext seit der letzten abgeschlossenen Runde desselben Kaders liefern (ohne solche: seit Saisonbeginn des Kaders): Trainingsbeteiligung (anwesend von stattgefundenen Trainings des Kaders), Spiele und Tore aus der Saisonstatistik (falls zugeordnet), Eigentraining (Einheiten, Minuten) und Notizen. Zugriff SHALL wie bei der Runde gelten (Recht im Kader, sonst 404).

#### Scenario: Kontext abrufen
- **WHEN** der Trainer die Matrix eines Spielers öffnet
- **THEN** zeigt sie „Seit der letzten Runde“ mit Beteiligung, Spielen/Toren, Eigentraining und Notizen

#### Scenario: Keine Spielstatistik
- **WHEN** der Spieler keiner Saisonstatistik zugeordnet ist
- **THEN** ist `games` null und die Matrix zeigt „keine Spielstatistik“

### Requirement: Schnellnotizen zu Spielern
Wer `spielerentwicklung: write` in einem Kader hat, SHALL zu einem Spieler dieses Kaders eine Notiz (1–500 Zeichen) anlegen können, optional mit einem Training oder Spiel des Kaders und einer nicht archivierten Kompetenz. Ändern und Löschen SHALL nur der Autor. Lesen SHALL, wer den Verlauf des Spielers lesen darf. Spieler und Eltern SHALL Notizen nie erhalten. Notizen SHALL zwölf Monate nach ihrem Datum automatisch gelöscht werden.

#### Scenario: Notiz im Training
- **WHEN** der Trainer im Training „+ Notiz“ bei Max wählt und „Sperre sauber“ mit Kompetenz Abwehrverhalten speichert
- **THEN** antwortet der Server mit 201 und die Notiz erscheint in Akte und Matrix-Kontext

#### Scenario: Termin eines fremden Kaders
- **WHEN** eine Notiz mit einem Training eines anderen Kaders gespeichert wird
- **THEN** antwortet der Server mit 400

#### Scenario: Fremde Notiz ändern
- **WHEN** ein zweiter Trainer die Notiz des ersten ändern will
- **THEN** antwortet der Server mit 403

#### Scenario: Eltern
- **WHEN** ein Elternteil die Notizen seines Kindes abruft
- **THEN** antwortet der Server mit 404

#### Scenario: Löschfrist
- **WHEN** der Scheduler läuft und eine Notiz älter als zwölf Monate ist
- **THEN** wird sie gelöscht, jüngere bleiben

### Requirement: Ziele der Anwesenden im Training
Das Training-Detail SHALL Nutzern mit `spielerentwicklung: read` im Kader des Trainings die aktuellen Entwicklungsziele der zugesagten bzw. anwesenden Spieler zeigen (nur Spieler mit Ziel). Andere Nutzer SHALL den Abschnitt nicht sehen; der Endpunkt SHALL ihnen mit 404 antworten.

#### Scenario: Trainer
- **WHEN** der Trainer ein Training öffnet, zu dem Max mit Ziel „1-gegen-1 links“ zugesagt hat
- **THEN** steht unter „Ziele der Anwesenden“ Max mit diesem Ziel

#### Scenario: Spieler
- **WHEN** ein Spieler dasselbe Training öffnet
- **THEN** gibt es den Abschnitt nicht
