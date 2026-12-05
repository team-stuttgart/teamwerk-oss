## 1. Sportprofil
- [x] 1.1 Migration `101_sportprofil` mit Überführung und Test
- [x] 1.2 Positions-Katalog (Go) und `GET /api/members/positions`
- [x] 1.3 `PUT /api/members/{id}/sport-profile` mit Tests, Matrizen
- [x] 1.4 Lesestellen umstellen: Mitglieder, Kader (`PositionStatus`), Entwicklungsprofil ohne Positionen/Wurfhand

## 2. Spielerentwicklung in Mein Team
- [x] 2.1 Rundenverwaltung und Matrix im Reiter „Entwicklung“, Deep-Link
- [x] 2.2 „Weitere Mannschaften“ für vereinsweites Lesen
- [x] 2.3 Kompetenzen unter Einstellungen → Spielerentwicklung
- [x] 2.4 Seite, Menüeintrag und Capability entfernen; Umleitung; Links (Startseite, Akte) umstellen

## 3. Frontend Sportprofil
- [x] 3.1 Eine Positions-Auswahl (geordnet) in Stammdaten, Akte und Entwicklungsprofil
- [x] 3.2 Vitest (Mein Team je Persona, Sportprofil, Umleitung)

## 4. Doku und Abschluss
- [x] 4.1 `docs/agent/domains/spielerentwicklung.md`, `04-api-db.md` (Schema), Benutzerhandbuch
- [x] 4.2 `make test`, `pnpm -C web build/test/lint`, `openspec validate`
