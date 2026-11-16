# kinderschutz-nachweise Specification

## Purpose
TBD - created by archiving change kinderschutz-nachweise. Update Purpose after archive.

## Requirements

### Requirement: Nachweispflicht aus der Vereinsfunktion
Eine Vereinsfunktion SHALL die Eigenschaft „Kinderschutz-Nachweise nötig“ tragen können. Ein Mitglied SHALL nachweispflichtig sein, wenn es nicht ausgetreten ist (`status <> 'ausgetreten'`) und mindestens eine nicht archivierte Funktion mit dieser Eigenschaft trägt, egal ob vereinsweit oder mannschaftsgebunden. Die Eigenschaft SHALL wie die übrigen Eigenschaften einer Funktion nur die System-Rolle `admin` ändern. Die Migration SHALL sie für die Systemfunktion `trainer` setzen.

#### Scenario: Trainer ist pflichtig
- **WHEN** ein aktives Mitglied die Funktion `trainer` trägt
- **THEN** erscheint es in der Kinderschutz-Übersicht

#### Scenario: Funktion ohne Eigenschaft
- **WHEN** ein Mitglied nur Funktionen ohne die Eigenschaft trägt
- **THEN** erscheint es nicht in der Kinderschutz-Übersicht

#### Scenario: Ausgetreten
- **WHEN** ein Mitglied mit pflichtiger Funktion den Status `ausgetreten` hat
- **THEN** erscheint es nicht in der Kinderschutz-Übersicht

#### Scenario: Eigenschaft durch Nicht-Admin
- **WHEN** ein Nutzer ohne System-Rolle `admin` die Eigenschaft an einer Funktion ändern will
- **THEN** antwortet der Server mit 403 und die Funktion bleibt unverändert

### Requirement: Nachweisarten und Erfassung
Das System SHALL genau die Nachweisarten `ehrenkodex`, `selbstverpflichtung`, `fuehrungszeugnis` und `schulung` kennen. Über `POST /api/members/{id}/child-protection` mit `{kind}` (Ehrenkodex, Selbstverpflichtung: nur „vorgelegt“, Datum = Erfassungstag), `{kind, done_on: "YYYY-MM"}` (Schulung) bzw. `{kind, issued_on: "YYYY-MM", no_relevant_entry: true}` (Führungszeugnis) SHALL ein Nutzer mit vereinsweit `kinderschutz: write` einen Nachweis erfassen; gespeichert werden Art, Datum, wer erfasst hat und wann. Schulung und Führungszeugnis SHALL nur als Monat (Monatserster) gespeichert werden, ein Monat in der Zukunft SHALL 400 ergeben. Beim Führungszeugnis SHALL kein Datum der Einsichtnahme gespeichert werden; verlangt werden `issued_on` und `no_relevant_entry: true`. Das System SHALL keine Datei und keinen Inhalt des Führungszeugnisses annehmen oder speichern. Einträge SHALL als Verlauf erhalten bleiben; maßgeblich für den Status ist je Art der Eintrag mit dem jüngsten Bezugsdatum. Über `DELETE /api/child-protection/records/{id}` SHALL ein fehlerhafter Eintrag mit `kinderschutz: write` gelöscht werden können. Jede Änderung SHALL `child-protection` broadcasten.

#### Scenario: Schulung erfassen
- **WHEN** ein Nutzer mit `kinderschutz: write` für ein Mitglied `{kind: "schulung", done_on: "2026-10"}` sendet
- **THEN** antwortet der Server mit 201 und der Eintrag nennt den erfassenden Nutzer und den Zeitpunkt

#### Scenario: Führungszeugnis ohne Ausstellungsdatum
- **WHEN** ein Führungszeugnis ohne `issued_on` oder ohne `no_relevant_entry: true` erfasst werden soll
- **THEN** antwortet der Server mit 400 und speichert nichts

#### Scenario: Ehrenkodex ohne Datum
- **WHEN** `{kind: "ehrenkodex"}` ohne Datum gesendet wird
- **THEN** antwortet der Server mit 201 und vermerkt den Nachweis als vorgelegt

#### Scenario: Datum in der Zukunft
- **WHEN** der Monat nach dem laufenden Monat liegt
- **THEN** antwortet der Server mit 400

#### Scenario: Unbekannte Art
- **WHEN** `kind` keine der vier Arten ist
- **THEN** antwortet der Server mit 400

#### Scenario: Ohne Schreibrecht
- **WHEN** ein Nutzer ohne `kinderschutz: write` einen Nachweis erfassen oder löschen will
- **THEN** antwortet der Server mit 403

#### Scenario: Unbekanntes Mitglied
- **WHEN** das Mitglied nicht existiert
- **THEN** antwortet der Server mit 404

#### Scenario: Korrektur
- **WHEN** ein Nutzer mit `kinderschutz: write` einen Eintrag löscht
- **THEN** antwortet der Server mit 204, und der Status ergibt sich aus dem jüngsten verbleibenden Eintrag dieser Art

