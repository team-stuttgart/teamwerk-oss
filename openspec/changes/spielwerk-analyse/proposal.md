## Why

SpielWERK (eigenes Open-Source-Repository `spielwerk-oss`) analysiert Spielvideos auf dem Rechner
der Trainer: Szenen, Angriffsphasen, Statistik, Wurfbild und die Wege der Spieler mit
Rückennummern. Die Ergebnisse liegen heute nur lokal auf diesem Rechner. Andere Trainer und die
Mannschaft können sie nicht ansehen, ohne das Spiel selbst noch einmal zu analysieren (auf einem
Apple-Silicon-Mac rund eine Stunde je Spiel).

Die Analyse gehört zu einem Video, das bereits in TeamWERK liegt: SpielWERK lädt das Video aus
TeamWERK und rechnet auf genau dieser Zeitachse. Die Ergebnisse sollen deshalb **am Video** in
TeamWERK abgelegt werden und von dort in SpielWERK wieder geladen werden können. Wer das Video
sehen darf, soll auch die Analyse sehen dürfen (Entscheidung des Maintainers).

SpielWERK selbst soll wie der Video-Encoder über TeamWERK verteilt werden: angemeldete Nutzer
laden die App vom eigenen Server.

## What Changes

- **Analyse am Video ablegen:** Neue Tabelle `video_analyses` (eine Analyse je Video) und
  Storage-Pfad `VIDEO_ANALYSIS_DIR`. SpielWERK lädt ein ZIP-Archiv mit einer festen Liste von
  Dateien hoch (Szenen, Phasen, Statistik, Spielerwege, Ball, Kalibrierung, Spielinfo).
  - `PUT /api/videos/{id}/analysis`: Hochladen/Ersetzen. Darf, wer für dieses Video hochladen
    darf (`CanUploadToTeam` oder der Dienst-Pfad `CanUploadForGameViaDuty`).
  - `GET /api/videos/{id}/analysis`: Metadaten (vorhanden, Größe, Zeitpunkt, hochgeladen von,
    SpielWERK-Version). Sichtbar exakt wie das Video (`CanViewVideo`).
  - `GET /api/videos/{id}/analysis/file`: das Archiv. Sichtbar wie das Video.
  - `DELETE /api/videos/{id}/analysis`: Löschen. Darf, wer Videos des Teams verwalten darf
    (`CanManageTeamVideos`), oder wer die Analyse hochgeladen hat.
  - Löschen eines Videos löscht seine Analyse mit (Zeile per `ON DELETE CASCADE`, Datei im
    Lösch-Handler).
- **Prüfung beim Hochladen:** Das Archiv wird am Inhalt geprüft, nicht am behaupteten Typ:
  ZIP-Signatur, nur Einträge aus einer festen Namensliste, keine Pfade, Grenzen für
  Archivgröße (100 MB) und entpackte Größe (400 MB). Alles andere → 400.
- **Anzeige in TeamWERK:** Videoliste und Videodetail zeigen „Analyse vorhanden“ mit Datum.
  Kein Analyse-Viewer im Browser (Abgrenzung siehe design.md).
- **SpielWERK verteilen:** Neuer Storage-Pfad `SPIELWERK_DIR`, Download-Liste
  `GET /api/spielwerk/downloads` (Authenticated-Tier) mit kurzlebigen, signierten Links und
  Datei-Route `GET /api/spielwerk/downloads/file/{name}` außerhalb der JWT-Middleware: dasselbe
  Muster wie die Encoder-Downloads, eigener Token-Zweck. Plattform: macOS Apple Silicon.
  Befüllt per `make publish-spielwerk [TAG=] [ENV=beta]` aus den Releases von `spielwerk-oss`
  (öffentliches Repository, keine Zugangsdaten nötig).
- **Frontend:** Download-Eintrag „SpielWERK für macOS (Apple Silicon)“ im Download-Menü auf
  `/videos` für alle Angemeldeten (wie der Encoder); ohne Web-Viewer ist die App der Weg zum
  Ansehen.

## Capabilities

### New Capabilities
- `spielwerk-analyse`: Analyseergebnisse aus SpielWERK am Video ablegen, laden, löschen.
- `spielwerk-verteilung`: SpielWERK-App über den TeamWERK-Server verteilen.

### Modified Capabilities
*(keine; die Video-Sichtbarkeit wird wiederverwendet, nicht geändert)*

## Impact

- Backend: `internal/videos` (neue Dateien `analysis.go`, `analysis_archive.go`,
  `spielwerk_downloads.go`; der Lösch-Handler räumt die Analyse mit ab; der Download-Token bekommt
  einen dritten Zweck). Im selben Package, weil die Analyse die Rechtefunktionen des Videos
  unverändert nutzt, `internal/config` (`VideoAnalysisDir`, `SpielwerkDir`), Router.
