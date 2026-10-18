# Tasks

## 1. Backend

- [x] 1.1 `internal/games`: `GET /api/games?from&to` (`window.go`, `queryDateWindow`), Filter über `date`/`end_date`, ohne 200er-Kappung, Sichtbarkeit unverändert; 400 `invalid_date`. Tests in `window_test.go`.

## 2. Frontend-Bausteine

- [x] 2.1 `lib/week.ts` (Woche, KW, Label, `?date=`) mit Tests.
- [x] 2.2 `lib/weekLayout.ts` (Spuren, Stundenbereich) mit Tests.
- [x] 2.3 `EventNoteIndicator`: `StickyNote` statt `AlertTriangle`, gedämpft; `EventInfoModal`: offene Dienst-Slots mit `ClipboardList`.
- [x] 2.4 `components/KalenderWochenRaster.tsx` mit Tests.

## 3. Kalender

- [x] 3.1 `KalenderPage`: Woche statt Monat (Zustand, Laden je Woche, Navigation, Wischen, URL), Raster einbauen, Ganztagsband, Fokus-Scroll, Dienst-Export-Vorbelegung.

## 4. Doku und Verifikation

- [x] 4.1 `docs/agent/domains/termine.md`: Kappung im Kalender behoben.
- [x] 4.2 Live-Probe lokal (Desktop + Handy) und Gates.
