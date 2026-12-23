## Why

Auf `/videos` stehen die Downloads des Video-Encoders und von SpielWERK im Menü „Video hochladen“,
ohne Version: Wer eine alte Fassung hat, sieht nicht, ob es eine neue gibt. Beide Apps werden
außerdem eigene Projekte mit eigenem Repository und neuem Namen: TeamWERK-VideoEncoder
(`teamwerk-oss-videoencoder`, bisher `tools/video-encoder` hier) und TeamWERK-VideoAnalyse
(`teamwerk-oss-videoanalyse`, bisher SpielWERK in `spielwerk-oss`).

## What Changes

- Der Knopf heißt **„Apps“**. Das Menü zeigt je App einen Abschnitt mit Name und einem Satz,
  einem **Hauptknopf für das System dieses Rechners mit der Version** („1.91.0 für macOS laden“)
  und den übrigen Systemen als Links darunter. Die Version steht je App genau einmal da.
- Erkannt werden macOS und Windows am Browser, der Prozessor eines Macs über die User-Agent
  Client Hints (nur Chromium); ohne Angabe kommt Apple Silicon nach vorn, Intel steht darunter.
  Andere Geräte (Linux, Tablet, Telefon) bekommen keinen Hauptknopf, nur die Links mit Version.
- Die Datei-Whitelists nehmen die neuen Namen mit Version an (`teamwerk-videoencoder-<v>-…`,
  `teamwerk-videoanalyse-<v>-…`), die alten bleiben für den Übergang erlaubt.
- **BREAKING (Betrieb):** Der Encoder wird hier nicht mehr gebaut: `tools/video-encoder`, der
  Workflow `video-encoder.yml` und die Encoder-Jobs in `release.yml` entfallen. Releases entstehen
  lokal im Encoder-Repository; `make publish-encoder` holt sie aus `ENCODER_REPO`.
  `make publish-videoanalyse` (alt `publish-spielwerk`) holt aus `VIDEOANALYSE_REPO` (alt
  `SPIELWERK_REPO`).
- Texte nennen die Apps mit neuem Namen (Analyse-Hinweis am Video, Badge-Titel).

## Capabilities

### New Capabilities
- `app-downloads`: Menü „Apps“ auf `/videos` mit Version und Auswahl passend zum Rechner, Dateinamen der Apps.

### Modified Capabilities
(keine: die Download-Routen und ihre Berechtigung bleiben wie in video-encoder-download-server und spielwerk-analyse)

## Impact

- Web: `VideosPage.tsx`, neu `lib/appDownloads.ts` und `components/AppDownloadSection.tsx`.
- Server: `encoderFileRe`, `spielwerkFileRe`.
- Betrieb: `deploy/publish-encoder.sh`, `deploy/publish-spielwerk.sh`, Makefile, `.env.example`, CI.
- Reihenfolge: dieser Change muss auf dem Server sein, bevor VideoEncoder 1.91.0 und
  VideoAnalyse 0.3.0 veröffentlicht werden.
