## ADDED Requirements

### Requirement: Empfänger einer Dienst-Einladung

Das System SHALL eine Dienst-Einladung nur an Konten richten, die mit einer Stammkader-
Position der aktiven Saison verbunden sind (eigenes Mitglied oder Kind über
`family_links`), deren geleistete und eingetragene Dienste unter der eingestellten
Schwelle (Prozent des Solls) liegen.

Das System SHALL Konten ausnehmen, deren eigenes Mitglied eine in den Einstellungen
ausgenommene Vereinsfunktion trägt, sowie geschlossene und nicht login-fähige Konten.

Das System SHALL einem Konto höchstens eine Einladung je eingestelltem Mindestabstand
senden.

#### Scenario: Elternteil unter der Schwelle
- **WHEN** das Kind eines Elternteils in der mD1 null Dienste bei einem Soll von 4 hat und am Heimspiel in vier Tagen ein Kuchendienst frei ist
- **THEN** bekommt das Elternteil eine Einladung

#### Scenario: Über der Schwelle
- **WHEN** die Familie bereits 3 von 4 Diensten des Solls übernommen hat und die Schwelle 60 % beträgt
- **THEN** entsteht keine Einladung

#### Scenario: Ausgenommene Funktion
- **WHEN** das eigene Mitglied des Kontos die Funktion Trainer trägt und Trainer ausgenommen ist
- **THEN** entsteht keine Einladung, auch wenn das Kind unter der Schwelle liegt

#### Scenario: Erwachsener Spieler
- **WHEN** ein erwachsener Spieler mit eigenem Konto unter der Schwelle liegt und Spieler ausgenommen ist
- **THEN** entsteht keine Einladung

#### Scenario: Mindestabstand
- **WHEN** das Konto vor fünf Tagen eine Einladung bekam und der Mindestabstand 14 Tage beträgt
- **THEN** entsteht keine weitere Einladung

### Requirement: Varianten und Auswahl

Das System SHALL die Varianten Teamziel, Einladung und Countdown kennen und nur
aktivierte Varianten verwenden. Eine Variante SHALL nur anwendbar sein, wenn mindestens
ein freier, für Eltern offener Dienst einer Mannschaft des Kontos existiert.

Im Modus „gezielt“ SHALL das System die erste anwendbare Variante in der Reihenfolge
Einladung, Countdown, Teamziel wählen, im Modus „zufällig“ eine anwendbare zufällig.

Das System SHALL je Anlass (Spiel, Spieltag, Team und Woche) einem Konto höchstens eine
Einladung anlegen.

#### Scenario: Gezielt bevorzugt die konkrete Einladung
- **WHEN** für ein Konto Einladung und Teamziel anwendbar sind und der Modus „gezielt“ ist
- **THEN** wird die Variante Einladung gewählt

#### Scenario: Kein freier Dienst
- **WHEN** alle Dienste der Mannschaften des Kontos in den nächsten 21 Tagen besetzt sind
- **THEN** entsteht keine Einladung

#### Scenario: Abgeschaltete Variante
- **WHEN** nur Teamziel aktiviert ist
- **THEN** entstehen keine Einladungen der Varianten Einladung und Countdown

### Requirement: Täglicher Lauf

Das System SHALL Einladungen höchstens einmal am Tag zwischen 17 und 20 Uhr (Ortszeit
Berlin) anlegen und nur, wenn die Dienst-Motivation eingeschaltet ist. Jede neue
Einladung SHALL über die Kategorie `dienst_einladungen` als Push und Event-Log-Eintrag
versandt werden, nie als Mail. Der Text SHALL keine persönliche Bilanz, keinen Vergleich
und keine Namen anderer Familien enthalten.

#### Scenario: Ausgeschaltet
- **WHEN** die Dienst-Motivation ausgeschaltet ist
- **THEN** legt der Lauf keine Einladung an

#### Scenario: Zweiter Lauf am selben Tag
- **WHEN** der Lauf um 17 Uhr Einladungen angelegt hat und um 18 Uhr erneut startet
- **THEN** legt er keine weitere Einladung an

### Requirement: Einladungs-Feed und Antwort

Das System SHALL unter `GET /api/duty-nudges/pending` die eigenen, noch nicht gesehenen
Einladungen der letzten 7 Tage liefern, deren Inhalt live gerechnet ist, und nur solche
mit mindestens einem freien Dienst. Ist der Anzeige-Schalter der Kategorie aus, SHALL die
Liste leer sein.

Das System SHALL unter `POST /api/duty-nudges/{id}/respond` die Antworten `accepted`,
`declined` und `seen` annehmen und die Einladung als gesehen markieren. Eine fremde oder
unbekannte Einladung SHALL mit HTTP 404 beantwortet werden, eine ungültige Antwort mit 400.

Nach dem Eintragen aus der Einladung SHALL die App eine Danke-Karte zeigen, sofern sie in
den Einstellungen aktiviert ist.

#### Scenario: Diesmal nicht
- **WHEN** ein Nutzer seine Einladung mit `declined` beantwortet
- **THEN** antwortet der Server mit HTTP 204 und die Einladung fehlt in `pending`

#### Scenario: Fremde Einladung
- **WHEN** ein Nutzer die Einladung eines anderen Nutzers beantwortet
- **THEN** antwortet der Server mit HTTP 404

#### Scenario: Ich bin dabei
- **WHEN** ein Nutzer in der Einladung „Ich bin dabei“ tippt
- **THEN** trägt die App ihn für den Dienst ein, meldet `accepted` und zeigt die Danke-Karte

### Requirement: Einstellungen der Dienst-Motivation

Das System SHALL unter `GET`/`PUT /api/settings/duty-nudges` (Recht
`dienste_verwaltung: write`) Ein/Aus, Varianten, Modus, Schwelle (10–100 %),
Mindestabstand (7–60 Tage), Danke-Karte und ausgenommene Vereinsfunktionen lesen und
schreiben. Der Default ist ausgeschaltet; ausgenommen sind Trainer, Vorstand, sportliche
Leitung und Spieler. `GET` SHALL die aktiven Vereinsfunktionen als Auswahl und die Zahl
der Konten liefern, die heute unter der Schwelle lägen.

#### Scenario: Unbekannte Funktion
- **WHEN** `PUT` eine ausgenommene Funktion enthält, die es nicht gibt
- **THEN** antwortet der Server mit HTTP 400

#### Scenario: Ohne Recht
- **WHEN** ein Nutzer ohne `dienste_verwaltung: write` die Einstellungen schreibt
- **THEN** antwortet der Server mit HTTP 403