### Requirement: Gültigkeit und Status
Je Nachweisart SHALL eine Gültigkeit in ganzen Monaten einstellbar sein (0 = unbefristet), mit den Vorgaben Führungszeugnis 60, Schulung 48, Ehrenkodex 0, Selbstverpflichtung 0. Lesen SHALL `GET /api/settings/child-protection` mit `kinderschutz: read`, ändern `PUT /api/settings/child-protection` mit `kinderschutz: write` (Werte 0 bis 120, sonst 400). Das Bezugsdatum SHALL beim Führungszeugnis das Ausstellungsdatum sein, sonst `done_on`. Je Person und Art SHALL der Status `missing` (kein Eintrag), `valid`, `expiring` (Ablauf in höchstens 56 Tagen) oder `expired` (Ablaufdatum vor heute) lauten. Der Status SHALL bei jeder Abfrage aus der aktuellen Einstellung berechnet werden, sodass eine geänderte Frist sofort für alle Einträge gilt.

#### Scenario: Führungszeugnis läuft bald ab
- **WHEN** die Gültigkeit 60 Monate beträgt und ein Führungszeugnis vor 59 Monaten und zwei Wochen ausgestellt wurde
- **THEN** ist sein Status `expiring`

#### Scenario: Unbefristet
- **WHEN** die Gültigkeit des Ehrenkodex 0 ist und ein Ehrenkodex vor zehn Jahren erfasst wurde
- **THEN** ist sein Status `valid` und er hat kein Ablaufdatum

#### Scenario: Frist geändert
- **WHEN** die Gültigkeit der Schulung von 48 auf 24 Monate gesenkt wird
- **THEN** zeigen Schulungen, die älter als 24 Monate sind, sofort `expired`

#### Scenario: Ungültige Frist
- **WHEN** eine Gültigkeit von -1 oder 121 gespeichert werden soll
- **THEN** antwortet der Server mit 400

### Requirement: Übersicht
`GET /api/child-protection` SHALL mit vereinsweit `kinderschutz: read` alle nachweispflichtigen Mitglieder liefern, je Mitglied Name, die pflichtig machenden Funktionen und je Nachweisart Status, Bezugsdatum und Ablaufdatum. Mit `?open=1` SHALL die Liste nur Mitglieder enthalten, bei denen mindestens ein Nachweis nicht `valid` ist. `GET /api/members/{id}/child-protection` SHALL den Verlauf aller Einträge eines Mitglieds liefern. Ohne `kinderschutz: read` SHALL beides mit 403 antworten, die Personenroute für fremde Mitglieder mit 404.

#### Scenario: Übersicht mit Leserecht
- **WHEN** ein Nutzer mit `kinderschutz: read` die Übersicht abruft
- **THEN** enthält sie jeden pflichtigen Trainer mit dem Status seiner vier Nachweise

#### Scenario: Nur offene
- **WHEN** er `?open=1` abruft
- **THEN** fehlen Mitglieder, deren vier Nachweise alle `valid` sind

#### Scenario: Ohne Leserecht
- **WHEN** ein Trainer ohne `kinderschutz: read` die Übersicht abruft
- **THEN** antwortet der Server mit 403

#### Scenario: Fremder Verlauf ohne Leserecht
- **WHEN** ein Nutzer ohne `kinderschutz: read` den Verlauf eines fremden Mitglieds abruft
- **THEN** antwortet der Server mit 404

### Requirement: Eigener Stand im Profil
`GET /api/me/child-protection` SHALL für jeden angemeldeten Nutzer den Status seiner vier Nachweise liefern (Status, Bezugsdatum, Ablaufdatum, ohne Angabe, wer erfasst hat), sofern sein verknüpftes Mitglied pflichtig ist oder Einträge hat; sonst SHALL die Antwort `{"required": false, "items": []}` sein. Das Profil SHALL diesen Stand nur anzeigen, eine Erfassung durch die Person selbst SHALL es nicht geben.

#### Scenario: Trainer sieht eigenen Stand
- **WHEN** ein pflichtiger Trainer sein Profil öffnet
- **THEN** sieht er die vier Nachweise mit Status und Ablaufdatum, ohne Bearbeiten-Aktion

#### Scenario: Nicht pflichtig
- **WHEN** ein Spieler ohne pflichtige Funktion und ohne Einträge sein Profil öffnet
- **THEN** zeigt das Profil keine Kinderschutz-Karte

### Requirement: Löschfrist für Führungszeugnis-Angaben
Das System SHALL je Mitglied festhalten, wann es zuletzt nachweispflichtig war. Ein täglicher Scheduler-Lauf SHALL alle Führungszeugnis-Einträge eines Mitglieds löschen, das seit mehr als drei Monaten nicht mehr (§ 72a Abs. 5 SGB VIII; fest, nicht einstellbar) nachweispflichtig ist. Für ein Mitglied mit Führungszeugnis-Einträgen, das nie als pflichtig erfasst wurde, SHALL die Frist mit dem ersten Lauf beginnen. Andere Nachweisarten SHALL davon unberührt bleiben.

#### Scenario: Funktion abgegeben
- **WHEN** ein Trainer seine pflichtige Funktion abgibt und der Lauf drei Monate und einen Tag später läuft
- **THEN** sind seine Führungszeugnis-Einträge gelöscht, Ehrenkodex, Selbstverpflichtung und Schulung bestehen weiter

#### Scenario: Weiter pflichtig
- **WHEN** ein Mitglied durchgehend eine pflichtige Funktion trägt
- **THEN** bleiben seine Führungszeugnis-Einträge unabhängig von ihrem Alter erhalten

#### Scenario: Innerhalb der Frist wieder pflichtig
- **WHEN** ein Mitglied nach zwei Monaten ohne pflichtige Funktion wieder eine bekommt
- **THEN** bleiben seine Führungszeugnis-Einträge erhalten und die Frist beginnt neu, sobald es die Funktion wieder abgibt
