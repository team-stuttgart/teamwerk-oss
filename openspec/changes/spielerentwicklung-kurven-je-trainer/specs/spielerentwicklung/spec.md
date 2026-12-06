## ADDED Requirements

### Requirement: Kompetenzverlauf je Bewertendem
Das System SHALL für einen Spieler je Kompetenz und Runde die Werte jedes Bewertenden und den Durchschnitt über die abgegebenen Werte liefern, über alle Runden, in denen der Spieler bewertet wurde, sowie je Bewertendem und Runde dessen Gesamtdurchschnitt als Mittel seiner Kompetenzwerte. Ein Bewertender ohne Wert für eine Kompetenz in einer Runde SHALL dort keinen Wert haben (nicht 0); zurückgezogene Bewertungen SHALL nicht erscheinen. Der Durchschnitt einer Kompetenz in einer Runde SHALL derselbe sein wie in der Bewertungsmatrix der Runde. Lesen SHALL nach denselben Regeln wie der Entwicklungsverlauf; allen anderen SHALL der Server mit 404 antworten.

#### Scenario: Zwei Trainer, eine Lücke
- **WHEN** in Runde 1 Trainer A Passqualität mit 5 und Trainer B mit 4 bewertet und in Runde 2 nur Trainer A mit 7
- **THEN** liefert der Kompetenzverlauf für Passqualität in Runde 1 die Werte 5 und 4 mit Durchschnitt 4,5 und in Runde 2 nur den Wert von A mit Durchschnitt 7,0

#### Scenario: Gesamtdurchschnitt je Trainer
- **WHEN** Trainer A in einer Runde Passqualität 6 und Wurftechnik 8 vergibt
- **THEN** ist sein Gesamtdurchschnitt in dieser Runde 7,0 und entspricht dem Verlauf, gefiltert auf ihn

#### Scenario: Spieler oder Eltern
- **WHEN** ein Spieler oder ein Elternteil den Verlauf abruft
- **THEN** antwortet der Server mit 404

### Requirement: Entwicklungskurven in der Spielerakte
Die Spielerakte SHALL im Reiter Entwicklung je Kompetenz ein Diagramm zeigen mit einer Linie je Bewertendem und dem Durchschnitt über alle Bewertenden als hervorgehobener Linie, dazu die Veränderung des Durchschnitts seit der ersten Runde. Das Diagramm des Gesamtdurchschnitts SHALL ebenfalls je Bewertendem eine Linie zeigen. Eine Legende SHALL Bewertende ein- und ausblenden. Fehlende Werte SHALL als Lücke erscheinen, offene Runden als vorläufig gekennzeichnet sein. Liegen die Werte der Bewertenden einer Kompetenz in der jüngsten Runde mindestens 2 Punkte auseinander, SHALL die Kompetenz einen Hinweis auf die Abweichung tragen. Ein Klick auf eine Kompetenz SHALL ein Detail mit großem Diagramm, einer Tabelle Bewertende × Runde und den dieser Kompetenz zugeordneten Notizen öffnen; derselbe Detailblick SHALL aus der Bewertungsmatrix einer Runde erreichbar sein.

#### Scenario: Trainer blendet einen Kollegen aus
- **WHEN** ein Trainer in der Legende einen Bewertenden abwählt
- **THEN** verschwinden dessen Linien aus allen Diagrammen der Seite, der Durchschnitt bleibt unverändert

#### Scenario: Abweichung
- **WHEN** in der jüngsten Runde ein Trainer Abwehrverhalten mit 6 und ein anderer mit 4 bewertet
- **THEN** trägt Abwehrverhalten den Hinweis „Abweichung 2 Pkt.“

#### Scenario: Neuer Trainer
- **WHEN** ein Trainer erst ab der dritten Runde bewertet
- **THEN** beginnt seine Linie in der dritten Runde und die Tabelle zeigt für die ersten beiden Runden „–“
