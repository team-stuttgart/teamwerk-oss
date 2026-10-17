# Tasks

## 1. Backend

- [x] 1.1 `internal/config`: `VideoEncoderDir` aus `VIDEO_ENCODER_DIR` (Default `./storage/video-encoder`); `.env.example` ergänzen. Verifikation: `go test ./internal/config/...`.
- [x] 1.2 `internal/videos/encoder_downloads.go`: Download-Token (`dl.<name>.<uid>.<exp>`, HMAC mit `VideoStreamSecret`, TTL 2 h) als reine Sign-/Verify-Funktionen neben `stream_token.go`. Verifikation: Unit-Tests für gültig, abgelaufen, manipuliert, falsche Datei, Stream-Token als Download-Token.
- [x] 1.3 Handler `EncoderDownloads` (`GET /api/videos/encoder-downloads`, Authenticated-Tier): listet vorhandene Dateien (Whitelist-Regex) mit Plattform, Größe, Version aus `VERSION`, signierter URL. Verifikation: `TestEncoderDownloads_ListeMitSigniertenLinks`, `_OhneLogin401`, `_FehlendeDateiNichtGelistet`.
- [x] 1.4 Handler `EncoderDownloadFile` (`GET /api/videos/encoder-downloads/file/{name}`, außerhalb JWT wie HLS): Whitelist + Token + `http.ServeContent`, Header laut design.md. Verifikation: `TestEncoderDownloadFile_GueltigerToken`, `_RangeRequest`, `_OhneOderFalscherToken403`, `_TokenAndererDatei403`, `_StreamTokenGiltNicht`, `_PathTraversal404`.
- [x] 1.5 Router: beide Routen eintragen; Tier-Matrix (`internal/permissions`) und ggf. Objektrechte-Matrix nachziehen. Verifikation: `make test` grün inkl. Arch-/Matrix-Gates.

## 2. Frontend

- [x] 2.1 `videoEncoderDownloads.ts`: GitHub-URL entfernen, Plattform-Labels behalten; Typ für die API-Antwort. Verifikation: `pnpm -C web build`.
- [x] 2.2 `VideosPage.tsx`: Menü lädt beim Öffnen `GET /api/videos/encoder-downloads`, rendert `<a href={url}>` je Plattform, „derzeit nicht verfügbar“ bei fehlender Datei, Ladezustand ohne Layout-Sprung. Verifikation: Vitest (Links mit `dt=`, fehlende Plattform, Fehler der Liste).

## 3. Deploy & Release

- [x] 3.1 `Makefile`: `VIDEO_ENCODER_DIR` in die Storage-Schleife von `deploy` (Prod + Beta), **nicht** in Backup/Restore; `setup-vps.sh` legt das Verzeichnis an. Verifikation: `make -n deploy` zeigt den Pfad.
- [x] 3.2 `make publish-encoder [TAG=] [ENV=beta]`: `gh release download` → `scp` → atomarer Tausch als `www-data`, schreibt `VERSION`. Verifikation: Trockenlauf mit `make -n`; echter Lauf durch den Maintainer.
- [x] 3.3 `release.yml`: Job `publish-encoder` (`needs: [tag, video-encoder]`, `environment: production`). Verifikation: `actionlint`, Lauf beim nächsten Release.
- [x] 3.4 `deploy/nginx-teamwerk.conf`: `location` für die Datei-Route (`proxy_buffering off`, `proxy_read_timeout 300s`); CSP-Deckungsgleichheitstest unberührt. Verifikation: `nginx -t` beim Deploy.

## 4. Doku & Abschluss

- [x] 4.1 `docs/agent/domains/video.md` (Gotcha „Video-Upload (Desktop-Tool)“ und Verteilung) und `docs/agent/10-deployment.md` (Storage-Pfad, `publish-encoder`) aktualisieren.
- [x] 4.2 Gesamtprüfung: `make test`, `make lint`, `pnpm -C web build/test/lint`, `openspec validate video-encoder-download-server --strict`.
- [ ] 4.3 Übergang auf Prod (Maintainer): `make deploy`, dann `make publish-encoder`; Download auf `/videos` mit einem Nicht-Admin-Konto prüfen.
