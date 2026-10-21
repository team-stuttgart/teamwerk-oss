# Tasks

Alles nur unter `data-ui="matchday"`; klassisch bleibt unverändert. **Prüfen** heißt je Task zusätzlich: `pnpm -C web exec tsc -b --noEmit`, betroffene Vitest und `src/lib/__tests__` grün, Bildpaar der betroffenen Seite mit `FILTER=<task> make ui-vergleich` (alt unverändert, neu wie auf dem Review-Board, Rahmen 3b/9b).

## 0. Vorbereitung

- [x] 0.1 Deltas des laufenden Changes `ui-matchday` angleichen: „Grün SHALL nur Zusage …“ auf die Regel „Grün trägt Ink“ verweisen, Tab-Leiste „Kalender“ → „Termine“. Prüfen: `openspec validate ui-matchday` (ohne --strict: dessen Längen-Warnungen bestanden schon vorher) und `openspec validate ui-matchday-regeln --strict` grün.

## 1. Allgemeine Regeln in `matchday.css`

- [x] 1.1 Grün trägt Ink: Training-Datumsblock, Kalenderkachel, Typ-Filter, Spaltenkopf der Matrix, Hero-Etikett, Zähler auf Grün (`bg-brand-green text-white` unter matchday → Ink). Prüfen: Bildpaar Termine/Kalender/Tabelle/Detail; keine weiße Schrift auf Grün.
- [x] 1.2 Fokus in Feldern: 3 px Akzent innen am Ink-Rahmen (Input, Select, Textarea, Header-Feld, Zahlenfeld, `.ui-fld`), Buttons/Checkbox/Radio unverändert. Prüfen: Bildpaar Mitglieder mit fokussiertem Suchfeld (Kopf) sichtbar.
- [x] 1.3 Kopf-Controls auf Akzentflächen mit Akzent füllen (`ui-tone-neutral`, Chips aus, `ui-back-btn` in `.ui-page-header`, `.ui-hero`, `.ui-chat-conv-head`), Hover Weiß. Prüfen: Bildpaar Dienste 360 px und Termine 1440 px, keine Linien in Buttons.
- [x] 1.4 Mindestgrößen (12 px absolut; Stempel und Tab-Label 13 px; Zeit/Ort/Meta 14–15 px) und flüssiger Seitentitel `clamp(1.75rem, 9vw, 2.5rem)` (Hero-Titel ausgenommen). Prüfen: Bildpaar Kalender und Vereinsfunktionen bei 360 px, Titel ohne Überlauf.
- [x] 1.5 Formregel: Schalter, Ordner-Menü, Chat-Werkzeuge/Senden, Rechte-Stufen, „Anfragen“ scheren (Inhalt zurückgeschert); zentrale Rundungs-Reset-Regel (außer `.ui-avatar`, `img`, `.animate-spin`) und eckige Personen-Chips. Prüfen: Bildpaare Profil, Dokumente, Chat, Vereinsfunktionen, Dienste, Termin-Detail.
- [x] 1.6 Segment trennen: Mitfahrt-Knöpfe auf `ui-seg-item`/`ui-seg-item-on` (`MitfahrgelegenheitenPage.tsx`), `.ui-seg` als gerader Container mit gescherten Kindern. Prüfen: `MitfahrgelegenheitenPage`-Tests grün, Bildpaar Kader und Mitfahrt-Dialog.

## 2. Rückmeldung, Typfarbe, Datumsblock

