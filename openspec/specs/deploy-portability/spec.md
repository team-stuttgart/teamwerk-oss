# deploy-portability Specification

## Purpose

Deploy-Tooling und -Konfiguration beziehen jeden host- und vereinsspezifischen Wert aus lokaler bzw. vereinseigener Konfiguration und aus Vorlagen; der öffentliche Tree enthält keine Werte einer konkreten Instanz, und Bestands- wie Fremd-Deploy (Binary + systemd) laufen daraus.

## Requirements

### Requirement: Öffentliches Repo frei von Host-Spezifika
Alle host-/vereins-spezifischen Deploy-Werte (Remote-Alias, Ziel-Verzeichnisse, Produktions-Domain, DB-Pfad, Service-User, Env-Pfad, Monitoring-/Analytics-Hosts) MUST vom Deploy-Tooling aus Konfiguration bzw. Templates gelesen werden. Der getrackte Tree des öffentlichen Repos MUST frei von Host-Werten einer konkreten Instanz sein; die konkreten Werte eines Vereins leben in dessen privatem Superset-Repo.

#### Scenario: Frischer öffentlicher Checkout ohne Instanz-Werte
- **WHEN** der öffentliche Tree ausgecheckt und mit dem Scan-Gate (`scripts/public-scan.sh`: Vereinsdomains, Server-IPs, SSH-Aliasse, Provider) durchsucht wird
- **THEN** gibt es keinen Treffer außerhalb von Beispiel-/Doku-Kontext

#### Scenario: Bestands-Deploy aus dem Superset
- **WHEN** ein Verein aus seinem Superset-Repo (mit dort committeter Konfiguration) `make deploy` ausführt
- **THEN** verhält sich der Deploy wie vor der Umstellung, ohne dass Host-Werte des Vereins im öffentlichen Tree stehen

#### Scenario: Fehlende Pflicht-Variable bricht ab
- **WHEN** eine deploy-relevante Pflicht-Variable in `.env` fehlt
- **THEN** bricht das Target mit einer klaren Meldung ab und fällt nicht still auf einen Vereins-Default zurück

### Requirement: Deploy-Konfiguration als Vorlage
nginx- und systemd-Konfiguration MUST als committete Vorlage mit Platzhaltern vorliegen; die reale, eingesetzte Datei MUST aus der Vorlage plus lokaler Konfiguration erzeugt werden und gitignored sein.

#### Scenario: Vorlage wird zu valider Config gerendert
- **WHEN** das Setup-Script mit gesetzter `.env` auf eine `.example`-Vorlage angewandt wird
- **THEN** entsteht eine valide Konfigurationsdatei ohne verbleibende `${…}`-Platzhalter
- **AND** nur die `.example`-Vorlage ist im Tree getrackt, nicht die gerenderte Datei

### Requirement: Fremd-Deploy per Binary und systemd
Ein fremder Verein MUST TeamWERK ohne Editieren getrackter Dateien deployen können — allein über lokale Konfiguration und die committeten Vorlagen (Binary + systemd, kein Docker vorausgesetzt).

#### Scenario: Adopter deployt aus Vorlagen
- **WHEN** ein fremder Verein `.env` + die `.example`-Vorlagen mit eigenen Werten füllt und das Setup-Script ausführt
- **THEN** erhält er eine lauffähige Instanz, ohne eine getrackte Datei geändert zu haben
