# Spec Delta

## ADDED Requirements

### Requirement: Trainingsspiele fließen nicht in die Anwesenheitsstatistik

Das System SHALL Spiele mit `is_training = 1` weder in Spielzahlen noch in Anwesenheitsquoten der Mannschafts- und Mitglieds-Statistik zählen. Trainings (`training_sessions`) bleiben unberührt.

#### Scenario: Mannschaftsstatistik
- **WHEN** eine Mannschaft in der Saison 10 Spiele und ein Trainingsspiel hatte
- **THEN** weist die Statistik 10 Spiele aus

#### Scenario: Mitgliedsstatistik
- **WHEN** ein Mitglied beim Trainingsspiel anwesend war
- **THEN** ändert das weder seine Spielzahl noch seine Spielquote
