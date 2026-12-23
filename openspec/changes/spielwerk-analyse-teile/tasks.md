# Tasks

## 1. Backend

- [x] 1.1 Migration `104_video_analysis_parts` (up/down) laut design.md D1/D6. Verifikation: `go test ./internal/db/...`.
- [x] 1.2 `internal/videos/analysis_archive.go`: `parts` im Manifest, `checkParts`, Länge des ersten Teils, `segments.json` und `cam<k>/…` auf der Namensliste. Verifikation: `TestAnalysisArchive_TeileUndAbschnitte`, `TestAnalysisArchive_TeileFehlerhaft`, `TestAnalysisArchive_AbschnittNamen`.
- [x] 1.3 Handler: `checkAnalysisParts` (Team, Recht, Status, Länge, frei), Teileliste in einer Transaktion ersetzen, `part_of_analysis`, Broadcast `video-updated`. Verifikation: `TestAnalysisParts_*` (Happy Path und je Ablehnungsgrund).
- [x] 1.4 Meta, Archiv und Löschen über `analysisOwner` an jedem Teilvideo; `parts` in den Metadaten. Verifikation: `TestAnalysisParts_HochladenUndAnJedemTeil`, `TestAnalysisParts_LoeschenAmTeil`.
- [x] 1.5 `analysis_at` in Liste und Detail auch für Teilvideos (`LEFT JOIN video_analysis_parts`). Verifikation: `TestAnalysisParts_HochladenUndAnJedemTeil`, `TestAnalysisParts_TeilvideoGeloescht`.

## 2. Abschluss

- [ ] 2.1 `make test` inkl. Gates; Ende-zu-Ende mit SpielWERK (Spiel aus zwei Videos hochladen und an einem frischen Spielordner wieder laden) auf einer Testinstanz.
