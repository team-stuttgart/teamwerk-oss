# menue-gruppen Specification

## Purpose
TBD - created by archiving change menue-einstellungen-system. Update Purpose after archive.

## Requirements

### Requirement: Hauptgruppen Verwaltung, Einstellungen und System
Die Navigation SHALL neben „Nutzer“, „Spielbetrieb“ und „Verein“ die Gruppen „Verwaltung“ (laufende Arbeit an Daten: Mitglieder, Nutzerverwaltung, Kader, Übungsgruppen, Kinderschutz, Beitragslauf), „Einstellungen“ (Konfiguration) und „System“ (Wartungsmodus, Aktivitätsprotokoll) führen. Jeder Eintrag SHALL nur mit dem Recht erscheinen, das seine Seite verlangt; eine Gruppe ohne sichtbaren Eintrag SHALL entfallen. „System“ SHALL nur die System-Rolle admin sehen.

#### Scenario: Vorstand
- **WHEN** ein Mitglied mit der Funktion Vorstand das Menü öffnet
- **THEN** sieht es Verwaltung und Einstellungen, aber nicht System

#### Scenario: Admin
- **WHEN** ein Admin das Menü öffnet
- **THEN** stehen Wartungsmodus und Aktivitätsprotokoll unter System

#### Scenario: Alte Pfade
- **WHEN** jemand `/diensttypen` aufruft
- **THEN** landet er auf `/einstellungen/dienste`
