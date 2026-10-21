# Spec Delta

## Purpose

Verbindliche Gestaltungsregeln der Oberflächen-Variante `matchday` (Farbe, Form, Fokus, Größen, Rückmeldung), damit jede Seite dieselbe Sprache spricht und die Variante WCAG 2.1 AA für Text erfüllt. Ohne Variante gilt keine dieser Regeln.

## ADDED Requirements

### Requirement: Grün trägt Ink
Unter `<html data-ui="matchday">` MUST jede Schrift und jedes Symbol auf einer Fläche in `brand-green` in `brand-ink` stehen, nie in Weiß. Das gilt für die Typfläche „Training“ (Datumsblock, Kalenderkachel, Typ-Filter, Spaltenkopf der Termine-Tabelle, Hero-Etikett) ebenso wie für die Zusage (Kästchen, Button, Zähler).

#### Scenario: Training-Datumsblock
- **WHEN** die Terminliste unter matchday ein Training zeigt
- **THEN** stehen Wochentag und Tag in `brand-ink` auf `brand-green`

#### Scenario: Zusage-Zähler im Termin-Detail
- **WHEN** das Termin-Detail die Zahl der Zusagen zeigt
- **THEN** stehen Haken und Zahl in `brand-ink` auf `brand-green`

### Requirement: Rückmeldung in einer Darstellung
Unter matchday MUST Kästchen im Termin-Detail, Zelle der Termine-Tabelle und Button der Terminliste je Zustand gleich aussehen: Zusage Ink-Haken auf Grün, Absage weißes Kreuz auf Rot, vielleicht „?“ in weißer Box mit Ink-Rahmen, keine Rückmeldung leere weiße Box mit Ink-Rahmen. Die Box SHALL die Form der Checkbox haben (Parallelogramm, 2-px-Rahmen); zugängliche Bezeichnungen bleiben unverändert.

#### Scenario: Matrix-Zelle Zusage
- **WHEN** die Termine-Tabelle unter matchday eine Zusage zeigt
- **THEN** zeigt die Zelle einen Haken in `brand-ink` auf Grün und kein Daumen-Symbol

#### Scenario: Detail ohne Rückmeldung
- **WHEN** ein Mitglied im Termin-Detail noch nicht geantwortet hat
- **THEN** zeigt seine Zeile eine leere weiße Box mit Ink-Rahmen und dem Label „keine Rückmeldung“

#### Scenario: Klassisch unverändert
- **WHEN** die Termine-Tabelle ohne `data-ui` gerendert wird
- **THEN** zeigt sie die bisherigen Symbole und Farben

### Requirement: Gewählte Rückmeldung im Button
Unter matchday MUST der Rückmelde-Button der Terminliste die gewählte Option gefüllt zeigen (Zusage Grün mit Ink-Haken, Absage Rot mit weißem Kreuz, vielleicht Ink-Fläche mit weißem „?“) und nicht gewählte Optionen als weiße Box mit Ink-Rahmen und Ink-Symbol.

#### Scenario: Vielleicht gewählt
- **WHEN** ein Spieler in der Terminliste „vielleicht“ gewählt hat
- **THEN** ist der „?“-Button Ink gefüllt mit weißem „?“ und die beiden anderen Buttons sind weiße Boxen

### Requirement: Formregel Scherung und Ecken
Unter matchday MUST alles, was man drückt, wählt oder ausfüllt, um −8° geschert sein: Buttons, Header-Controls, Chips, Stempel, einzeilige Felder (Input, Select, Header-Feld), Checkbox, Radio, Rückmelde-Kästchen, Schalter, Ordner-Menü-Knopf, Chat-Werkzeuge, Rechte-Stufen, „Anfragen“. Bei Segment-Umschaltern MUST jedes Segment geschert sein, nicht der Container. Gerade bleiben Flächen (Karten, Kopf, Sheets), Datumsblöcke und mehrzeilige Felder. Rundungen SHALL nur an Avataren erscheinen.

