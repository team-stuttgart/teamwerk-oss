## ADDED Requirements

### Requirement: Spieleliste nach Zeitfenster
`GET /api/games` SHALL die optionalen Query-Parameter `from` und `to` (`YYYY-MM-DD`, inklusiv) annehmen. Sind beide gesetzt, liefert die Route alle für den Aufrufer sichtbaren Spiele, deren Zeitraum (`date` bis `end_date`, ohne `end_date` nur `date`) das Fenster berührt, ohne die Seitenbegrenzung von `httpx.Paging`. Die Sichtbarkeit ist dieselbe wie ohne Fenster. Ohne die Parameter bleibt das Verhalten unverändert.

#### Scenario: Wochenfenster
- **WHEN** `GET /api/games?from=2026-10-19&to=2026-10-25` aufgerufen wird
- **THEN** antwortet die Route mit 200 und genau den sichtbaren Spielen dieser Woche
- **AND** auch bei mehr als 200 Spielen in der Saison fehlt keines aus dem Fenster

#### Scenario: Mehrtägiges Event ragt ins Fenster
- **WHEN** ein Event vom 17.10. bis 20.10.2026 existiert und das Fenster am 19.10. beginnt
- **THEN** ist das Event in der Antwort enthalten

#### Scenario: Ungültiges Datum
- **WHEN** `GET /api/games?from=foobar&to=2026-10-25` aufgerufen wird
- **THEN** antwortet die Route mit 400 und `{"error":"invalid_date"}`

#### Scenario: Nur ein Parameter
- **WHEN** nur `from` oder nur `to` gesetzt ist
- **THEN** antwortet die Route mit 400 und `{"error":"invalid_date"}`
