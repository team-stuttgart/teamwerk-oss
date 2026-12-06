# spielerentwicklung Specification

## Purpose
Trainerinterne Dokumentation der Spielerentwicklung: ein vom Verein konfigurierbares Kompetenzprofil, Bewertungsrunden je Kader, in denen jeder Bewertende jeden Spieler einschätzt, sowie Entwicklungsverlauf und Entwicklungsprofil eines Spielers.

## Requirements

### Requirement: Konfigurierbares Kompetenzprofil des Vereins
Das System SHALL eine vereinsweite, geordnete Liste von Kompetenzen führen, je mit Bezeichnung (Pflicht, höchstens 60 Zeichen, eindeutig unter den nicht archivierten), optionaler Beschreibung (höchstens 500 Zeichen) und Reihenfolge. Wer `spielerentwicklung: write` vereinsweit trägt, SHALL Kompetenzen anlegen, umbenennen, beschreiben, umsortieren, archivieren und wiederherstellen können. Eine Kompetenz SHALL nur gelöscht werden können, solange keine Runde auf sie verweist; sonst SHALL der Server mit 409 antworten. Lesen SHALL jeder können, der den Block in irgendeinem Kader oder vereinsweit mindestens lesend trägt. Bei der Einführung SHALL das Profil die Kompetenzen Passqualität, Wurftechnik, 1-gegen-1, Entscheidungsverhalten, Abwehrverhalten, Schnelligkeit und Teamverhalten enthalten.

#### Scenario: Kompetenz anlegen
- **WHEN** die sportliche Leitung (vereinsweit `write`) die Kompetenz „Antizipation“ anlegt
- **THEN** steht sie am Ende der Liste und wird in jeder danach angelegten Runde bewertet

#### Scenario: Doppelte Bezeichnung
- **WHEN** eine Kompetenz mit der Bezeichnung einer nicht archivierten Kompetenz angelegt wird
- **THEN** antwortet der Server mit 409

#### Scenario: Benutzte Kompetenz löschen
- **WHEN** eine Kompetenz gelöscht werden soll, die in einer Runde vorkommt
- **THEN** antwortet der Server mit 409 und die Kompetenz bleibt; archivieren ist weiterhin möglich

#### Scenario: Leere Bezeichnung
- **WHEN** eine Kompetenz ohne Bezeichnung gespeichert wird
- **THEN** antwortet der Server mit 400

### Requirement: Bewertungsrunden je Kader
Das System SHALL Bewertungsrunden je Kader führen, mit Titel (Pflicht), Datum (Pflicht) und Status offen oder abgeschlossen. Anlegen, Ändern, Abschließen, Wiederöffnen und Löschen SHALL nur, wer `spielerentwicklung: write` für diesen Kader hat. Beim Anlegen SHALL die Runde die zu diesem Zeitpunkt nicht archivierten Kompetenzen samt Reihenfolge übernehmen; spätere Änderungen am Kompetenzprofil (neu, archiviert, umsortiert) SHALL die Kompetenzen einer bestehenden Runde nicht verändern. Eine umbenannte Kompetenz SHALL in allen Runden mit der neuen Bezeichnung erscheinen. Bewertet werden die Mitglieder des Stamm- und des erweiterten Kaders zum Zeitpunkt des Abrufs. Für Übungsgruppen SHALL das Anlegen mit 409 abgelehnt werden. Ohne aktive Kompetenz SHALL das Anlegen mit 409 abgelehnt werden.

#### Scenario: Runde anlegen
- **WHEN** ein Trainer des Kaders eine Runde „Herbst“ mit Datum anlegt
- **THEN** ist sie offen und enthält alle aktiven Kompetenzen in der Reihenfolge des Profils

#### Scenario: Kompetenz nach dem Anlegen archiviert
- **WHEN** nach dem Anlegen einer Runde eine ihrer Kompetenzen archiviert wird
- **THEN** wird die Kompetenz in dieser Runde weiter angezeigt und bewertet, in neuen Runden nicht mehr

#### Scenario: Runde abschließen
- **WHEN** ein Trainer des Kaders die Runde abschließt
- **THEN** lehnt der Server jede weitere Bewertung darin mit 409 ab, bis die Runde wieder geöffnet wird

#### Scenario: Nur lesend
- **WHEN** ein Mitglied mit `spielerentwicklung: read` für den Kader eine Runde anlegen oder abschließen will
- **THEN** antwortet der Server mit 403

#### Scenario: Fremder Kader
- **WHEN** ein Mitglied ohne den Block für diesen Kader dessen Runden oder eine seiner Runden abruft
- **THEN** antwortet der Server mit 404

