# beta-umgebung Specification

## Purpose
Zweite TeamWERK-Instanz (`beta.teamwerk.example.org`) auf dem Prod-VPS zum Ausprobieren neuer Oberflächen. Sie teilt keinen Zustand mit Prod, hat keine Außenwirkung und darf Prod weder in Daten noch in Ressourcen beeinflussen.

## Requirements

### Requirement: Umgebungs-Parameter an allen Server-Targets
Alle Make-Targets, die auf den VPS wirken, SHALL über `ENV=prod|beta` die Ziel-Umgebung wählen; ohne `ENV` gilt `prod` mit unverändertem Verhalten. Ein anderer Wert MUSS sofort abbrechen. Bei `ENV=beta` MUSS jeder verwendete Pfad und Dienstname `teamwerk-beta` enthalten, sonst bricht das Target ab, bevor es den Server berührt. Targets, die es nur für Prod gibt (Server-Umzug), MÜSSEN `ENV=beta` ablehnen.

#### Scenario: Prod ohne Parameter unverändert
- **WHEN** `make deploy` ohne `ENV` aufgerufen wird
- **THEN** führt es dieselben Remote-Befehle aus wie vor der Einführung des Parameters

#### Scenario: Beta-Migration
- **WHEN** `make migrate-remote-up ENV=beta` aufgerufen wird
- **THEN** migriert es ausschließlich `/var/lib/teamwerk-beta/teamwerk.db` mit dem Beta-Binary als `www-data`

#### Scenario: Unbekannte Umgebung
- **WHEN** ein Target mit `ENV=staging` aufgerufen wird
- **THEN** bricht Make vor jedem Remote-Zugriff ab

#### Scenario: Beta-Backup getrennt
- **WHEN** `make backup ENV=beta` läuft
- **THEN** landet die Sicherung unter `backup/beta/<timestamp>/`, und `make restore-local` ohne `ENV` findet sie nicht

### Requirement: Branch-Bindung der Deploys
`make deploy` SHALL Prod nur vom Branch `prod` oder einem Checkout eines `vX.Y.Z`-Tags deployen und die Beta nur von `main` oder einem Tag-Checkout, jeweils nur ohne uncommittete Änderungen an versionierten Dateien. Mit `PREBUILT=<pfad>` MUSS der Checkout genau auf einem `vX.Y.Z`-Tag stehen und `<pfad>.sha256` zum Binary passen; gebaut wird dann nicht. Die Prüfung MUSS vor Build und Serverkontakt laufen. `ALLOW_BRANCH=1` überspringt die Branch-Prüfung mit sichtbarer Warnung, nicht aber die Prüfsumme. `deploy-rollback` ist nicht gebunden.

#### Scenario: Beta-Deploy vom Feature-Branch
- **WHEN** `make deploy ENV=beta` auf einem anderen Branch als `main` und ohne Tag-Checkout aufgerufen wird
- **THEN** bricht es ab, bevor gebaut oder der Server kontaktiert wird

#### Scenario: Prod-Deploy aus einem Deploy-Workflow
- **WHEN** ein Deploy-Workflow ein Release-Tag detached auscheckt und `make deploy PREBUILT=…` mit passender Prüfsumme aufruft
- **THEN** besteht die Bindung und das Binary wird ohne Build ausgerollt

#### Scenario: Prebuilt ohne Tag
- **WHEN** `make deploy PREBUILT=…` auf einem Branch-Kopf ohne exaktes Tag aufgerufen wird
- **THEN** bricht es ab

#### Scenario: Prüfsumme stimmt nicht
- **WHEN** das Binary nicht zur `.sha256` daneben passt oder die Datei fehlt
- **THEN** bricht es ab, bevor der Server kontaktiert wird

### Requirement: Spiegelung der Prod-Daten auf die Beta
`make mirror-beta FORCE=1` SHALL die Beta-Daten durch einen aktuellen Prod-Stand ersetzen: SQLite-DB, Dokumente (`files`), Beitragslauf-Protokolle und BWHV-Spielberichte. Videos und Bild-Ablagen (`uploads`, `media`, `training-diary`, `match-report-images`) werden NICHT gespiegelt; die entsprechenden Beta-Verzeichnisse werden geleert. Die Spiegelung läuft vollständig auf dem VPS; Daten verlassen den Server nicht.

#### Scenario: Ohne Bestätigung keine Spiegelung
- **WHEN** `make mirror-beta` ohne `FORCE=1` aufgerufen wird
- **THEN** bricht das Target ab, bevor eine Verbindung zum Server aufgebaut wird

#### Scenario: Beta trägt den Prod-Stand
- **WHEN** die Spiegelung erfolgreich war
- **THEN** kann sich ein Prod-Nutzer mit seinem Prod-Passwort auf der Beta anmelden und sieht seine Termine und Dienste

#### Scenario: Keine Bilder und Videos
- **WHEN** die Spiegelung erfolgreich war
- **THEN** enthalten die Beta-Verzeichnisse `uploads`, `media`, `training-diary`, `match-report-images` und `videos` keine Dateien (leere Unterverzeichnisse, die der Server selbst anlegt, sind erlaubt)

### Requirement: Spiegelung liest Prod nur
Die Spiegelung SHALL Prod ausschließlich lesen: die DB über die SQLite-Online-Backup-API aus einer `-readonly`-Verbindung, alle Lese- und Kopierschritte als `www-data` mit niedrigster CPU- und IO-Priorität. Jedes Schreibziel MUSS unter `/var/lib/teamwerk-beta` liegen, sonst bricht das Skript ab. Gestoppt und gestartet wird ausschließlich `teamwerk-beta`.

#### Scenario: Prod-Dienst läuft weiter
- **WHEN** die Spiegelung läuft
- **THEN** behält der Dienst `teamwerk` seine PID und antwortet durchgehend

