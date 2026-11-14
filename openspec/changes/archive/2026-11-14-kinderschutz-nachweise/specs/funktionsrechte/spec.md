## MODIFIED Requirements

### Requirement: Statischer Katalog der Rechte-Blöcke
Das System SHALL genau diese Rechte-Blöcke kennen: `mitglieder`, `nutzer`, `finanzen`, `vereinsdaten`, `spielbetrieb`, `spielplan_import`, `kader`, `training`, `dienste`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `videos`, `dokumente`, `mitteilungen`, `chat_gruppen`, `termine_still`, `konten_schliessen`, `kinderschutz`. Der Katalog ist im Code definiert und SHALL NOT zur Laufzeit erweitert werden; Zuordnungen zu unbekannten Blöcken SHALL ignoriert werden.

#### Scenario: Unbekannter Block in der Datenbank
- **WHEN** eine Zuordnung einen Block nennt, der nicht im Katalog steht
- **THEN** wird sie bei der Auswertung ignoriert und verleiht kein Recht

#### Scenario: Block ohne Prüfstelle
- **WHEN** ein Katalog-Block an keiner Server-Prüfstelle verwendet wird
- **THEN** schlägt der Architektur-Test fehl

### Requirement: Geltungsbereich pro Funktion
Jede Funktion SHALL entweder vereinsweit oder mannschaftsgebunden sein. Die Rechte einer mannschaftsgebundenen Funktion SHALL nur für Kader gelten, denen das Mitglied in dieser Funktion zugeordnet ist. Für Blöcke ohne Mannschaftsbezug (`nutzer`, `finanzen`, `vereinsdaten`, `spielplan_import`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `dokumente`, `chat_gruppen`, `termine_still`, `konten_schliessen`, `kinderschutz`) SHALL eine mannschaftsgebundene Funktion kein Recht verleihen.

#### Scenario: Trainer bearbeitet eigene Mannschaft
- **WHEN** ein Mitglied mit der mannschaftsgebundenen Funktion `trainer` (`spielbetrieb: write`) ein Spiel seiner zugeordneten Mannschaft ändert
- **THEN** antwortet der Server mit Erfolg

#### Scenario: Trainer bearbeitet fremde Mannschaft
- **WHEN** dasselbe Mitglied ein Spiel einer Mannschaft ändert, der es nicht zugeordnet ist
- **THEN** antwortet der Server mit 403 oder 404

#### Scenario: Vereinsweite Funktion
- **WHEN** ein Mitglied mit vereinsweiter Funktion und `spielbetrieb: write` ein Spiel einer beliebigen Mannschaft ändert
- **THEN** antwortet der Server mit Erfolg

#### Scenario: Mannschaftsfunktion ohne Mannschaftsbezug
- **WHEN** eine mannschaftsgebundene Funktion `finanzen: write` trägt
- **THEN** verleiht sie ihren Trägern keinen Zugriff auf Finanzdaten

#### Scenario: Chat-Gruppen an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `chat_gruppen: write` trägt
- **THEN** sehen ihre Träger weiterhin nur die Standardgruppen ihrer eigenen Teams

#### Scenario: Still löschen an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `termine_still: write` trägt und ihr Träger ein Training seiner Mannschaft mit `silent=true` löscht
- **THEN** werden die Beteiligten trotzdem benachrichtigt

#### Scenario: Konten schließen an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `konten_schliessen: write` trägt
- **THEN** dürfen ihre Träger kein Konto schließen

#### Scenario: Kinderschutz an einer Mannschaftsfunktion
- **WHEN** eine mannschaftsgebundene Funktion `kinderschutz: read` trägt
- **THEN** sehen ihre Träger keine Kinderschutz-Nachweise anderer

## ADDED Requirements

### Requirement: Block Kinderschutz ist sensibel
Der Block `kinderschutz` SHALL die Stufen `read` (Übersicht und Nachweise anderer lesen) und `write` (Nachweise erfassen, korrigieren, Gültigkeiten einstellen) kennen. Er SHALL ab `read` sensibel sein: Nur die System-Rolle `admin` SHALL ihn einer Funktion geben oder entziehen.

#### Scenario: Pflegefunktion vergibt Lesestufe
- **WHEN** ein Nutzer ohne System-Rolle `admin`, aber mit der Pflegefunktion, einer Funktion `kinderschutz: read` geben will
- **THEN** antwortet der Server mit 403 und die Funktion bleibt unverändert

#### Scenario: Admin vergibt den Block
- **WHEN** ein Admin einer vereinsweiten Funktion `kinderschutz: read` gibt
- **THEN** sehen deren Träger nach dem nächsten Token die Kinderschutz-Übersicht

### Requirement: Seed des Blocks Kinderschutz
Die Migration SHALL jeder vereinsweiten Funktion, die `mitglieder: write` trägt, zusätzlich `kinderschutz: write` geben. Andere Funktionen SHALL unverändert bleiben. Ein vorhandener Eintrag für `kinderschutz` SHALL nicht überschrieben werden.

#### Scenario: Funktion mit Mitgliederpflege
- **WHEN** eine vereinsweite Funktion vor der Migration `mitglieder: write` trägt
- **THEN** trägt sie danach auch `kinderschutz: write`

#### Scenario: Funktion mit Mitglieder-Lesestufe
- **WHEN** eine Funktion vor der Migration nur `mitglieder: read` trägt
- **THEN** bekommt sie keinen Eintrag für `kinderschutz`
