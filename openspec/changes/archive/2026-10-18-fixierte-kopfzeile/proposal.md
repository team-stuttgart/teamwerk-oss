# Proposal: fixierte-kopfzeile

## Why

Auf langen Seiten (Termine, Kalender, Dienste, Mitglieder, Protokoll …) scrollt die Kopfzeile mit Titel, Filtern, Suche und Aktionen aus dem Bild. Wer weiter unten in einer Liste steht, sieht nicht mehr, welcher Filter gerade gilt, und muss zum Ändern erst wieder nach oben scrollen. Einzelne Seiten hatten dafür eigene Lösungen (`sticky top-0` an einer Suchleiste), die meisten keine.

## What Changes

- Neue Konstanten in `web/src/lib/buttonStyles.ts`:
  - `PAGE_HEADER`: Die Kopfzeile bleibt beim Scrollen von `<main>` oben stehen. Weißer Grund über die volle Breite (negative Ränder über das Padding von `<main>`), Trennlinie unten. `top` ist negativ in Höhe des `<main>`-Paddings, weil Sticky am Inhaltsrand des Scroll-Containers andockt.
  - `PAGE_HEADER_TABS`: dasselbe ohne eigene Linie und Unterabstand, für Kopfzeilen, die mit einer `TAB_BAR` enden. Deren Unterstrich ist dann die einzige Trennlinie.
- Alle Seiten der Navigation (Nutzer, Spielbetrieb, Verein, Verwaltung) setzen die Konstante auf ihre Kopfzeile. Zur Kopfzeile gehört, was die Liste darunter steuert: `<h1>`, Filter, Suche, Auswahlfelder, Aktionen, Breadcrumb (Dokumente), Monatsnavigation (Kalender), Tab-Leisten (Profil, Staffeln, Kader, Einstellungen), Filterzeilen (Beitragslauf, Veranstaltungsorte, Protokoll).
- Seiten mit schmaler Spalte (`max-w-*`) tragen die Breitenbegrenzung innen im Header und im Inhalt darunter, nicht mehr am Seiten-Wrapper. Sonst klebte die Kopfzeile nur über der Spalte und Inhalt schaute daneben hervor.
- Das Dashboard bleibt unverändert: Es ist eine Übersicht ohne Filter, eine stehende Kopfzeile bringt dort nichts.
- Der Chat bleibt unverändert: `<main>` scrollt dort nicht, Liste und Verlauf scrollen in eigenen Bereichen, der Titel steht bereits fest.
- `docs/agent/05-frontend.md` nennt die Konstante in der Tabelle der verbindlichen Klassen-Strings.

Nicht Teil des Changes: kompaktere Filter auf Mobile. Einige Kopfzeilen (Beitragslauf, Mitglieder) sind auf 390 px Breite 250–300 px hoch, weil volle Selects untereinander stehen. Das ist der bisherige Inhalt der Kopfzeile, nur jetzt fixiert.

## Capabilities

### New Capabilities

<!-- keine -->

### Modified Capabilities

- `component-standards`: Neue Requirement zur fixierten Seiten-Kopfzeile und ihrer Herkunft aus `PAGE_HEADER`/`PAGE_HEADER_TABS`.

## Impact

- Frontend: `web/src/lib/buttonStyles.ts`, 28 Seiten unter `web/src/pages/` (inkl. `pages/admin/`).
- Kein Backend, keine API, keine Migration.
- Sichtbar für alle Nutzer: Die Kopfzeile bleibt stehen und hat eine Trennlinie. Einzelne Hinweise (Staffeln: Abruf-Hinweis und Fehler; Protokoll: Erklärtext) stehen jetzt unter statt in der Kopfzeile, damit sie nicht dauerhaft Platz belegen.

## Test-Anforderungen

Keine neuen Routen und keine Geschäftslogik. Verifiziert lokal in Chromium (Playwright gegen Prod-Binary bzw. Vite mit `e2e-seed`-DB) für jede Route der Navigation, Desktop 1280×800 und Mobil 390×844: Nach dem Scrollen von `<main>` liegt die Oberkante der Kopfzeile bündig an der Oberkante von `<main>`, sie verdeckt den gescrollten Inhalt und reicht über die volle Breite. Bestehende Gates (`buttonStyles`, `designTokens`, `typography`, `eckfahne`) und alle Vitest-Tests bleiben grün.