#### Scenario: Schreibziel außerhalb der Beta
- **WHEN** ein Schreibziel des Skripts nicht unter `/var/lib/teamwerk-beta` liegt
- **THEN** bricht das Skript ab, bevor es schreibt

#### Scenario: Defekte Kopie
- **WHEN** die Integritätsprüfung der kopierten DB fehlschlägt
- **THEN** bleibt die bisherige Beta-DB unverändert in Betrieb

### Requirement: Bereinigte Kopie
Vor dem Einsetzen SHALL die Kopie bereinigt werden: alle Push-Abos und Refresh-Tokens gelöscht, Wartungsmodus aus.

#### Scenario: Keine Push-Abos in der Beta
- **WHEN** die Spiegelung erfolgreich war
- **THEN** enthält `push_subscriptions` der Beta keine Zeile

### Requirement: Dateisystem-Isolation des Beta-Dienstes
Der Dienst `teamwerk-beta` SHALL nur in `/var/lib/teamwerk-beta` schreiben dürfen. Prod-Datenverzeichnis (`/var/lib/teamwerk`), Prod-Env (`/etc/teamwerk`) und Prod-Backups (`/var/backups/teamwerk`) MÜSSEN für den Beta-Prozess unsichtbar sein, obwohl beide Dienste als `www-data` laufen.

#### Scenario: Beta greift auf Prod-DB zu
- **WHEN** der Beta-Prozess `/var/lib/teamwerk/teamwerk.db` öffnet
- **THEN** schlägt der Zugriff fehl, weil die Unit den Pfad über `InaccessiblePaths` ausblendet

#### Scenario: Beta schreibt außerhalb ihres Datenverzeichnisses
- **WHEN** der Beta-Prozess unter `/usr/local/bin` oder `/etc` schreibt
- **THEN** schlägt das fehl (`ProtectSystem=strict`, nur `ReadWritePaths=/var/lib/teamwerk-beta`)

### Requirement: Getrennte Beta-Instanz
Es SHALL eine Vorschau-Instanz unter `beta.teamwerk.example.org` geben, die auf demselben VPS läuft, aber keinen Zustand mit Prod teilt: eigener systemd-Dienst `teamwerk-beta`, eigener Port (8081), eigene Env-Datei `/etc/teamwerk-beta/env`, eigene SQLite-DB und eigene Storage-Verzeichnisse unter `/var/lib/teamwerk-beta/`, eigene Video-Ablage. `make deploy ENV=beta` MUSS ausschließlich diese Pfade schreiben und ausschließlich `teamwerk-beta` neu starten.

#### Scenario: Beta-Deploy lässt Prod unberührt
- **WHEN** `make deploy ENV=beta` läuft
- **THEN** bleiben `/usr/local/bin/teamwerk`, `/etc/teamwerk/env`, `/var/lib/teamwerk/` und der Dienst `teamwerk` unverändert

#### Scenario: Eigene Sitzung
- **WHEN** sich jemand auf der Beta anmeldet
- **THEN** gilt das Refresh-Cookie nur für den Beta-Host (host-only), eine Prod-Sitzung im selben Browser bleibt bestehen

### Requirement: Beta ohne Außenwirkung
Die Beta-Instanz SHALL keine Wirkung außerhalb ihrer selbst erzeugen: `MAILER_DISABLED=true`, keine VAPID-Schlüssel (kein Push), `BWHV_ORG_ID=0` (kein Verbandsabruf), kein Scheduler-Cron, keine Matomo-Erfassung (das Frontend erfasst nur auf dem Prod-Host).

#### Scenario: Keine Mail aus der Beta
- **WHEN** auf der Beta eine Aktion eine Benachrichtigung auslöst
- **THEN** wird keine E-Mail und keine Push-Nachricht versendet

#### Scenario: Keine Analytics aus der Beta
- **WHEN** eine Seite auf `beta.teamwerk.example.org` geladen wird
- **THEN** wird Matomo nicht initialisiert

### Requirement: Oberflächen-Variante pro Instanz
Beta und Prod SHALL dieselbe Binary ausführen. Die Oberflächen-Variante MUSS pro Instanz über die Env wählbar sein: `UI_VARIANT=eckfahne` lässt den Server `index.html` (auch als SPA-Fallback) und `benutzerhandbuch.html` mit `<html data-ui="eckfahne">` ausliefern. Ein leerer oder unbekannter Wert MUSS das klassische Design liefern (unbekannt mit Warnung im Log). Die Beta-Env trägt `UI_VARIANT=eckfahne`, die Prod-Env keinen Eintrag.

#### Scenario: Beta zeigt die Eckfahne
- **WHEN** die Beta mit `UI_VARIANT=eckfahne` eine beliebige App-Route ausliefert
- **THEN** trägt das `<html>`-Element `data-ui="eckfahne"`

#### Scenario: Prod bleibt klassisch
- **WHEN** Prod ohne `UI_VARIANT` oder mit einem Tippfehler darin startet
- **THEN** wird `index.html` unverändert ausgeliefert

### Requirement: Releases rollen nichts aus
`release.yml` SHALL nach grünem `ci.yml` für einen Push auf `main` nur Tag, GitHub-Release und Assets (Server-Binary mit Prüfsumme, Video-Encoder) erzeugen. Ausrollen auf eine Instanz SHALL ein eigener Workflow des Betreibers übernehmen, der sich an den Release-Lauf hängt; das Basis-Repository enthält keinen solchen Workflow.

#### Scenario: Release ohne eigene Instanz
- **WHEN** ein Release in einem Repository ohne Deploy-Workflow entsteht
- **THEN** liegen Tag, Release und Assets vor, und kein Job versucht einen Server zu erreichen
