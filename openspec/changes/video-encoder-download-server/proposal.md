## Why

Die Download-Links für den Video-Encoder auf `/videos` zeigen auf `github.com/<owner>/<repo>/releases/latest/download/…`. Das funktionierte nur, solange das Repository öffentlich war. Seit dem 11.10.2026 ist es privat (Prod-Datenbankstände lagen öffentlich in der Historie; Repo neu angelegt, privat). Release-Assets eines privaten Repositories sind nur für angemeldete GitHub-Nutzer mit Repo-Zugriff erreichbar — Filmende bekommen 404 und können keine Videos mehr hochladen, weil der Browser-Upload entfallen ist.

Die Binaries sollen deshalb vom TeamWERK-Server selbst ausgeliefert werden, und zwar **nur an angemeldete Nutzer** (Entscheidung 11.10.2026).

## What Changes

- **Ablage auf dem Server:** Neuer Storage-Pfad `VIDEO_ENCODER_DIR` (Prod: `/var/lib/teamwerk/video-encoder`), enthält genau die Assets des neuesten Releases. Nicht im Backup (aus jedem Release reproduzierbar).
- **Download-Liste mit signierten Links:** `GET /api/videos/encoder-downloads` (Authenticated-Tier) liefert je vorhandener Datei Plattform, Dateiname, Größe und eine kurzlebige Download-URL mit `?dt=`-Token (HMAC, an Dateiname und Nutzer gebunden, getrennter Zweck-Präfix zum Stream-Token).
- **Auslieferung:** `GET /api/videos/encoder-downloads/file/{name}?dt=…` prüft nur den Token (kein JWT — ein normaler Link-Klick schickt den im Speicher gehaltenen Access-Token nicht mit), liefert per `http.ServeContent` (Range-fähig, fortsetzbar) mit `Content-Disposition: attachment`. Dateiname über Whitelist-Regex, kein Path-Traversal.
- **Frontend:** Das Download-Menü auf `/videos` lädt beim Öffnen die Liste und verlinkt die signierten URLs; fehlt eine Datei, steht dort „derzeit nicht verfügbar“ statt eines toten Links. `videoEncoderDownloads.ts` verliert die GitHub-URL.
- **Veröffentlichen:** Neuer Release-Job `publish-encoder` (nach `video-encoder`, Environment `production`) lädt die Assets des Tags per `gh release download` und kopiert sie atomar auf den VPS. Für Übergang, Beta und Notfall: `make publish-encoder [TAG=vX.Y.Z] [ENV=beta]`.
- **nginx:** eigene `location` für die Datei-Route (`proxy_buffering off`, lange Timeouts), analog zum HLS-Block.
- **BREAKING (Spec):** Die Anforderung „Verteilung über GitHub Releases“ (`video-offline-encoding-tool`) — ausdrücklich *kein* VPS-Hosting, *kein* Auth-Proxy — entfällt und wird durch „Verteilung über den TeamWERK-Server“ ersetzt. Die GitHub-Release-Assets bleiben als Quelle bestehen.

## Capabilities

### New Capabilities
*(keine)*

### Modified Capabilities
- `video-offline-encoding-tool`: Verteilung der Tool-Binaries über den TeamWERK-Server mit Login statt über öffentliche GitHub-Release-Links.

## Impact

- Backend: `internal/config` (`VideoEncoderDir`), `internal/videos` (neue Datei `encoder_downloads.go` + Token-Zweck), `internal/app/router.go` (Liste im Authenticated-Tier, Datei-Route außerhalb, wie HLS).
- Frontend: `web/src/lib/videoEncoderDownloads.ts`, `web/src/pages/VideosPage.tsx`.
- Deploy: `deploy/nginx-teamwerk.conf`, `Makefile` (Storage-Schleife, `publish-encoder`), `deploy/setup-vps.sh`, `.env.example`, `.github/workflows/release.yml`.
- Doku: `docs/agent/domains/video.md`, `docs/agent/10-deployment.md`.
- Gates: Tier-Matrix (`internal/permissions`) für beide Routen; Broadcast-Gate unberührt (nur GET).
- Speicher: ~130 MB je Version auf dem VPS, nur die neueste Version liegt dort.

## Test-Anforderungen

| Route / Einheit | Testname | Erwartet |
|---|---|---|
| `GET /api/videos/encoder-downloads` | `TestEncoderDownloads_ListeMitSigniertenLinks` | 200, je vorhandener Datei ein Eintrag mit `url` inkl. `dt=` |
| `GET /api/videos/encoder-downloads` | `TestEncoderDownloads_OhneLogin401` | 401 |
| `GET /api/videos/encoder-downloads` | `TestEncoderDownloads_FehlendeDateiNichtGelistet` | 200, Plattform ohne Datei fehlt bzw. `available:false` |
| `GET …/file/{name}` | `TestEncoderDownloadFile_GueltigerToken` | 200, Inhalt, `Content-Disposition: attachment` |
| `GET …/file/{name}` | `TestEncoderDownloadFile_RangeRequest` | 206 bei `Range`-Header |
| `GET …/file/{name}` | `TestEncoderDownloadFile_OhneOderFalscherToken403` | 403 ohne Token, mit manipuliertem oder abgelaufenem Token |
| `GET …/file/{name}` | `TestEncoderDownloadFile_TokenAndererDatei403` | 403, Token für Datei A öffnet Datei B nicht |
| `GET …/file/{name}` | `TestEncoderDownloadFile_StreamTokenGiltNicht` | 403, ein HLS-Stream-Token ist kein Download-Token |
| `GET …/file/{name}` | `TestEncoderDownloadFile_PathTraversal404` | 404 für `../`, unbekannte Endung, Name außerhalb der Whitelist |
| Frontend | `VideosPage` Vitest | Menü zeigt signierte Links; fehlende Datei → „derzeit nicht verfügbar“ |

**Garantierte Invariante:** Die Tool-Binaries erreicht nur, wer in TeamWERK angemeldet ist oder einen von TeamWERK für ihn ausgestellten, kurzlebigen und an genau diese Datei gebundenen Link hat; keine Download-URL zeigt auf ein Ziel außerhalb der eigenen Instanz.
