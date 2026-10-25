# ergebnis-meldung Specification

## Purpose
TBD - created by archiving change ergebnis-meldung. Update Purpose after archive.

## Requirements

### Requirement: Neuer Endstand einer eigenen Begegnung wird einmal gemeldet

Das System SHALL eine Ergebnis-Meldung anlegen, wenn eine Begegnung mit Vereinsbezug
(eine BWHV-Begegnung, die einem Spieltermin des Vereins zugeordnet ist) beim Abruf einen
Endstand **und** einen freigegebenen Spielbericht (`sGID`) trägt. Ein Spielstand ohne
`sGID` ist ein Zwischenstand und SHALL keine Meldung auslösen.

Das System SHALL je Begegnung höchstens eine Ergebnis-Meldung anlegen. Eine spätere
Änderung des Endstands (Korrektur, Umwertung) SHALL keine weitere Meldung auslösen.

Das System SHALL keine Ergebnis-Meldung für Begegnungen anlegen, deren Spieldatum vor
dem Vortag (Ortszeit Berlin) liegt.

Das System SHALL für Begegnungen ohne Vereinsbezug keine Ergebnis-Meldung anlegen.

Die Meldung SHALL den Mannschaftsnamen in der Langform, den Gegner, den Endstand aus
Sicht der eigenen Mannschaft, Heim/Auswärts und, sofern vorhanden, den Halbzeitstand
enthalten. Ihr Sprungziel SHALL für die Zielgruppe „Meine Mannschaft" die Detailseite des
Spieltermins sein, für „Alle Mannschaften" die Staffel (den Termin sehen nur Kader, Eltern
und Spielbetrieb).

Das System SHALL einen Termin, an dem zwei eigene Mannschaften beteiligt sind, nicht
melden, weil sich die Seiten nicht zuordnen lassen.

#### Scenario: Zwischenstand löst keine Meldung aus
- **WHEN** der Abruf für eine laufende eigene Begegnung den Stand 14:12 ohne `sGID` speichert
- **THEN** entsteht keine Ergebnis-Meldung

#### Scenario: Endstand mit Spielbericht löst eine Meldung aus
- **WHEN** der Abruf für eine heutige eigene Begegnung den Endstand 28:24 mit `sGID` speichert, auch wenn der Stand schon vorher ohne `sGID` bekannt war
- **THEN** entsteht genau eine Ergebnis-Meldung für diese Begegnung

#### Scenario: Korrektur löst keine zweite Meldung aus
- **WHEN** ein späterer Abruf den Endstand derselben Begegnung auf 28:23 ändert
- **THEN** entsteht keine weitere Ergebnis-Meldung und kein weiterer Push

#### Scenario: Wiederholter Abruf ohne Änderung
- **WHEN** zwei aufeinanderfolgende Abrufe denselben Endstand liefern
- **THEN** existiert weiterhin genau eine Ergebnis-Meldung

#### Scenario: Erstbefüllung meldet keine alten Spiele
- **WHEN** der manuelle Komplettabruf Endstände für Begegnungen der letzten drei Monate erstmals speichert
- **THEN** entsteht nur für Begegnungen von heute und gestern eine Ergebnis-Meldung

#### Scenario: Vereinsfremdes Mitglied springt zur Staffel
- **WHEN** ein Nutzer der Zielgruppe „Alle Mannschaften" die Meldung öffnet
- **THEN** führt das Sprungziel zur Staffel, nicht zum Termin

#### Scenario: Fremde Begegnung wird nicht gemeldet
- **WHEN** eine Begegnung zweier fremder Vereine einen Endstand bekommt
- **THEN** entsteht keine Ergebnis-Meldung

### Requirement: Zielgruppen „Meine Mannschaft" und „Alle Mannschaften"

Das System SHALL zu jeder Ergebnis-Meldung zwei disjunkte Zielgruppen bilden:

- „Meine Mannschaft": die Empfängermenge des zugehörigen Spieltermins (Stammkader und
  erweiterter Kader samt Eltern sowie die Trainer der beteiligten Mannschaft in der
  aktiven Saison).
- „Alle Mannschaften": alle übrigen Nutzerkonten des Vereins.

Ein Nutzer SHALL zu einer Meldung höchstens einer der beiden Zielgruppen angehören.
„Meine Mannschaft" hat Vorrang.

#### Scenario: Spieler gehört zu „Meine Mannschaft"
- **WHEN** ein Ergebnis der Männer 2 gemeldet wird und Nutzer A im Kader der Männer 2 steht
- **THEN** gehört A zur Zielgruppe „Meine Mannschaft" und nicht zu „Alle Mannschaften"

#### Scenario: Elternteil eines Spielers
- **WHEN** ein Ergebnis der mB1 gemeldet wird und Nutzer B Elternteil eines mB1-Spielers ist
- **THEN** gehört B zur Zielgruppe „Meine Mannschaft"

