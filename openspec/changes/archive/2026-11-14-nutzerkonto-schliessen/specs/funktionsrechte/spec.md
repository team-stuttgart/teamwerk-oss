## MODIFIED Requirements

### Requirement: Statischer Katalog der Rechte-Blöcke
Das System SHALL genau diese Rechte-Blöcke kennen: `mitglieder`, `nutzer`, `finanzen`, `vereinsdaten`, `spielbetrieb`, `spielplan_import`, `kader`, `training`, `dienste`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `videos`, `dokumente`, `mitteilungen`, `chat_gruppen`, `termine_still`, `konten_schliessen`. Der Katalog ist im Code definiert und SHALL NOT zur Laufzeit erweitert werden; Zuordnungen zu unbekannten Blöcken SHALL ignoriert werden.

#### Scenario: Unbekannter Block in der Datenbank
- **WHEN** eine Zuordnung einen Block nennt, der nicht im Katalog steht
- **THEN** wird sie bei der Auswertung ignoriert und verleiht kein Recht

#### Scenario: Block ohne Prüfstelle
- **WHEN** ein Katalog-Block an keiner Server-Prüfstelle verwendet wird
- **THEN** schlägt der Architektur-Test fehl

### Requirement: Stufen je Block
Eine Funktion SHALL je Block eine der Stufen kein Zugriff, `read` oder `write` tragen. `write` SHALL `read` einschließen. Blöcke ohne Lesesicht (`nutzer`, `spielplan_import`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `dokumente`, `mitteilungen`, `chat_gruppen`, `termine_still`, `konten_schliessen`) SHALL nur kein Zugriff oder `write` annehmen.

#### Scenario: Schreibstufe schließt Lesen ein
- **WHEN** eine Funktion `mitglieder: write` trägt
- **THEN** darf ihr Träger die Mitgliederliste lesen und Mitglieder bearbeiten

#### Scenario: Lesestufe auf schaltbarem Block
- **WHEN** jemand für `spielplan_import` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

#### Scenario: Lesestufe auf Chat-Gruppen
- **WHEN** jemand für `chat_gruppen` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

#### Scenario: Lesestufe auf Nutzer und Spielberichte
- **WHEN** jemand für `nutzer` oder `spielberichte` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

#### Scenario: Lesestufe auf Konten schließen
- **WHEN** jemand für `konten_schliessen` die Stufe `read` speichern will
- **THEN** antwortet der Server mit 400

### Requirement: Geltungsbereich pro Funktion
Jede Funktion SHALL entweder vereinsweit oder mannschaftsgebunden sein. Die Rechte einer mannschaftsgebundenen Funktion SHALL nur für Kader gelten, denen das Mitglied in dieser Funktion zugeordnet ist. Für Blöcke ohne Mannschaftsbezug (`nutzer`, `finanzen`, `vereinsdaten`, `spielplan_import`, `dienste_verwaltung`, `dienste_massenlauf`, `spielberichte`, `dokumente`, `chat_gruppen`, `termine_still`, `konten_schliessen`) SHALL eine mannschaftsgebundene Funktion kein Recht verleihen.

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

## ADDED Requirements

### Requirement: Block Konten schließen ist sensibel
Der Block `konten_schliessen` SHALL ein Schalter ohne Lesestufe sein, dessen Stufe `write` das Schließen und die Datenreduktion von Nutzerkonten verleiht. Nur die System-Rolle `admin` SHALL ihn einer Funktion geben oder entziehen.

#### Scenario: Pflegefunktion vergibt den Block
- **WHEN** ein Nutzer ohne System-Rolle `admin`, aber mit der Pflegefunktion, einer Funktion `konten_schliessen: write` geben will
- **THEN** antwortet der Server mit 403 und die Funktion bleibt unverändert

#### Scenario: Admin vergibt den Block
- **WHEN** ein Admin einer vereinsweiten Funktion `konten_schliessen: write` gibt
- **THEN** dürfen deren Träger nach dem nächsten Token Konten schließen

### Requirement: Seed des Blocks Konten schließen
Die Migration SHALL jeder vereinsweiten, nicht archivierten Funktion, die `nutzer: write` trägt, zusätzlich `konten_schliessen: write` geben. Andere Funktionen SHALL unverändert bleiben. Ein vorhandener Eintrag für `konten_schliessen` SHALL nicht überschrieben werden.

#### Scenario: Funktion mit Nutzerverwaltung
- **WHEN** eine vereinsweite Funktion vor der Migration `nutzer: write` trägt
- **THEN** trägt sie danach auch `konten_schliessen: write`

#### Scenario: Funktion ohne Nutzerverwaltung
- **WHEN** eine Funktion vor der Migration kein `nutzer: write` trägt
- **THEN** bekommt sie keinen Eintrag für `konten_schliessen`