- Migration `103_video_analyses`.
- Frontend: `VideosPage.tsx`, `VideoDetailPage.tsx`, neue `lib/spielwerkDownloads.ts`.
- Deploy: `Makefile` (Storage-Schleife, `backup-videos`, `publish-spielwerk`), `deploy/setup-vps.sh`,
  `deploy/nginx-teamwerk.conf` (Upload-Größe der Analyse-Route, Datei-Route),
  `deploy/publish-spielwerk.sh`, `.env.example`.
- Doku: `docs/agent/domains/video.md`, `docs/agent/10-deployment.md`, Benutzerhandbuch.
- Gates: Tier-Matrix und Objektrechte-Matrix für alle neuen `{id}`-Routen; Broadcast-Gate
  (`PUT`/`DELETE` senden `video-updated`).
- Speicher: rund 25 MB je analysiertem Spiel (Spielerwege machen 80 % aus); gesichert wie die
  Videos (`make backup-videos`).

## Datenschutz

Die Spielerwege verbinden Positionen mit Rückennummern und damit mit Personen, überwiegend
Minderjährigen. Deshalb:

- Sichtbarkeit exakt wie das Video, an derselben Stelle geprüft (`CanViewVideo`); keine
  zusätzliche, weitere Freigabe.
- Die Analyse lebt nicht länger als ihr Video.
- Das Archiv enthält keine Namen: SpielWERK lädt nur Rückennummern hoch, keine Aufstellung mit
  Namen (`match.json` wird vor dem Hochladen auf Nummern reduziert, siehe design.md).
- Kein Push beim Hochladen einer Analyse (Abgrenzung; später möglich).

## Test-Anforderungen

| Route / Einheit | Testname | Erwartet |
|---|---|---|
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_TrainerDesTeams` | 201, Zeile + Datei, Broadcast `video-updated` |
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_ErsetztVorhandene` | 200, alte Datei weg, neue Metadaten |
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_DienstPfad` | 201 für Video-Dienst des Spiels |
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_FremdesTeam403` | 403 (bzw. 404, wenn das Video nicht sichtbar ist) |
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_KeinZip400` | 400 `invalid_archive` |
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_FremderEintrag400` | 400 für Pfad, `..`, unbekannten Namen |
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_ZuGross413` | 413 über 100 MB, 400 über 400 MB entpackt |
| `PUT /api/videos/{id}/analysis` | `TestAnalysisUpload_VideoNichtFertig409` | 409, solange das Video nicht `ready` ist |
| `GET /api/videos/{id}/analysis` | `TestAnalysisMeta_SichtbarWieVideo` | 200 für Spieler/Eltern des Teams, 404 für Fremde |
| `GET /api/videos/{id}/analysis` | `TestAnalysisMeta_Keine404` | 404 `not_found`, wenn keine Analyse existiert |
| `GET /api/videos/{id}/analysis/file` | `TestAnalysisFile_Inhalt` | 200, `application/zip`, `attachment` |
| `GET /api/videos/{id}/analysis/file` | `TestAnalysisFile_Fremde404` | 404 |
| `DELETE /api/videos/{id}/analysis` | `TestAnalysisDelete_Verwalter` | 204, Zeile + Datei weg, Broadcast |
| `DELETE /api/videos/{id}/analysis` | `TestAnalysisDelete_Hochladender` | 204 |
| `DELETE /api/videos/{id}/analysis` | `TestAnalysisDelete_Spieler403` | 403 |
| `DELETE /api/videos/{id}` | `TestVideoDelete_LoeschtAnalyse` | Analyse-Zeile und Datei weg |
| Liste/Detail Video | `TestVideoList_AnalyseFlag` | `analysis_at` gesetzt bzw. null |
| `GET /api/spielwerk/downloads` | `TestSpielwerkDownloads_Liste` / `_OhneLogin401` | 200 mit `dt=`-Links / 401 |
| `GET …/spielwerk/downloads/file/{name}` | `TestSpielwerkDownloadFile_Token` | 200/206; 403 ohne, mit fremdem oder Encoder-Token; 404 außerhalb der Whitelist |
| Frontend | `VideosPage`/`VideoDetailPage` Vitest | Badge „Analyse vorhanden“; SpielWERK-Download im Menü |

**Garantierte Invarianten:** Niemand kann eine Analyse sehen, dessen Video er nicht öffnen kann.
Keine Analyse überlebt ihr Video. Auf dem Server liegt nur, was die Namensliste erlaubt.
