# Proposal: ui-matchday-regeln

## Why

Die Variante `matchday` (Change `ui-matchday`) ist auf allen Seiten umgesetzt, aber ohne gemeinsame Regelschicht: Jede Seite hat ihre eigenen Marker in `matchday.css` bekommen (837 von 1127 Zeilen sind Seiten-Overrides). Ein Design-Review über 66 Aufnahmen in sechs Gerätegrößen (Board „TeamWERK matchday – Designkonzept & Review“) zeigt die Folgen: Weiß auf Training-Grün mit 2,55:1 (111 Textstellen unter WCAG AA), Zusage in drei Farben und drei Symbolsprachen, Scherung ohne Regel, Rundungsreste, Kalendertexte mit 9–11 px, und zwischen 640 und 1023 px (Tablet, Handy quer) eine Desktop-Shell mit 30-px-Bedienelementen auf Touch-Geräten. Die Gegenvorschläge sind mit dem Verein auf dem Board abgestimmt; ohne sie würde jede weitere Seite die Abweichungen neu erzeugen.

## What Changes

Alles nur unter `<html data-ui="matchday">`; ohne Variante (Prod) ändert sich nichts.

- **Farbe:** Grün trägt immer Ink-Schrift (Training-Fläche und Zusage, 7,22:1). Typstreifen nur noch an Termin-, Dienst- und Mitfahrt-Karten, abgeleitet aus einem `data-type`-Attribut statt aus Rahmenklassen.
- **Rückmeldung einheitlich** in RSVP-Kästchen (Termin-Detail), Matrix-Zelle (Termine-Tabelle) und RSVP-Button (Terminliste): Zusage Ink-Haken auf Grün, Absage weißes Kreuz auf Rot, vielleicht „?“ in Ink-Box (gewählt: Ink-Fläche mit weißem „?“), keine Rückmeldung weiße Box mit Ink-Rahmen. Die Matrix verliert Daumen- und Kreis-Icons, das Detail zeigt auch „keine Rückmeldung“ als Box.
- **Form:** Was man drückt, wählt oder ausfüllt, ist geschert (Felder bleiben geschert); Schalter, Ordner-Menü, Chat-Werkzeuge, Rechte-Stufen und „Anfragen“ ziehen nach. Segment-Umschalter: Container gerade, Segmente geschert. Keine Rundungen außer Avataren.
- **Fokus in Feldern:** Akzent 3 px innen am Ink-Rahmen statt außen (im Akzent-Seitenkopf sonst unsichtbar). Buttons, Checkbox und Radio behalten den heutigen Fokus.
- **Kopf-Controls auf Akzentflächen** (neutrale Buttons, Chips aus, Zurück-Knopf) in Akzent gefüllt, damit die Spielfeldlinien nicht durchscheinen; Handy und Desktop.
- **Typografie:** Mindestgrößen (12 px absolut, 13 px Stempel/Nav-Label, 14–15 px Meta), flüssiger Seitentitel `clamp(1.75rem, 9vw, 2.5rem)`.
- **Ein Datumsblock:** Staffel-Spiel und Spielbericht nutzen den 56-px-Termin-Block statt eigener 60-px-Spalten.
- **Touch-Shell:** Touch-Geräte unter 1024 px (Tablet, Handy quer) bekommen AppBar und BottomNav wie das Handy, Kopf-Controls 40 px; im Querformat kompakter Hero und flache BottomNav.
- **Benennung/Absender:** BottomNav-Tab „Termine“ statt „Kalender“ (er öffnet `/termine`); die Seitenleiste zeigt den Instanznamen statt „TeamWERK“.
- **Gate:** `matchday.css` setzt Rundungen nur an Avataren und nie Weiß auf Grün; beides mechanisch geprüft.

Nicht Teil: Kopf einklappen beim Scrollen, Filter in ein Sheet (V10), Bausteine statt Seiten-Overrides insgesamt (V12), Kalender-Endzeiten im Wochenraster, eine Danger-Regel. Diese bleiben als Folgepunkte auf dem Board.

## Capabilities

### New Capabilities

- `matchday-gestaltungsregeln`: verbindliche Farb-, Form-, Fokus- und Größenregeln der Variante `matchday` sowie die einheitliche Darstellung der Rückmeldung.

### Modified Capabilities

- `mobile-navigation`: Touch-Shell mit BottomNav auch für Touch-Geräte unter 1024 px; Tab „Termine“ statt „Kalender“; Instanzname in der Seitenleiste.

## Impact

- Frontend: `web/src/matchday.css` (Regeln, keine neue Datei), `components/AppShell.tsx` (Shell-Bedingung, Tab-Label, Absender), `components/TerminMatrix.tsx` und `pages/TermineDetailPage.tsx` (Rückmelde-Symbole), `pages/TerminePage.tsx` („?“-Icon), die Termin-/Dienst-/Mitfahrt-Karten (`data-type`), `components/DayBlock.tsx` und `pages/StaffelnPage.tsx` (ein Datumsblock), `pages/MitfahrgelegenheitenPage.tsx` (Segment-Marker), neue Komponente `components/ui/RsvpMark.tsx`, neue Gate-Tests unter `web/src/lib/__tests__/`.
- Backend, API, Rechte, Datenbank: keine Änderung.
- Prod unverändert, solange `UI_VARIANT` nicht gesetzt ist. Kein RAM-Mehrbedarf, keine neue Abhängigkeit.
- Der laufende Change `ui-matchday` sagt in seinen Deltas „Grün nur Zusage“ und „Tab-Leiste unter 640 px mit Eintrag Kalender“; beide Sätze werden in diesem Change angepasst (Task 0.1), damit die Specs beim Archivieren nicht widersprechen.

## Test-Anforderungen

Keine neuen Routen. Geprüft wird über Vitest und den Bildvergleich.

| Was | Test | Erwartung |
|---|---|---|
| Touch-Shell | `AppShell.bottomnav.test.tsx` (erweitert) | BottomNav bei 768 px mit `pointer: coarse`; keine bei 1024 px; keine ohne Variante |
| Tab-Label | `AppShell.bottomnav.test.tsx` | Eintrag heißt „Termine“, aktiv auf `/termine` und `/kalender` |
| Absender | `AppShell.bottomnav.test.tsx` | Seitenleiste zeigt `instance.short_name` |
| Matrix-Symbole | `TerminMatrix.test.tsx` | Zusage/Absage/vielleicht/keine haben je ihr Symbol und `aria-label` wie bisher |
| Detail „keine Rückmeldung“ | `TermineDetailPage.selfRsvp.test.tsx` | leere Box mit Label „keine Rückmeldung“ |
| Typstreifen | `TerminePage.test.tsx` | Karte trägt `data-type` passend zum Termintyp |
| Rundungs-Gate | `matchday.gate.test.ts` | `border-radius` ≠ 0 in `matchday.css` nur an Allowlist; Poison-Test |
| Grün-Gate | `matchday.gate.test.ts` | `matchday.css` setzt auf Grün nie Weiß als Text-/Symbolfarbe; Poison-Test |
| Klassisch | bestehende Vitest | unverändert grün |

Invariante: Ohne `data-ui="matchday"` ist das gerenderte DOM jeder Seite bis auf neue Marker und `data-type`-Attribute identisch mit heute.
