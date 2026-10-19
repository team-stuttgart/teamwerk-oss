# Tasks

Jede Seite: auf die Komponenten aus `components/ui/` umstellen, unter `data-ui="matchday"` an den abgestimmten Entwurf angleichen (Board „TeamWERK – Seiten im Stil 5D“), klassisch unverändert lassen. **Prüfen** heißt je Seite: betroffene Vitest grün, `pnpm -C web exec tsc -b` grün, Bildpaar alt/neu auf dem Abnahme-Board (design.md §7).

## 0. Fundament (P0)

- [x] 0.1 Variante `matchday` in `internal/app/ui_variant.go` + Test. Prüfen: `go test ./internal/app/ -run UIVariant`.
- [x] 0.2 Schrift: Barlow (400/600/700) und Barlow Condensed Italic (600/800/900) als woff2 + OFL unter `web/public/fonts`, `@font-face` in `index.css`, Tokens `--font-matchday-*`. Prüfen: Schrift lädt unter `data-ui="matchday"`, CSP unverändert.
- [x] 0.3 Marker an allen Konstanten in `buttonStyles.ts`/`typography.ts` (design.md §2) + `matchday.gate.test.ts`. Prüfen: alle Gates grün, klassisches DOM nur um Marker erweitert.
- [x] 0.4 Aussehen der Variante in `index.css` (design.md §3): Buttons, Header-Controls, Felder, Tabs, Karten/Modals, Typografie-Rollen, Spielfeld-Kopf. Prüfen: Bildpaare Start, Mitglieder, ein Modal.
- [x] 0.5 `lib/uiVariant.ts` (`useUiVariant`) und Komponenten in `components/ui/` (design.md §4) mit Tests. Prüfen: `vitest run src/components/ui`.
- [x] 0.6 `AppShell`: Tab-Leiste unten in der Variante (design.md §5) + Test. Prüfen: Bildpaar Start mobil, Test grün.
- [x] 0.7 Abnahme-Werkzeug: `scripts/ui-vergleich.sh`, `docs/ui-matchday/shots.mjs`, `docs/ui-matchday/shots.txt`, `make ui-vergleich`; vboard-Board „TeamWERK 5D – Abnahme“ mit Priorisierung. Prüfen: Lauf erzeugt Bildpaare, Board zeigt sie.

## 1. Täglich, alle (P1)

- [x] 1.1 Start (`DashboardPage`)
- [x] 1.2 Termine-Liste und Termin-Detail inkl. Absage mit Grund (`TerminePage`, `TermineDetailPage`)
- [x] 1.3 Kalender Woche/Monat (`KalenderPage`, `KalenderWochenRaster`)
- [x] 1.4 Termine-Tabelle (`TerminMatrix`)
- [ ] 1.5 Dienste und Dienst-Rangliste (`DutyPage`, `DutySlotList`, `DienstRanglistePage`)
- [ ] 1.6 Chat (`ChatPage`)

## 2. Wöchentlich (P2)

- [ ] 2.1 Profil und Kind-Profil (`ProfilePage`, `ChildProfilePage`, `components/profile/*`)
- [ ] 2.2 Mitfahrten (`MitfahrgelegenheitenPage`)
- [ ] 2.3 Mein Team (`MeinTeamPage`)
- [ ] 2.4 Staffeln (`StaffelnPage`)
- [ ] 2.5 Anwesenheit und Trainingstagebuch (`TeamAnwesenheitPage`, `ProfilAnwesenheitPage`, `TeamTrainingstagebuchPage`, `ProfilTrainingstagebuchPage`)

## 3. Gelegentlich (P3)

- [ ] 3.1 Videos (`VideosPage`, `VideoDetailPage`)
- [ ] 3.2 Dokumente (`DocumentsPage`)
- [ ] 3.3 Spielberichte (`MatchReportListPage`, `MatchReportFormPage`, `MatchReportPendingListPage`)
- [ ] 3.4 Einstieg (`LoginPage`, `RegisterPage`, `ForgotPasswordPage`, `ResetPasswordPage`, `RequestMembershipPage`)

## 4. Verwaltung (P4)

- [ ] 4.1 Mitglieder, Mitglied-Detail, Nutzer (`MembersPage`, `MemberDetailPage`, `AdminUsersPage`)
- [ ] 4.2 Kader, Übungsgruppen, Vereinsfunktionen (`AdminKaderPage`, `UebungsgruppenPage`, `ClubFunctionsPage`)
- [ ] 4.3 Diensttypen, Dienstplan-Vorlagen, Veranstaltungsorte (`AdminDutyTypesPage`, `AdminDutyTemplatesPage`, `AdminVenuesPage`, `AdminTrainingsPage`)
- [ ] 4.4 Beitragslauf, Tresor, Einstellungen, Wartung, Protokoll (`admin/*`, `AdminSettingsPage`)

## 5. Abschluss

- [ ] 5.1 Vollständigkeit: jede Zeile in `shots.txt` hat ein abgenommenes Paar auf dem Board; jede Seite aus `App.tsx` ist einer Zeile zugeordnet.
- [ ] 5.2 Doku: `docs/agent/05-frontend.md` (Komponenten, Variante), `08-verification.md` (Gate, Abnahme-Werkzeug).
- [ ] 5.3 Volles Gate: `make test`, `pnpm -C web build/test/lint`, `openspec validate ui-matchday`.
