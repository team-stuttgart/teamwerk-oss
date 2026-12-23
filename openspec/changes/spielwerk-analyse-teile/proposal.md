## Why

SpielWERK kann seit dem Change `video-parts` (spielwerk-oss) ein Spiel aus mehreren Videos
analysieren: Halbzeiten, abgebrochene Aufnahmen (Akku, Dateigröße). Die Analyse läuft über die
ganze Zeitachse aller Teile, mit Kamera-Abschnitten, wenn die Kamera zwischen den Teilen
umgestellt wurde. TeamWERK nimmt heute aber nur eine Analyse je Video an und vergleicht die
Länge der Analyse mit diesem einen Video: eine Analyse über zwei Halbzeiten wird mit
`video_mismatch` abgelehnt. Trainer können solche Analysen deshalb nicht mit der Mannschaft
teilen.

## What Changes

- **Teileliste im Manifest:** `manifest.json` darf `parts` enthalten: die Videos des Spiels in
  Reihenfolge mit ihrer Bildanzahl (`[{video_id, video_frames}]`). Die Analyse liegt am ersten
  Video. Ohne `parts` bleibt alles wie bisher.
- **Prüfung je Teil:** Das erste Teil ist das Video der Route, die Bilder der Teile ergeben die
  Bilder der Analyse, jedes Teil passt in der Länge zu seinem Video (±2 s). Jedes weitere Video
  gehört zum selben Team, ist fertig verarbeitet, darf vom Hochladenden beschickt werden und
  gehört zu keiner anderen Analyse.
- **Kamera-Abschnitte im Archiv:** `segments.json` und `cam<k>/{calibration,keyframes,
  annotations,scoreboard}.json` (k = 1 … 99) kommen auf die Namensliste.
- **Neue Tabelle `video_analysis_parts`:** die übrigen Videos zeigen auf die Analyse des ersten.
  Metadaten, Archiv und Löschen funktionieren an jedem Teilvideo; Liste und Detail zeigen
  „Analyse vorhanden“ an jedem Teilvideo. Die Metadaten nennen alle Videos (`parts`).
- Ein Teilvideo bekommt keine eigene Analyse (409 `part_of_analysis`).

## Capabilities

### New Capabilities

### Modified Capabilities

- `spielwerk-analyse`: Analyse eines Spiels aus mehreren Videos (Change `spielwerk-analyse`
  ist noch nicht archiviert; die Anforderungen kommen als ADDED hinzu).

## Impact

- Backend: `internal/videos` (Archivprüfung, Handler, Liste/Detail), Migration
  `104_video_analysis_parts`.
- Kein Frontend-Umbau: Liste und Detail lesen weiter `analysis_at`.
- SpielWERK (spielwerk-oss) schickt die Teileliste und lädt sie wieder; ältere SpielWERK-Versionen
  schicken keine `parts` und bleiben unverändert gültig.