- [ ] 2.1 Komponente `components/ui/RsvpMark.tsx` (`state: yes|no|maybe|none`, `label`) mit „?“-SVG-Komponente; klassisch rendert sie das bisherige Symbol, unter matchday die Box; Regeln in `matchday.css` (Zusage Ink-Haken auf Grün, Absage weißes Kreuz auf Rot, „?“, leere Box). Prüfen: `RsvpMark.test.tsx` (vier Zustände × beide Varianten, `aria-label`).
- [ ] 2.2 `TerminMatrix` nutzt `RsvpMark` für Zellen und Legende (Daumen/Kreis nur noch klassisch). Prüfen: `TerminMatrix.test.tsx`, `TerminePage.matrix.test.tsx` grün; Test für Symbol unter matchday.
- [ ] 2.3 `TermineDetailPage` nutzt `RsvpMark`, unter matchday auch für „keine Rückmeldung“. Prüfen: neuer Fall in `TermineDetailPage.selfRsvp.test.tsx`; Bildpaar Termin-Detail.
- [ ] 2.4 RSVP-Button der Terminliste: Zusage Ink auf Grün, vielleicht gewählt Ink-Fläche mit weißem „?“, „?“-Symbol statt `HelpCircle` unter matchday. Prüfen: `TerminePage.test.tsx` grün; Bildpaar Termine.
- [ ] 2.5 `data-type` an Termin-, Dienst- und Mitfahrt-Karten; `--md-type` nur daraus, Ableitung aus `border-brand-*` und Streifen an allen `.kachel` entfernen. Prüfen: Test „Karte trägt `data-type`“ in `TerminePage.test.tsx`; Bildpaar Kalender ohne Streifen am Rahmen, Termine/Dienste/Mitfahrten mit Streifen.
- [ ] 2.6 Ein Datumsblock: `DayBlock` mit optionalem `type` und Struktur des Termin-Blocks; `StaffelnPage` nutzt `DayBlock` statt `SpielTag`; Regeln `.ui-spiel-day`/`.ui-rday` und 60-px-Spalten ersetzen. Prüfen: Staffeln- und Spielbericht-Tests grün; Bildpaar Staffel-Spielplan und Spielberichte.

## 3. Navigation

- [ ] 3.1 Touch-Shell: `AppShell` behandelt `matchday && (max-width: 1023px) and (pointer: coarse)` wie das Handy, setzt `data-shell="touch"`; `matchday.css` schaltet darunter ab 640 px App-Leiste ein, Seitenleisten-Spalte aus, Kopf-Controls 40 px; Querformat (≤ 500 px Höhe) kompakter Hero und Tab-Leiste 48 px. Prüfen: `AppShell.bottomnav.test.tsx` (768 px coarse → BottomNav; 1024 px → keine; fein 800 px → keine; ohne Variante → keine); Bildpaar Tablet 768 und Handy quer (Gerätematrix des Review-Skripts).
- [ ] 3.2 Tab „Termine“ statt „Kalender“ (aktiv auf `/termine` und `/kalender`) und Instanz-Kurzname in der Seitenleiste unter matchday. Prüfen: `AppShell.bottomnav.test.tsx` (Label, aktiver Tab, Kurzname).

## 4. Gates und Abschluss

- [ ] 4.1 `matchday.gate.test.ts`: Rundungs-Gate (`border-radius` ≠ 0 nur an Allowlist) und Grün-Gate (keine Regel mit Grün als Fläche und Weiß als Schrift), je mit Poison-Test und Verwaist-Check. Prüfen: `pnpm -C web exec vitest run src/lib/__tests__/matchday.gate.test.ts`.
- [ ] 4.2 Doku: `docs/agent/05-frontend.md` (Gestaltungsregeln der Variante, `RsvpMark`, `data-type`, Touch-Shell), `docs/agent/08-verification.md` (neue Gate-Prüfungen), `docs/ui-matchday/status.txt` (Folgepunkte V10/V12). Prüfen: Doku nennt nur existierende Dateien und Klassen.
- [ ] 4.3 Volles Gate: `make test`, `pnpm -C web build`, `pnpm -C web test`, `pnpm -C web lint` (keine neuen Warnungen), `openspec validate ui-matchday-regeln --strict`, `make ui-vergleich` über alle Routen (alt unverändert). Prüfen: alle Befehle grün.

## Workflow follow-up

- Review-Board „TeamWERK matchday – Designkonzept & Review“ mit den Aufnahmen aus dem fertigen Stand aktualisieren und Abnahme durch den Verein einholen.
- Archivieren nach `ui-matchday` (dessen Deltas zuerst), dann diesen Change.