#### Scenario: Schalter geschert
- **WHEN** das Profil unter matchday einen Benachrichtigungs-Schalter zeigt
- **THEN** ist der Schalter als Parallelogramm gezeichnet

#### Scenario: Zähler eckig
- **WHEN** das Termin-Detail die Zähler Zusage/Absage/vielleicht zeigt
- **THEN** haben die Zähler keine abgerundeten Ecken

### Requirement: Fokus in Feldern
Unter matchday MUST ein fokussiertes Eingabefeld (Input, Select, Textarea, Header-Feld, Zahlenfeld) seinen Ink-Rahmen behalten und innen einen 3 px breiten Ring in `brand-accent` zeigen; der Ring MUST mit der Scherung des Feldes laufen. Buttons, Header-Controls, Checkbox und Radio behalten ihren Fokus (3 px `brand-ink` mit Abstand).

#### Scenario: Fokus im Seitenkopf
- **WHEN** ein Nutzer das Suchfeld im Akzent-Seitenkopf fokussiert
- **THEN** ist der Fokus als Akzent-Ring innerhalb des Ink-Rahmens sichtbar

### Requirement: Kopf-Controls auf Akzentflächen gefüllt
Unter matchday MUST neutrale Header-Controls, nicht gewählte Chips und der Zurück-Knopf, die auf einer Akzentfläche stehen (Seitenkopf, Hero, Kopf einer Unterhaltung), mit `brand-accent` gefüllt sein, damit die Spielfeldlinien nicht durch sie hindurchscheinen. Beim Überfahren MUST die Füllung weiß sein. Auf weißem Grund bleiben diese Controls unverändert. Das gilt auf jeder Bildschirmbreite.

#### Scenario: Dienste-Kopf auf dem Handy
- **WHEN** die Dienste-Seite unter matchday bei 360 px gezeigt wird
- **THEN** verlaufen keine Spielfeldlinien innerhalb der Kopf-Buttons

### Requirement: Mindestgrößen und flüssiger Seitentitel
Unter matchday MUST keine Schrift kleiner als 12 px sein. Stempel und Labels der Tab-Leiste MUST mindestens 13 px haben, Zeit-, Orts- und Metaangaben in Karten mindestens 14 px. Der Seitentitel MUST mit der Breite skalieren: höchstens 40 px, mindestens 28 px, bei 360 px rund 32 px. Hero-Titel (Start, Termin-Detail) behalten ihre eigene Größe.

#### Scenario: Kalender-Wochentag
- **WHEN** der Kalender unter matchday bei 390 px die Woche zeigt
- **THEN** sind Wochentage und Kachel-Beschriftungen mindestens 12 px groß

#### Scenario: Langer Titel auf kleinem Handy
- **WHEN** die Seite „Vereinsfunktionen“ unter matchday bei 320 px gezeigt wird
- **THEN** passt der Titel ohne horizontalen Überlauf in den Kopf

### Requirement: Ein Datumsblock
Unter matchday MUST Termin-Karten, Begegnungen der Staffel und Spielbericht-Karten denselben Datumsblock zeigen: 56 px breit, oben bündig, Wochentag klein über dem Tag in Condensed. Wo der Termintyp bekannt ist, trägt der Block die Typfarbe; sonst Ink mit Akzent-Wochentag.

#### Scenario: Staffel-Spielplan
- **WHEN** der Spielplan einer Staffel unter matchday eine Begegnung zeigt
- **THEN** hat ihr Datumsblock dieselbe Breite und Lage wie in der Terminliste

### Requirement: Typstreifen nur an Terminkarten
Unter matchday MUST der farbige Streifen links (Typfarbe) nur an Karten von Terminen, Diensten und Mitfahrten erscheinen und sich aus dem Typ des Termins ergeben, nicht aus der Rahmenfarbe einer Kachel. Andere Kacheln MUST NOT einen Typstreifen tragen.

#### Scenario: Kalenderrahmen ohne Streifen
- **WHEN** der Kalender unter matchday seinen Rahmen zeigt
- **THEN** hat der Rahmen keinen farbigen Streifen links
