# Spec Delta

## ADDED Requirements

### Requirement: Schalter „Trainingsspiel“ im Spielformular

Das Formular zum Anlegen und Bearbeiten eines Spiels SHALL für Heim- und Auswärtsspiele einen Schalter „Trainingsspiel“ anbieten und ihn beim Bearbeiten vorbelegen. Für generische Termine MUST der Schalter fehlen. Bei gesetztem Schalter SHALL das Formular erklären, dass das Spiel nicht in Auswertungen zählt.

#### Scenario: Schalter setzen
- **WHEN** der Vorstand beim Anlegen eines Heimspiels „Trainingsspiel“ aktiviert und speichert
- **THEN** wird das Spiel als Trainingsspiel gespeichert

#### Scenario: Generischer Termin
- **WHEN** der Nutzer den Typ „Sonstiges“ wählt
- **THEN** zeigt das Formular den Schalter nicht
