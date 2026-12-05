# spielerakte Specification

## Purpose
Eine Seite je Spieler für den Stab, die Anwesenheit, Saisonstatistik, Trainingstagebuch und Spielerentwicklung bündelt, ohne neue Rechte oder Datenquellen: jeder Reiter zeigt nur, was der Aufrufer über den jeweiligen Endpunkt ohnehin lesen darf. Spieler und Eltern haben keinen Zugriff.

## Requirements

### Requirement: Spielerakte für den Stab
Das System SHALL unter `/spieler/:memberId` eine Spielerakte mit den Reitern Überblick, Anwesenheit, Statistik, Tagebuch und Entwicklung bieten. Die Akte SHALL nur öffnen, wer den Entwicklungsverlauf des Spielers lesen darf; Spieler und Eltern SHALL „Kein Zugriff“ sehen. Jeder Reiter SHALL nur erscheinen, wenn sein zugrunde liegender Endpunkt dem Aufrufer antwortet. Der Überblick SHALL nur Kennzahlen aus diesen Antworten und das aktuelle Entwicklungsziel zeigen.

#### Scenario: Trainer öffnet die Akte
- **WHEN** ein Trainer des Kaders auf einen Spielernamen in Mein Team tippt
- **THEN** öffnet die Akte mit Überblick (Trainingsbeteiligung, Spiele/Tore, Eigentraining, Ø Entwicklung, Ziel)

#### Scenario: Reiter ohne Recht
- **WHEN** der Endpunkt des Tagebuchs dem Aufrufer mit 403 oder 404 antwortet
- **THEN** fehlt der Reiter Tagebuch und der Überblick zeigt keine Eigentrainings-Kennzahl

#### Scenario: Elternteil
- **WHEN** ein Elternteil `/spieler/<Kind>` aufruft
- **THEN** sieht es „Kein Zugriff“ und keine Daten

#### Scenario: Alte Adresse
- **WHEN** jemand `/spielerentwicklung/spieler/7` aufruft
- **THEN** landet er auf `/spieler/7?tab=entwicklung`

### Requirement: Namen führen zur Akte
Spielernamen in Mein Team, in der Anwesenheitsmatrix und in der Rundenansicht SHALL für Nutzer, die die Akte öffnen dürfen, auf sie verlinken; für andere SHALL der Name reiner Text bleiben.

#### Scenario: Spieler sieht Mannschaftskollegen
- **WHEN** ein Spieler Mein Team öffnet
- **THEN** sind die Namen nicht verlinkt