### Requirement: Bewertung je Bewertendem
In einer offenen Runde SHALL jeder mit `spielerentwicklung: write` für den Kader je Spieler genau eine eigene Bewertung abgeben und ändern können: je Kompetenz der Runde einen ganzzahligen Wert von 1 bis 10 oder keinen Wert, dazu eine Beobachtung und ein nächstes Trainingsziel (je höchstens 2000 Zeichen). Ein Wert außerhalb von 1–10 oder für eine Kompetenz, die nicht zur Runde gehört, SHALL mit 400 abgelehnt werden; ein Spieler, der nicht zum Kader gehört, mit 404. Eine Bewertung ohne Werte und ohne Texte SHALL als zurückgezogen gelten und nicht angezeigt werden. Niemand SHALL die Bewertung eines anderen ändern können. Wer die Runde lesen darf, SHALL je Spieler die Bewertungen aller Bewertenden mit deren Namen sehen, dazu je Kompetenz den Durchschnitt über die abgegebenen Werte und den Gesamtdurchschnitt als Mittel der Kompetenz-Durchschnitte. Die Runde SHALL je Spieler zeigen, wie viele Bewertungen vorliegen.

#### Scenario: Eigene Spalte ausfüllen
- **WHEN** ein Trainer in einer offenen Runde für einen Spieler Passqualität 7 und Wurftechnik 5 einträgt
- **THEN** sehen alle Leseberechtigten seine Werte unter seinem Namen und die Durchschnitte berücksichtigen sie

#### Scenario: Zwei Bewertende
- **WHEN** zwei Trainer Passqualität mit 6 und 8 bewerten und nur einer die Wurftechnik mit 5
- **THEN** zeigt die Runde für Passqualität den Durchschnitt 7,0 und für Wurftechnik 5,0

#### Scenario: Wert außerhalb der Skala
- **WHEN** ein Wert 11 oder 0 gesendet wird
- **THEN** antwortet der Server mit 400 und speichert nichts

#### Scenario: Spieler nicht im Kader
- **WHEN** eine Bewertung für ein Mitglied gesendet wird, das weder im Stamm- noch im erweiterten Kader ist
- **THEN** antwortet der Server mit 404

### Requirement: Entwicklungsverlauf eines Spielers
Das System SHALL für einen Spieler den Verlauf über alle Runden aller Kader liefern, in denen er bewertet wurde, auch über Saisons hinweg: je Runde Datum, Titel, Kader, Status und Gesamtdurchschnitt, wahlweise gefiltert auf einen Bewertenden. Es SHALL das Kompetenzprofil der jüngsten abgeschlossenen Runde (Durchschnitt je Kompetenz), je Bewertendem Anzahl und Durchschnitt seiner Bewertungen sowie die Beobachtungen und Trainingsziele mit Datum und Bewertendem liefern, neueste zuerst. Lesen SHALL, wer `spielerentwicklung: read` vereinsweit trägt oder für einen Kader der aktiven Saison, dem der Spieler (Stamm- oder erweiterter Kader) angehört. Allen anderen SHALL der Server mit 404 antworten.

#### Scenario: Verlauf über zwei Saisons
- **WHEN** ein Spieler in der Vorsaison in Kader A und jetzt in Kader B bewertet wurde und der Trainer von B den Verlauf abruft
- **THEN** sieht er die Runden beider Kader in zeitlicher Reihenfolge

#### Scenario: Filter auf einen Bewertenden
- **WHEN** der Verlauf auf einen Bewertenden gefiltert wird
- **THEN** beruht jeder Durchschnitt nur auf dessen Werten und Runden ohne seine Bewertung entfallen

#### Scenario: Keine abgeschlossene Runde
- **WHEN** ein Spieler nur in offenen Runden bewertet wurde
- **THEN** ist das Kompetenzprofil leer und der Verlauf zeigt die offenen Runden als vorläufig

#### Scenario: Fremder Spieler
- **WHEN** ein Trainer den Verlauf eines Spielers abruft, der keinem seiner Kader der aktiven Saison angehört
- **THEN** antwortet der Server mit 404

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

### Requirement: Entwicklung in Mein Team
Mein Team SHALL für Nutzer mit `spielerentwicklung: read` im Kader der gezeigten Mannschaft einen Reiter „Entwicklung“ zeigen: die offene Runde mit dem eigenen Fortschritt (bewertete Spieler von allen), je Spieler den Durchschnitt der jüngsten Runde, den Trend gegenüber der vorherigen abgeschlossenen Runde und das aktuelle Entwicklungsziel. Spieler, Eltern und Nutzer ohne den Block SHALL den Reiter nicht sehen.

