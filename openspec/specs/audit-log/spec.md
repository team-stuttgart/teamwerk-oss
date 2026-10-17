# audit-log Specification

## Purpose
Ein zweckgebundenes, datensparsames Protokoll der API-Zugriffe, mit dem der Admin nachvollziehen kann, wer wann welche Route ausgeführt hat — als Grundlage für Fehleranalysen, nicht zur Verhaltensauswertung.

## Requirements

### Requirement: Verändernde Requests werden protokolliert
Das System SHALL jeden Request unter `/api/` mit Methode POST, PUT, PATCH oder DELETE nach Abschluss als Eintrag festhalten — unabhängig vom Status und auch ohne Anmeldung (dann ohne Nutzer).

#### Scenario: Profil speichern
- **WHEN** ein angemeldeter Nutzer `PUT /api/profile/me` ausführt und 204 erhält
- **THEN** entsteht ein Eintrag mit seiner Nutzer-ID, Methode `PUT`, Route `/api/profile/me` und Status 204

#### Scenario: Fehlgeschlagener Login
- **WHEN** `POST /api/auth/login` mit falschem Passwort 401 liefert
- **THEN** entsteht ein Eintrag ohne Nutzer-ID mit Status 401

### Requirement: Lesende Requests nur bei Fehler
Das System SHALL GET- und HEAD-Requests unter `/api/` nur protokollieren, wenn der Status 5xx oder 4xx außer 401 ist. Erfolgreiche Lesezugriffe und 401 (abgelaufenes Access-Token, Teil des normalen Refresh-Ablaufs) SHALL NOT protokolliert werden. Requests außerhalb von `/api/` SHALL NOT protokolliert werden.

#### Scenario: Erfolgreicher Lesezugriff
- **WHEN** ein Nutzer `GET /api/members` mit 200 abruft
- **THEN** entsteht kein Eintrag

#### Scenario: Verweigerter Lesezugriff
- **WHEN** ein Nutzer `GET /api/members/5` mit 403 abruft
- **THEN** entsteht ein Eintrag mit Status 403

#### Scenario: Abgelaufenes Token
- **WHEN** `GET /api/dashboard` mit 401 beantwortet wird
- **THEN** entsteht kein Eintrag

### Requirement: Inhalt eines Eintrags
Ein Eintrag SHALL genau tragen: Zeitpunkt (UTC), Nutzer-ID, ID des impersonierenden Admins, Methode, Routen-Muster, numerische ID-Parameter des Pfads, Status, Dauer in Millisekunden und Request-ID. Er SHALL NOT tragen: Request- oder Response-Body, Query-String, IP-Adresse, User-Agent, Namen, E-Mail-Adressen oder nicht-numerische Pfadparameter.

#### Scenario: Routen-Muster statt Pfad
- **WHEN** `PUT /api/members/42` ausgeführt wird
- **THEN** speichert der Eintrag die Route `/api/members/{id}` und den Parameter `id=42`

#### Scenario: Token im Pfad wird nicht gespeichert
- **WHEN** ein Request auf eine Route mit nicht-numerischem Pfadparameter (z. B. ein Token) protokolliert wird
- **THEN** enthält der Eintrag das Routen-Muster, aber nicht den Parameterwert

#### Scenario: Impersonation
- **WHEN** ein Admin per „Testen als“ als Nutzer B eine Mutation ausführt
- **THEN** trägt der Eintrag Nutzer-ID B und die ID des Admins als Impersonator

#### Scenario: Keine Inhalte
- **WHEN** ein Request mit Body und Query-String protokolliert wird
- **THEN** findet sich weder ein Body-Wert noch der Query-String im Protokoll

### Requirement: Request-ID in der Antwort
Jede Antwort auf einen Request unter `/api/` SHALL den Header `X-Request-ID` tragen; der Wert SHALL dem des Protokolleintrags entsprechen, sofern einer entsteht.

#### Scenario: Nutzer meldet einen Fehler
- **WHEN** ein Request mit 500 scheitert
- **THEN** trägt die Antwort `X-Request-ID`, und der Protokolleintrag hat dieselbe Request-ID

