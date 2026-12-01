## ADDED Requirements

### Requirement: Kategorie Dienst-Einladungen im Event-Log

Das System SHALL Event-Log-Einträge der Kategorie `dienst_einladungen` speichern können.
Jede versandte Dienst-Einladung SHALL einen Eintrag für das eingeladene Konto erzeugen.

#### Scenario: Einladung erzeugt Log-Eintrag
- **WHEN** der tägliche Lauf einem Konto eine Einladung sendet
- **THEN** steht in `user_events` ein Eintrag der Kategorie `dienst_einladungen` für dieses Konto
