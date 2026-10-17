# instance-branding Specification

## Purpose
TBD - created by archiving change opensource-2-entbranding. Update Purpose after archive.

## Requirements

### Requirement: Vereinsidentität aus Konfiguration
Vereinsname, Kurzname, Homepage, öffentliche URL sowie Absender- und Kontaktadressen MUST aus der Konfiguration stammen. Ohne gesetzte Werte MUST ein neutraler Default greifen; an keiner Stelle des Defaults darf der Name oder eine Domain eines realen Vereins erscheinen.

#### Scenario: Neutraler Default ohne Konfiguration
- **WHEN** TeamWERK ohne Branding-Variablen startet
- **THEN** verwenden UI, Mails, Kalender-Feed und ausgehende Abrufe einen neutralen Vereinsnamen
- **AND** weder Frontend-Build noch Binary enthalten den Namen oder eine Domain eines realen Vereins

#### Scenario: Konfiguration überschreibt Default
- **WHEN** `CLUB_NAME` und `BASE_URL` gesetzt sind
- **THEN** verwenden Login-Seite, Mails, PWA-Manifest, iCal-Feed und SEPA-Verwendungszweck diese Werte

### Requirement: Öffentliche Instanz-Identität
Der Server MUST Name, Kurzname, Homepage und Logo-URL der Instanz ohne Anmeldung bereitstellen, damit Einstiegsseiten sie vor dem Login anzeigen können. Der Endpoint MUST keine internen Konfigurationswerte preisgeben.

#### Scenario: Login-Seite zeigt den Vereinsnamen
- **WHEN** ein nicht angemeldeter Nutzer die Login-Seite öffnet
- **THEN** zeigt sie den konfigurierten Vereinsnamen

### Requirement: Mails ohne hartcodierten Vereinsbezug
Einladungs-, Begrüßungs- und Benachrichtigungsmails MUST den konfigurierten Vereinsnamen und die konfigurierten Kontaktadressen verwenden.

#### Scenario: Einladung nutzt den konfigurierten Namen
- **WHEN** eine Einladung versendet wird
- **THEN** nennen Betreff und Text den konfigurierten Vereinsnamen und keinen anderen

### Requirement: Theming zur Laufzeit
Markenfarben MUST je Instanz ohne Neubau des Frontends überschreibbar sein. Komponenten MUST Farben über die `brand-*`-Tokens beziehen; Hex-Literale außerhalb der Theme-Definition sind nur für dokumentierte Diagramm-Neutralfarben zulässig.

#### Scenario: Instanz-Farben ohne Rebuild
- **WHEN** eine Instanz eine `theme.css` mit eigenen Werten für `--color-brand-*` bereitstellt
- **THEN** zeigt das ausgelieferte Frontend diese Farben, ohne dass das Frontend neu gebaut wurde
