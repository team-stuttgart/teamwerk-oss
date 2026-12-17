# Tasks

## 1. Analyse am Video (Backend)

- [x] 1.1 Migration `103_video_analyses` (up/down) laut design.md. Verifikation: `go test ./internal/db/...`.
- [x] 1.2 `internal/config`: `VideoAnalysisDir` (`VIDEO_ANALYSIS_DIR`, Default `./storage/video-analyses`), `SpielwerkDir` (`SPIELWERK_DIR`, Default `./storage/spielwerk`); `.env.example`. Verifikation: `go test ./internal/config/...`.
- [x] 1.3 `internal/videos/analysis_archive.go`: Archivprüfung (Signatur, Namensliste, Größen, Zip-Bombe, Manifest, `match.json` ohne Namen) als reine Funktion. Verifikation: Unit-Tests je Ablehnungsgrund mit erzeugten Archiven.
- [ ] 1.4 Handler `Put`/`Meta`/`File`/`Delete` mit Objektprüfung (`CanViewVideo`, `CanUploadToTeam`/`CanUploadForGameViaDuty`, `CanManageTeamVideos`/Hochladender), atomares Schreiben, Broadcast `video-updated`. Verifikation: Tests aus der Tabelle in proposal.md.
- [ ] 1.5 `internal/videos`: `analysis_at` in Liste und Detail (`LEFT JOIN`), Lösch-Handler entfernt das Archiv. Verifikation: `TestVideoList_AnalyseFlag`, `TestVideoDelete_LoeschtAnalyse`.
- [ ] 1.6 Router, Tier-Matrix, Objektrechte-Matrix (Fixture: Video gehört Team B). Verifikation: `make test` inkl. Gates.

## 2. SpielWERK-Verteilung (Backend)

- [ ] 2.1 Download-Token-Zweck `sw.` neben `dl.`; Handler `SpielwerkDownloads` (Liste, Authenticated-Tier) und `SpielwerkDownloadFile` (außerhalb JWT, Whitelist, `ServeContent`). Verifikation: `TestSpielwerkDownloads_*`, `TestSpielwerkDownloadFile_*`.

## 3. Frontend

- [ ] 3.1 `VideosPage`/`VideoDetailPage`: Badge „Analyse vorhanden“ (lucide-Icon, `brand-*`), Hinweis „in SpielWERK öffnen“; `useLiveUpdates` auf `video-updated`. Verifikation: Vitest.
- [ ] 3.2 `lib/spielwerkDownloads.ts` und Eintrag im Download-Menü; „derzeit nicht verfügbar“ ohne Datei. Verifikation: Vitest.

## 4. Deploy

- [ ] 4.1 `Makefile`: beide Pfade in die Storage-Schleife, `VIDEO_ANALYSIS_DIR` in `backup-videos`/`restore-local-videos`; `setup-vps.sh`. Verifikation: `make -n deploy`.
- [ ] 4.2 `deploy/publish-spielwerk.sh` + `make publish-spielwerk [TAG=] [ENV=beta]` (öffentliches Repo, `SPIELWERK_REPO`). Verifikation: `make -n`; echter Lauf durch den Maintainer.
- [ ] 4.3 nginx-Beispiele: Datei-Route und `client_max_body_size 110m` für die Analyse-Route. Verifikation: `nginx -t` beim Deploy.

## 5. Doku & Abschluss

- [ ] 5.1 `docs/agent/domains/video.md` (Gotchas „Analyse am Video“, „SpielWERK: Verteilung“), `10-deployment.md`, Benutzerhandbuch.
- [ ] 5.2 Gesamtprüfung: `make test`, `make lint`, `pnpm -C web build/test/lint`, `openspec validate spielwerk-analyse --strict`.