#### Scenario: Trainer sieht den Reiter
- **WHEN** ein Trainer mit `spielerentwicklung: write` im Kader Mein Team öffnet
- **THEN** erscheint der Reiter „Entwicklung“ mit der offenen Runde und „du: 6 von 18“

#### Scenario: Spieler sieht ihn nicht
- **WHEN** ein Spieler desselben Kaders Mein Team öffnet
- **THEN** gibt es keinen Reiter „Entwicklung“

### Requirement: Startseiten-Karte bei offener Runde
Die Startseite SHALL für jede offene Runde in einem Kader, in dem der Nutzer `spielerentwicklung: write` hat, eine Karte mit Kader, Runde und eigenem Fortschritt zeigen, die in Mein Team zur Runde im Reiter „Entwicklung“ führt. Ohne offene Runde oder ohne Schreibrecht SHALL keine Karte erscheinen.

#### Scenario: Offene Runde
- **WHEN** im Kader des Trainers eine Runde offen ist
- **THEN** liefert `GET /api/dashboard` sie in `developmentRounds` mit `ownAssessed` und `players`

#### Scenario: Abgeschlossen
- **WHEN** die Runde abgeschlossen wird
- **THEN** verschwindet die Karte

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

### Requirement: Kompetenzverlauf je Bewertendem
Das System SHALL für einen Spieler je Kompetenz und Runde die Werte jedes Bewertenden und den Durchschnitt über die abgegebenen Werte liefern, über alle Runden, in denen der Spieler bewertet wurde. Ein Bewertender ohne Wert für eine Kompetenz in einer Runde SHALL dort keinen Wert haben (nicht 0); zurückgezogene Bewertungen SHALL nicht erscheinen. Der Durchschnitt einer Kompetenz in einer Runde SHALL derselbe sein wie in der Bewertungsmatrix der Runde. Lesen SHALL nach denselben Regeln wie der Entwicklungsverlauf; allen anderen SHALL der Server mit 404 antworten.

#### Scenario: Zwei Trainer, eine Lücke
- **WHEN** in Runde 1 Trainer A Passqualität mit 5 und Trainer B mit 4 bewertet und in Runde 2 nur Trainer A mit 7
- **THEN** liefert der Kompetenzverlauf für Passqualität in Runde 1 die Werte 5 und 4 mit Durchschnitt 4,5 und in Runde 2 nur den Wert von A mit Durchschnitt 7,0

#### Scenario: Spieler oder Eltern
- **WHEN** ein Spieler oder ein Elternteil den Verlauf abruft
- **THEN** antwortet der Server mit 404

### Requirement: Entwicklungskurven in der Spielerakte
Die Spielerakte SHALL im Reiter Entwicklung je Kompetenz ein Diagramm zeigen mit einer Linie je Bewertendem und dem Durchschnitt über alle Bewertenden als hervorgehobener Linie, dazu die Veränderung des Durchschnitts seit der ersten Runde. Ein eigenes Diagramm des Gesamtdurchschnitts über die Runden SHALL die Spielerakte nicht zeigen. Eine Legende SHALL Bewertende ein- und ausblenden. Fehlende Werte SHALL als Lücke erscheinen, offene Runden als vorläufig gekennzeichnet sein. Liegen die Werte der Bewertenden einer Kompetenz in der jüngsten Runde mindestens 2 Punkte auseinander, SHALL die Kompetenz einen Hinweis auf die Abweichung tragen. Ein Klick auf eine Kompetenz SHALL ein Detail mit großem Diagramm, einer Tabelle Bewertende × Runde und den dieser Kompetenz zugeordneten Notizen öffnen; derselbe Detailblick SHALL aus der Bewertungsmatrix einer Runde erreichbar sein.

#### Scenario: Trainer blendet einen Kollegen aus
- **WHEN** ein Trainer in der Legende einen Bewertenden abwählt
- **THEN** verschwinden dessen Linien aus allen Diagrammen der Seite, der Durchschnitt bleibt unverändert

#### Scenario: Abweichung
- **WHEN** in der jüngsten Runde ein Trainer Abwehrverhalten mit 6 und ein anderer mit 4 bewertet
- **THEN** trägt Abwehrverhalten den Hinweis „Abweichung 2 Pkt.“

#### Scenario: Neuer Trainer
- **WHEN** ein Trainer erst ab der dritten Runde bewertet
- **THEN** beginnt seine Linie in der dritten Runde und die Tabelle zeigt für die ersten beiden Runden „–“
