## ADDED Requirements

### Requirement: Änderungen sind für Kalender-Apps erkennbar

Jedes VEVENT SHALL `SEQUENCE` und `LAST-MODIFIED` tragen. Bei Spielen und Trainings SHALL
`SEQUENCE` steigen, sobald sich eine im Feed sichtbare Angabe des Termins ändert
(Datum, Zeiten, Gegner, Art, Ort, Hinweis, Treffzeit, Status) oder sich die Aufstellung
des Spiels ändert. `SEQUENCE` SHALL nie sinken. `DTSTAMP` und `LAST-MODIFIED` SHALL den
Zeitpunkt der letzten solchen Änderung tragen, ohne Änderung den Anlagezeitpunkt
(Termine aus der Zeit vor der Änderungserkennung: deren Einführung, mit `SEQUENCE:1`).
Dienste tragen `SEQUENCE:0`.

Der Kalender SHALL ein Abrufintervall von einer Stunde empfehlen
(`REFRESH-INTERVAL;VALUE=DURATION:PT1H`, `X-PUBLISHED-TTL:PT1H`).

#### Scenario: Nachträglich aufgestellt
- **WHEN** ein Mitglied des erweiterten Kaders nach dem ersten Abruf in die Aufstellung eines Spiels aufgenommen wird
- **THEN** zeigt das VEVENT des Spiels beim nächsten Abruf den Status „aufgestellt“
- **AND** sein `SEQUENCE` ist größer als beim vorigen Abruf

#### Scenario: Änderung außerhalb des Feeds
- **WHEN** sich nur Angaben ändern, die der Feed nicht zeigt (z. B. Rückmelde-Vorgaben, Anwesenheitserfassung), oder ein UPDATE keinen Wert ändert
- **THEN** bleibt `SEQUENCE` unverändert

#### Scenario: Abrufintervall
- **WHEN** ein Client den Feed abruft
- **THEN** enthält der Kalender `REFRESH-INTERVAL;VALUE=DURATION:PT1H` und `X-PUBLISHED-TTL:PT1H` vor dem ersten VEVENT
