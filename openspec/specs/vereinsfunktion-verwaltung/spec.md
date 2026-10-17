# vereinsfunktion-verwaltung Specification

## Purpose
Regelt, wer Vereinsfunktionen und ihre Rechte anlegen, ändern, archivieren und zuweisen darf, schützt vor Selbstbegünstigung und beschreibt die Verwaltungsoberfläche.

## Requirements

### Requirement: Funktionen verwalten
`admin` und `vorstand` SHALL Funktionen über `GET /api/club-functions`, `POST /api/club-functions`, `PUT /api/club-functions/{id}` und `POST /api/club-functions/{id}/archive` lesen, anlegen, ändern und archivieren können. Alle anderen Nutzer SHALL 403 erhalten. Jede schreibende Route SHALL das Event `permissions-changed` an betroffene Nutzer und das Event `club-functions` an alle senden.

#### Scenario: Admin legt Funktion an
- **WHEN** ein Admin eine Funktion „Jugendleitung“ (vereinsweit, `mitglieder: read`) anlegt
- **THEN** antwortet der Server mit 201, und die Funktion steht in der Auswahlliste des Mitgliedsformulars

#### Scenario: Trainer ohne Pflegerecht
- **WHEN** ein Nutzer mit Funktion `trainer`, aber ohne System-Rolle `admin` und ohne Funktion `vorstand`, eine Funktion anlegt
- **THEN** antwortet der Server mit 403

### Requirement: Unveränderlicher Schlüssel
Beim Anlegen SHALL der Server aus dem Label einen eindeutigen Schlüssel erzeugen. Der Schlüssel SHALL danach unveränderlich sein; Umbenennen ändert nur das Label.

#### Scenario: Umbenennen
- **WHEN** die Funktion mit Schlüssel `vorstand` in „Präsidium“ umbenannt wird
- **THEN** bleibt der Schlüssel `vorstand`, und bestehende Zuweisungen, Dienst-Zielgruppen und Ordnerrechte gelten weiter

### Requirement: Archivieren statt Löschen
Funktionen SHALL archiviert statt gelöscht werden. Systemfunktionen SHALL NOT archivierbar sein. Archivierte Funktionen SHALL in der Auswahlliste für neue Zuweisungen fehlen und bei bestehenden Zuweisungen sichtbar als archiviert gekennzeichnet sein.

#### Scenario: Systemfunktion archivieren
- **WHEN** jemand die Funktion `spieler` archivieren will
- **THEN** antwortet der Server mit 409

### Requirement: Sensible Blöcke nur durch admin
Nur die System-Rolle `admin` SHALL einer Funktion die Blöcke `finanzen` oder `nutzer` in irgendeiner Stufe oder `mitglieder` in der Stufe `write` geben oder entziehen dürfen. Ein Versuch durch `vorstand` SHALL mit 403 abgewiesen werden und nichts ändern.

#### Scenario: Vorstand vergibt Finanzrecht
- **WHEN** ein Vorstand einer Funktion `finanzen: read` geben will
- **THEN** antwortet der Server mit 403, und die Funktion bleibt unverändert

#### Scenario: Vorstand vergibt nicht-sensibles Recht
- **WHEN** ein Vorstand einer Funktion, die er nicht selbst innehat, `kader: read` gibt
- **THEN** antwortet der Server mit Erfolg

### Requirement: Keine Änderung eigener Funktionen durch den Vorstand
Ein Nutzer ohne System-Rolle `admin` SHALL keine Funktion ändern oder archivieren dürfen, die er zum Zeitpunkt der Anfrage selbst innehat; maßgeblich ist die Datenbank, nicht der Token.

#### Scenario: Vorstand ändert Funktion Vorstand
- **WHEN** ein Vorstand der Funktion `vorstand` ein weiteres Recht geben will
- **THEN** antwortet der Server mit 403

#### Scenario: Funktion erst nach Token-Ausstellung erhalten
- **WHEN** einem Vorstand eine Funktion zugewiesen wurde, nachdem sein Token ausgestellt war, und er sie dann ändern will
- **THEN** antwortet der Server mit 403

