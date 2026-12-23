# app-downloads Specification

## Purpose

Die Desktop-Apps zu TeamWERK (TeamWERK-VideoEncoder zum Hochladen von Videos, TeamWERK-VideoAnalyse für Spielanalysen) bekommt man auf `/videos` im Menü „Apps“: je App die aktuelle Version, passend zum Rechner, vom eigenen Server ausgeliefert. Die Apps entstehen in eigenen Repositories.

## Requirements

### Requirement: Menü „Apps“ mit Version und Auswahl passend zum Rechner

Die Seite `/videos` SHALL angemeldeten Nutzern einen Knopf „Apps“ zeigen. Sein Menü SHALL je App
(TeamWERK-VideoEncoder, TeamWERK-VideoAnalyse) einen Abschnitt mit Namen und einem Satz zum Zweck
enthalten. Gibt es eine Datei für das System des Rechners, SHALL der Abschnitt einen Hauptknopf mit
Version und System zeigen und die übrigen Systeme als Links darunter. Ohne passendes System SHALL
er alle Systeme als Links zeigen, mit der Version davor. Die Version MUST je App genau einmal
erscheinen. Gibt es keine Datei, SHALL der Abschnitt „derzeit nicht verfügbar“ zeigen.

#### Scenario: Mac mit Apple Silicon in Chrome
- **WHEN** ein Nutzer auf einem Mac, dessen Browser den Prozessor `arm` meldet, das Menü öffnet und VideoEncoder 1.91.0 sowie VideoAnalyse 0.3.0 für alle Systeme vorliegen
- **THEN** zeigt der Encoder-Abschnitt „1.91.0 für macOS laden“ und darunter „Windows“, der VideoAnalyse-Abschnitt „0.3.0 für Mac mit Apple Silicon laden“ und darunter „Mac mit Intel“ und „Windows“

#### Scenario: Mac ohne Angabe zum Prozessor
- **WHEN** der Browser eines Macs den Prozessor nicht meldet (Safari)
- **THEN** ist der Hauptknopf der VideoAnalyse der für Apple Silicon und „Mac mit Intel“ steht als Link darunter

#### Scenario: Windows
- **WHEN** ein Nutzer unter Windows das Menü öffnet
- **THEN** sind die Hauptknöpfe „1.91.0 für Windows laden“ und „0.3.0 für Windows laden“

#### Scenario: anderes Gerät
- **WHEN** ein Nutzer auf Linux, einem Tablet oder einem Telefon das Menü öffnet
- **THEN** zeigt jeder Abschnitt keinen Hauptknopf, sondern „Version 1.91.0 für:“ bzw. „Version 0.3.0 für:“ mit allen Systemen als Links

#### Scenario: Liste nicht geladen
- **WHEN** die Download-Liste einer App nicht vom Server kommt
- **THEN** zeigt nur deren Abschnitt „Download-Links konnten nicht geladen werden.“, der andere Abschnitt bleibt nutzbar

### Requirement: Dateinamen der Apps

Der Server SHALL zum Download nur Dateinamen der beiden Apps annehmen: für den VideoEncoder
`teamwerk-videoencoder-<version>-…` mit `.dmg`, `.exe` oder `.zip`, für die VideoAnalyse
`teamwerk-videoanalyse-<version>-{macos-arm64,macos-x64,windows-x64}.zip`. Die Namen vor der
Umbenennung (`teamwerk-video-encoder-…`, `spielwerk-…`) SHALL er für den Übergang weiter annehmen.
Ein Name einer App MUST NOT in der Liste der anderen erscheinen.

#### Scenario: neue Encoder-Datei mit Version
- **WHEN** im Encoder-Verzeichnis `teamwerk-videoencoder-1.91.0-windows-x64.exe` liegt
- **THEN** listet `GET /api/videos/encoder-downloads` sie mit Plattform `windows` und Art `app`

#### Scenario: Datei der anderen App
- **WHEN** im Encoder-Verzeichnis `teamwerk-videoanalyse-0.3.0-macos-arm64.zip` liegt
- **THEN** erscheint sie nicht in der Encoder-Liste
