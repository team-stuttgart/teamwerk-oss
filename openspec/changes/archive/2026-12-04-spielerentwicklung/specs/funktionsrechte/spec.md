## MODIFIED Requirements

### Requirement: Statischer Katalog der Rechte-Blöcke
Das System SHALL genau diese Rechte-Blöcke kennen: `mitglieder`, `nutzer`, `finanzen`, `vereinsdaten`, `spielbetrieb`, `spielplan_import`, `kader`, `training`, `dienste`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `videos`, `dokumente`, `mitteilungen`, `chat_gruppen`, `termine_still`, `konten_schliessen`, `kinderschutz`, `spielerentwicklung`. Der Katalog ist im Code definiert und SHALL NOT zur Laufzeit erweitert werden; Zuordnungen zu unbekannten Blöcken SHALL ignoriert werden.

#### Scenario: Unbekannter Block in der Datenbank
- **WHEN** eine Zuordnung einen Block nennt, der nicht im Katalog steht
- **THEN** wird sie bei der Auswertung ignoriert und verleiht kein Recht

#### Scenario: Block ohne Prüfstelle
- **WHEN** ein Katalog-Block an keiner Server-Prüfstelle verwendet wird
- **THEN** schlägt der Architektur-Test fehl

## ADDED Requirements

### Requirement: Block Spielerentwicklung ist mannschaftsfähig und sensibel
Der Block `spielerentwicklung` SHALL die Stufen `read` (Runden, Bewertungen, Entwicklungsverlauf und Entwicklungsprofil lesen) und `write` (Runden anlegen, abschließen, wieder öffnen und löschen, selbst bewerten, Entwicklungsprofil pflegen) kennen. Eine mannschaftsgebundene Funktion SHALL das Recht nur für die Kader verleihen, denen ihr Träger in dieser Funktion zugeordnet ist; vereinsweit gilt es für alle Kader. Das Kompetenzprofil des Vereins SHALL nur pflegen, wer `spielerentwicklung: write` vereinsweit trägt. Der Block SHALL ab `read` sensibel sein: Nur die System-Rolle `admin` SHALL ihn einer Funktion geben oder entziehen.

#### Scenario: Trainer liest fremden Kader
- **WHEN** ein Mitglied mit der mannschaftsgebundenen Funktion `trainer` und `spielerentwicklung: write` die Runden eines Kaders abruft, dem es nicht zugeordnet ist
- **THEN** antwortet der Server mit 404

#### Scenario: Trainer pflegt Kompetenzen
- **WHEN** ein Mitglied mit `spielerentwicklung: write` nur im Kader eine Kompetenz anlegen will
- **THEN** antwortet der Server mit 403

#### Scenario: Pflegefunktion vergibt Lesestufe
- **WHEN** ein Nutzer ohne System-Rolle `admin`, aber mit der Pflegefunktion, einer Funktion `spielerentwicklung: read` geben will
- **THEN** antwortet der Server mit 403 und die Funktion bleibt unverändert

### Requirement: Seed des Blocks Spielerentwicklung
Die Migration SHALL jeder Funktion, die `training: write` trägt, zusätzlich `spielerentwicklung: write` geben; der Geltungsbereich folgt der Funktion. Andere Funktionen SHALL unverändert bleiben. Ein vorhandener Eintrag für `spielerentwicklung` SHALL nicht überschrieben werden.

#### Scenario: Funktion mit Trainingsrecht
- **WHEN** eine Funktion vor der Migration `training: write` trägt
- **THEN** trägt sie danach auch `spielerentwicklung: write`

#### Scenario: Funktion mit Trainings-Lesestufe
- **WHEN** eine Funktion vor der Migration nur `training: read` trägt
- **THEN** bekommt sie keinen Eintrag für `spielerentwicklung`