### Requirement: Protokoll beeinträchtigt keine Requests
Das Protokollieren SHALL die Antwort weder verzögern noch verhindern. Ist das Protokoll nicht verfügbar oder überlastet, SHALL der Request normal beantwortet werden; verworfene Einträge SHALL als Metrik gezählt werden.

#### Scenario: Protokoll-Datei nicht beschreibbar
- **WHEN** die Protokoll-Datei beim Start nicht geöffnet werden kann
- **THEN** startet der Server dennoch, protokolliert nichts und meldet das im Log

### Requirement: Getrennte Ablage
Das Protokoll SHALL in einer eigenen Datenbankdatei liegen, getrennt von der Hauptdatenbank, und SHALL NOT in die Server-Backups, das externe Backup oder den Beta-Spiegel gelangen.

#### Scenario: Beta-Spiegel
- **WHEN** `make mirror-beta` die Prod-Daten auf die Beta kopiert
- **THEN** bleibt das Prod-Protokoll auf Prod, und das Protokoll der Beta enthält keine Prod-Einträge

### Requirement: Feste Speicherdauer
Einträge SHALL nach Ablauf der konfigurierten Speicherdauer (Default 90 Tage) gelöscht werden; die Löschung SHALL mindestens täglich laufen.

#### Scenario: Alter Eintrag
- **WHEN** ein Eintrag älter als die Speicherdauer ist und die tägliche Löschung läuft
- **THEN** ist er danach nicht mehr vorhanden

### Requirement: Einsicht nur für Admins
`GET /api/admin/audit-log` SHALL ausschließlich Nutzern mit System-Rolle `admin` zugänglich sein und Einträge absteigend nach Zeit liefern, filterbar nach Nutzer, Methode, Statusklasse (2xx/3xx/4xx/5xx), Route (Teiltext), Request-ID und Zeitraum, paginiert als `{items, total}` mit `limit` höchstens 200. Ein Eintrag SHALL den Anzeigenamen des Nutzers mitliefern, solange dieser existiert.

#### Scenario: Admin ruft ab
- **WHEN** ein Admin `GET /api/admin/audit-log?status=5xx` aufruft
- **THEN** erhält er 200 und nur Einträge mit Status 500–599

#### Scenario: Vorstand ohne Admin-Rolle
- **WHEN** ein Nutzer mit Vereinsfunktion `vorstand`, aber System-Rolle `standard` die Route aufruft
- **THEN** erhält er 403

#### Scenario: Ungültiger Filter
- **WHEN** `status=7xx` oder ein ungültiges Datum übergeben wird
- **THEN** antwortet der Server mit 400

### Requirement: Einsicht wird selbst protokolliert
Jeder Abruf von `GET /api/admin/audit-log` SHALL unabhängig vom Status einen Eintrag erzeugen.

#### Scenario: Admin sieht das Protokoll ein
- **WHEN** ein Admin das Protokoll erfolgreich abruft
- **THEN** entsteht ein Eintrag mit seiner Nutzer-ID, Methode `GET` und Route `/api/admin/audit-log`

### Requirement: Oberfläche unter Verwaltung
Das Frontend SHALL unter *Verwaltung* den Eintrag „Aktivitätsprotokoll“ (`/protokoll`) nur für die System-Rolle `admin` anzeigen. Die Seite SHALL die Einträge mit Filtern und „Mehr laden“ darstellen, auf Mobile als Karten.

#### Scenario: Navigation für Nicht-Admins
- **WHEN** ein Nutzer ohne System-Rolle `admin` die App öffnet
- **THEN** sieht er den Eintrag „Aktivitätsprotokoll“ nicht

#### Scenario: Suche nach Request-ID
- **WHEN** der Admin eine Request-ID in das Suchfeld eingibt
- **THEN** zeigt die Seite genau den zugehörigen Eintrag

### Requirement: Datenschutzhinweis
Die Datenschutzseite SHALL Zweck, Inhalt, Speicherdauer und Zugriffskreis des Protokolls nennen.

#### Scenario: Nutzer liest die Datenschutzseite
- **WHEN** ein Nutzer die Datenschutzseite öffnet
- **THEN** findet er einen Abschnitt zum Aktivitätsprotokoll mit Speicherdauer und dem Hinweis, dass nur Administratoren Einsicht haben
