## 1. Server

- [x] 1.1 `encoderFileRe` und `spielwerkFileRe` um die neuen Namen mit Version erweitern, alte Namen behalten; Tests für beide Listen

## 2. Web

- [x] 2.1 `lib/appDownloads.ts`: System und Mac-Prozessor erkennen, Angebote je App (Hauptknopf, übrige Systeme, Version); Unit-Tests
- [x] 2.2 `AppDownloadSection` und Knopf „Apps“ in `VideosPage`; Texte mit neuem Namen (Analyse-Hinweis, Badge); Seitentests für Mac, Windows, anderes Gerät, fehlende Datei, Ladefehler
- [x] 2.3 Sichtprüfung lokal (Beispielverein, Mac und Windows)

## 3. Betrieb

- [x] 3.1 `tools/video-encoder`, `video-encoder.yml` und Encoder-Jobs in `release.yml` entfernen
- [x] 3.2 `publish-encoder` aus `ENCODER_REPO`, `publish-videoanalyse` aus `VIDEOANALYSE_REPO` (alt `SPIELWERK_REPO`, `publish-spielwerk` als Alias); Skripte nehmen alte und neue Namen
- [x] 3.3 Doku: `.env.example`, `docs/agent`, `SELF_HOSTING.md`

## 4. Ausrollen

- [x] 4.1 Deploy des Servers (vor den App-Releases)
- [x] 4.2 VideoEncoder 1.91.0 und VideoAnalyse 0.3.0 veröffentlichen (`make publish-encoder`, `make publish-videoanalyse`)
