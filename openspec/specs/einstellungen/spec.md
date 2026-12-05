# einstellungen Specification

## Purpose
TBD - created by archiving change menue-einstellungen-system. Update Purpose after archive.

## Requirements

### Requirement: Einstellungs-Übersicht mit Bereichen je Recht
Das System SHALL unter `/einstellungen` eine Übersicht der Bereiche Verein, Mitglieder, Funktionen und Rechte, Dienste, Finanzen und Spielerentwicklung zeigen. Jeder Bereich SHALL nur erscheinen, wenn der Nutzer das Recht trägt, das die Schreib-Routen des Bereichs verlangen: Verein `vereinsdaten: write`, Mitglieder `mitglieder: write`, Funktionen und Rechte die Pflegefunktion der Vereinsfunktionen, Dienste `dienste_verwaltung: write`, Finanzen `finanzen: read`, Spielerentwicklung vereinsweit `spielerentwicklung: write`. Ein Bereich SHALL keine Abschnitte enthalten, deren Speichern dem Nutzer mit 403 antworten würde.

#### Scenario: Dienste-Verwaltung ohne Finanzen
- **WHEN** ein Nutzer nur mit `dienste_verwaltung: write` die Einstellungen öffnet
- **THEN** sieht er den Bereich Dienste mit Bewirtung und Ausrichter und keinen Bereich Finanzen

#### Scenario: Kassierer
- **WHEN** ein Kassierer die Einstellungen öffnet
- **THEN** sieht er nur den Bereich Finanzen mit Beitragssätzen, SEPA-Stammdaten und Tresor

#### Scenario: Ohne passendes Recht
- **WHEN** ein Trainer `/einstellungen/finanzen` direkt aufruft
- **THEN** erhält er keine Daten des Bereichs