#### Scenario: Übriges Vereinsmitglied
- **WHEN** ein Ergebnis der Männer 2 gemeldet wird und Nutzer C keinen Bezug zu diesem Kader hat
- **THEN** gehört C zur Zielgruppe „Alle Mannschaften"

### Requirement: Push je Zielgruppe mit Opt-out

Das System SHALL zu jeder Ergebnis-Meldung eine Push-Nachricht an die Zielgruppe
„Meine Mannschaft" in der Kategorie `ergebnisse_eigene` und an die Zielgruppe „Alle
Mannschaften" in der Kategorie `ergebnisse_verein` senden, jeweils nur an Nutzer, die
Push für diese Kategorie nicht abgeschaltet haben. Push SHALL ohne gespeicherte
Präferenz eingeschaltet sein.

Die Meldung SHALL im Ereignis-Protokoll für jeden Nutzer der Zielgruppe „Meine
Mannschaft" stehen. Für „Alle Mannschaften" SHALL sie nur bei Nutzern stehen, die für
`ergebnisse_verein` Push oder Anzeige eingeschaltet haben. Wer beides abschaltet,
erklärt damit, dass ihn die Ergebnisse anderer Mannschaften nicht betreffen.

Ergebnis-Meldungen SHALL keine E-Mail auslösen.

#### Scenario: Push an die eigene Mannschaft
- **WHEN** ein Ergebnis gemeldet wird und ein Spieler der Mannschaft keine Präferenz gespeichert hat
- **THEN** erhält er eine Push-Nachricht mit Endstand und Gegner

#### Scenario: Opt-out „Alle Mannschaften – Push"
- **WHEN** Nutzer C für `ergebnisse_verein` Push abgeschaltet hat und ein Ergebnis einer fremden Vereinsmannschaft gemeldet wird
- **THEN** erhält C keine Push-Nachricht

#### Scenario: Beide Schalter für „Alle Mannschaften" aus
- **WHEN** Nutzer C für `ergebnisse_verein` Push und Anzeige abgeschaltet hat
- **THEN** entsteht für C zu Ergebnissen anderer Mannschaften auch kein Eintrag im Ereignis-Protokoll

#### Scenario: Eigene Mannschaft bleibt im Protokoll
- **WHEN** ein Spieler für `ergebnisse_eigene` Push und Anzeige abgeschaltet hat
- **THEN** steht das Ergebnis seiner Mannschaft dennoch in seinem Ereignis-Protokoll

### Requirement: Ergebnis-Anzeige in der App

Das System SHALL einem eingeloggten Nutzer die Ergebnis-Meldungen der letzten 48 Stunden
liefern, die er noch nicht bestätigt hat und für deren Zielgruppe er die Anzeige nicht
abgeschaltet hat (`GET /api/game-results/pending`). Die Anzeige SHALL ohne gespeicherte
Präferenz eingeschaltet sein.

Hat der Nutzer alle offenen Meldungen ausgeblendet, SHALL die App sie still bestätigen.

Das System SHALL dem Nutzer erlauben, alle bis zu einer Meldung gelieferten Ergebnisse als
gesehen zu bestätigen (`POST /api/game-results/ack` mit der höchsten gesehenen ID). Die
Bestätigung SHALL nur vorwärts wirken. Eine kleinere ID als die bereits bestätigte SHALL
den Stand nicht zurücksetzen.

Die App SHALL offene Meldungen beim Start, beim Zurückkehren in den Vordergrund und beim
Eingang einer Ergebnis-Push-Nachricht abfragen und sie in **einem** Modal anzeigen,
eigene Mannschaften zuerst. Schließen des Modals SHALL die angezeigten Meldungen
bestätigen. Die Zielgruppe einer Meldung SHALL beim Lesen gegen die aktuelle Zugehörigkeit
bestimmt werden.

#### Scenario: Offene Meldung wird angezeigt
- **WHEN** ein Spieler die App öffnet und ein Ergebnis seiner Mannschaft seit seiner letzten Bestätigung gemeldet wurde
- **THEN** liefert `GET /api/game-results/pending` diese Meldung mit HTTP 200 und die App zeigt das Modal

#### Scenario: Bestätigte Meldung erscheint nicht erneut
- **WHEN** der Nutzer das Modal geschlossen hat und die App erneut öffnet
- **THEN** liefert `GET /api/game-results/pending` diese Meldung nicht mehr

#### Scenario: Mehrere Ergebnisse in einem Modal
- **WHEN** an einem Spieltag fünf Ergebnisse gemeldet wurden und der Nutzer die App abends öffnet
- **THEN** zeigt die App ein einziges Modal mit allen fünf Ergebnissen

#### Scenario: Anzeige „Alle Mannschaften" abgeschaltet
- **WHEN** Nutzer C für `ergebnisse_verein` die Anzeige abgeschaltet hat
- **THEN** liefert `GET /api/game-results/pending` ihm keine Ergebnisse anderer Mannschaften

