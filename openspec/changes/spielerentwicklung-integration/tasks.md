# Tasks

## 1. Notizen und Löschfrist (C)
- [ ] 1.1 Migration `100_entwicklungsnotizen` (up/down), Migrationstest
- [ ] 1.2 Notiz-Routen GET/POST `/api/members/{id}/development-notes`, PUT/DELETE `/api/development-notes/{id}` mit Tests, Broadcast, Objektrechte-Fixture
- [ ] 1.3 Kompetenz-Löschprüfung zählt Notizen mit
- [ ] 1.4 Scheduler-Job Löschfrist 12 Monate mit Test

## 2. Kontext und Ziele (C)
- [ ] 2.1 `GET /api/development-rounds/{id}/players/{memberId}/context` mit Tests
- [ ] 2.2 `GET /api/training-sessions/{id}/development-goals` mit Tests, Objektrechte-Fixture
- [ ] 2.3 `ListRounds` liefert `previous_average` und `current_goal` je Spieler

## 3. Startseite und Menü (B)
- [ ] 3.1 `development_rounds` in `GET /api/dashboard` mit Tests
- [ ] 3.2 Capability `player_development_overview`, Nav-Eintrag in *Verwaltung*

## 4. Frontend
- [ ] 4.1 Mein Team: Reiter „Entwicklung“ (B)
- [ ] 4.2 Startseite: Karte Spielerentwicklung (B)
- [ ] 4.3 Spielerakte `/spieler/:memberId` mit Reitern, Redirect der alten Detailseite (A)
- [ ] 4.4 Namen verlinken: Mein Team, Anwesenheitsmatrix, Runde (A)
- [ ] 4.5 Matrix: Block „Seit der letzten Runde“ (C)
- [ ] 4.6 Termin-Detail: Schnellnotiz und „Ziele der Anwesenden“ (C)
- [ ] 4.7 Vitest je Fläche (Persona trainer, spieler, eltern)

## 5. Doku und Abschluss
- [ ] 5.1 `docs/agent/domains/spielerentwicklung.md` (Notizen, Löschfrist, Akte), Benutzerhandbuch
- [ ] 5.2 `make test`, `pnpm -C web build/test/lint`, `openspec validate`