### Requirement: Eigenschaften nur durch admin
Geltungsbereich, „extern erlaubt“, „Leitungsgruppe“, „Chat-Sichtbarkeit als Default“ und „zählt als Spieler“ SHALL nur durch die System-Rolle `admin` geändert werden; `vorstand` SHALL nur Label und Beschreibung setzen.

#### Scenario: Vorstand ändert Geltungsbereich
- **WHEN** ein Vorstand eine Funktion von mannschaftsgebunden auf vereinsweit umstellen will
- **THEN** antwortet der Server mit 403

### Requirement: Zuweisung an Mitglieder
Wer Mitglieder bearbeiten darf (`mitglieder: write`), SHALL Funktionen anderen Mitgliedern zuweisen und entziehen dürfen, auch Funktionen mit sensiblen Blöcken. Ein Nutzer ohne System-Rolle `admin` SHALL die Funktionen seines eigenen Mitglieds weder hinzufügen noch entfernen dürfen, auch nicht über das Verknüpfen oder Lösen seines Kontos mit einem Mitglied, das Funktionen trägt.

#### Scenario: Vorstand trägt neuen Kassierer ein
- **WHEN** ein Vorstand einem anderen Mitglied die Funktion `kassierer` zuweist
- **THEN** antwortet der Server mit Erfolg

#### Scenario: Vorstand weist sich selbst eine Funktion zu
- **WHEN** ein Vorstand seinem eigenen Mitglied eine Funktion hinzufügt oder entzieht
- **THEN** antwortet der Server mit 403, und die übrigen Felder des Mitglieds bleiben unverändert

#### Scenario: Vorstand verknüpft sein Konto mit einem Funktionsträger
- **WHEN** ein Vorstand sein eigenes Konto mit einem Mitglied verknüpft, das Funktionen trägt, oder sein Konto von einem solchen Mitglied löst
- **THEN** antwortet der Server mit 403, und die Verknüpfung bleibt unverändert

#### Scenario: Admin weist sich selbst eine Funktion zu
- **WHEN** ein Admin seinem eigenen Mitglied eine Funktion zuweist
- **THEN** antwortet der Server mit Erfolg

### Requirement: Vorschau der Betroffenen
`POST /api/club-functions/{id}/preview` SHALL für eine beabsichtigte Änderung ohne zu speichern liefern, welche Nutzer welche effektiven Rechte gewinnen oder verlieren.

#### Scenario: Recht entziehen
- **WHEN** die Vorschau für das Entziehen von `kader: write` an einer Funktion mit drei Trägern abgerufen wird
- **THEN** listet sie die drei Träger mit dem Verlust von `kader: write`, sofern sie das Recht nicht über eine andere Funktion behalten

### Requirement: Protokoll jeder Änderung
Jede Änderung an Funktionen, ihren Rechten, Eigenschaften und Zuweisungen SHALL im Aktivitätsprotokoll erscheinen.

#### Scenario: Rechteänderung
- **WHEN** ein Admin einer Funktion ein Recht gibt
- **THEN** zeigt das Aktivitätsprotokoll einen Eintrag mit seiner Nutzer-ID, der Route und der Funktions-ID

### Requirement: Verwaltungsoberfläche
Das Frontend SHALL unter *Verwaltung* den Eintrag „Vereinsfunktionen“ (`/vereinsfunktionen`) für `admin` und `vorstand` zeigen: eine Matrix Funktion × Block mit Auswahl kein Zugriff/lesen/schreiben bzw. Schalter, Kennzeichnung mannschaftsgebundener Funktionen, Eigenschaften je Funktion und die Vorschau vor dem Speichern. Für `vorstand` SHALL die Oberfläche sensible Blöcke, Eigenschaften und eigene Funktionen schreibgeschützt anzeigen.

#### Scenario: Vorstand öffnet die Matrix
- **WHEN** ein Vorstand die Seite öffnet
- **THEN** sind die Zellen `finanzen`, `nutzer`, `mitglieder` (Stufe schreiben) und die Zeile seiner eigenen Funktion nicht bearbeitbar

#### Scenario: Nicht anwendbare Zelle
- **WHEN** eine mannschaftsgebundene Funktion angezeigt wird
- **THEN** sind Blöcke ohne Mannschaftsbezug als nicht anwendbar gekennzeichnet