#### Scenario: Ältere Meldungen verfallen
- **WHEN** eine Meldung älter als 48 Stunden ist und nie bestätigt wurde
- **THEN** wird sie nicht mehr geliefert

#### Scenario: Bestätigung wirkt nur vorwärts
- **WHEN** ein Nutzer bis ID 12 bestätigt hat und `POST /api/game-results/ack` mit ID 8 sendet
- **THEN** antwortet der Server mit HTTP 204 und der bestätigte Stand bleibt 12

#### Scenario: Ungültige Bestätigung
- **WHEN** `POST /api/game-results/ack` ohne gültige positive ID aufgerufen wird
- **THEN** antwortet der Server mit HTTP 400

#### Scenario: Nicht eingeloggt
- **WHEN** `GET /api/game-results/pending` ohne gültiges Token aufgerufen wird
- **THEN** antwortet der Server mit HTTP 401

### Requirement: Platzierungs-Meldung am Saisonende

Das System SHALL eine Platzierungs-Meldung anlegen, wenn eine Staffel mit Vereinsbezug
abgeschlossen ist, für jede eigene Mannschaft der Abschlusstabelle, gleich auf welchem
Platz. Abgeschlossen ist eine Staffel, wenn keine Begegnung ohne Endstand mehr aussteht;
eine Begegnung ohne Endstand, die länger als 21 Tage zurückliegt (spielfrei,
abgesetzt), zählt nicht als ausstehend. Kürzer zurückliegende halten die Staffel offen,
weil ein Endstand oder Urteil nachgereicht werden kann.

Das System SHALL je Staffel und Mannschaft höchstens eine Platzierungs-Meldung anlegen.
Für Staffeln, deren letzte Begegnung mehr als drei Tage zurückliegt, SHALL es keine
anlegen.

#### Scenario: Meisterschaft
- **WHEN** die letzte Begegnung einer Staffel ihren Endstand bekommt und die eigene Mannschaft in der Tabelle auf Platz 1 steht
- **THEN** entsteht eine Platzierungs-Meldung mit Platz 1, und Push und Modal nennen die Meisterschaft

#### Scenario: Platz 4 und schlechter
- **WHEN** die Staffel abgeschlossen ist und die eigene Mannschaft auf Platz 7 steht
- **THEN** entsteht eine Platzierungs-Meldung mit Platz 7; der Push-Titel lautet „Platz 7: <Mannschaft>" ohne Ausrufezeichen

#### Scenario: Staffel noch nicht abgeschlossen
- **WHEN** die eigene Mannschaft auf Platz 1 steht, aber noch eine Begegnung der Staffel ohne Endstand ist
- **THEN** entsteht keine Platzierungs-Meldung

#### Scenario: Abgesetzte Begegnung hält die Staffel nicht offen
- **WHEN** die letzte Begegnung gespielt ist und eine abgesetzte Begegnung von vor einem Monat keinen Endstand trägt
- **THEN** entsteht die Platzierungs-Meldung

#### Scenario: Wiederholter Abruf
- **WHEN** eine abgeschlossene Staffel erneut abgerufen wird
- **THEN** entsteht keine zweite Platzierungs-Meldung

#### Scenario: Altes Saisonende bei Ersteinrichtung
- **WHEN** eine Staffel zugeordnet wird, deren letzte Begegnung zwei Wochen zurückliegt
- **THEN** entsteht keine Platzierungs-Meldung

### Requirement: Platzierungen nutzen dieselben Zielgruppen und Schalter

Das System SHALL Platzierungs-Meldungen an dieselben Zielgruppen und über dieselben
Kategorien und Schalter wie Ergebnis-Meldungen ausliefern. Eine Platzierungs-Meldung
SHALL nicht gebündelt werden. Die App SHALL sie in einer eigenen, hervorgehobenen
Darstellung mit Pokal (Platz 1), Medaille (Platz 2, 3) oder Holzmedaille mit der
Platznummer (ab Platz 4) zeigen, vor allen Ergebnissen.

#### Scenario: Platzierung im Modal
- **WHEN** ein Nutzer eine offene Platzierungs-Meldung und zwei offene Ergebnisse hat
- **THEN** zeigt die App zuerst die Platzierung mit Grafik, danach die Ergebnisse, und Schließen bestätigt alle

#### Scenario: Holzmedaille ab Platz 4
- **WHEN** ein Nutzer nur eine offene Platzierungs-Meldung mit Platz 11 hat
- **THEN** zeigt die Karte eine Holzmedaille mit „11" und „Platz 11", ohne Konfetti, und das Modal heißt „Saisonabschluss"

#### Scenario: Platzierung nicht gebündelt
- **WHEN** in einem Lauf eine Platzierung und drei Ergebnisse fremder Mannschaften entstehen
- **THEN** erhält ein Nutzer der Zielgruppe „Alle Mannschaften" einen eigenen Push für die Platzierung und einen gebündelten für die Ergebnisse
