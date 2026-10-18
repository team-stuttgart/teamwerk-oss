# Tasks

## 1. Fundament

- [x] 1.1 `PAGE_HEADER` in `web/src/lib/buttonStyles.ts` mit Kommentar (negative Ränder und negatives `top` gegen das Padding von `<main>`, Einbauregeln). Pilot: `KalenderPage` mit Kopfzeile und Monatsnavigation im Sticky-Block. Prüfen: Probe Desktop/Mobil bündig.
- [x] 1.2 `PAGE_HEADER_TABS` für Kopfzeilen, die mit einer `TAB_BAR` enden. Prüfen: Screenshot zeigt eine einzige Linie.

## 2. Seiten

- [x] 2.1 Nutzer und Spielbetrieb: Profil, Mein Trainingstagebuch, Termine, Videos, Staffeln, Anwesenheit, Trainingstagebuch. Dashboard bewusst unverändert (Übersicht ohne Filter). Prüfen: Probe je Route grün; Termine-Tabellenansicht passt weiter (`max-h` unverändert).
- [x] 2.2 Verein: Mein Team, Dokumente (mit Breadcrumb), Dienste, Dienst-Rangliste, Mitfahrten, Spielberichte, Spielbericht prüfen. Chat bewusst unverändert (`<main>` scrollt dort nicht). Prüfen: Probe je Route grün.
- [x] 2.3 Verwaltung: Nutzer, Mitglieder, Kader (mit Altersklassen-Tabs), Übungsgruppen, Diensttypen, Dienstplan-Vorlagen, Veranstaltungsorte, Vereinsfunktionen, Beitragslauf, Tresor, Einstellungen (mit Tabs), Wartungsmodus, Aktivitätsprotokoll. Prüfen: Probe je Route grün.
- [x] 2.4 Staffeln: Steuerzeile (Auswahl, Suche, „Jetzt abrufen“) bricht auf Mobile um statt rechts aus dem Bild zu ragen.

## 3. Doku und Verifikation

- [x] 3.1 `docs/agent/05-frontend.md`: `PAGE_HEADER`/`PAGE_HEADER_TABS` in der Tabelle der verbindlichen Klassen-Strings.
- [x] 3.2 Gates: `pnpm -C web exec tsc -b --noEmit`, `pnpm -C web lint` (0 Fehler), `pnpm -C web exec vitest run` (alle grün).
