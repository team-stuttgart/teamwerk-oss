## Context

Analysen liegen als geprüftes ZIP unter `VIDEO_ANALYSIS_DIR/<video_id>.zip`, Metadaten in
`video_analyses` (eine Zeile je Video). SpielWERK rechnet ein Spiel aus mehreren Videos auf einer
Zeitachse; Bildnummern laufen über alle Teile.

## Goals / Non-Goals

**Goals:** eine Analyse für mehrere Videos ablegen, an jedem Teilvideo finden, laden und löschen.

**Non-Goals:** Teile verschiedener Teams; Teile ohne eigenes Video in TeamWERK; Abspielen der
Teile hintereinander in der Web-Oberfläche.

## Decisions

- **D1 Analyse am ersten Video.** Archiv und `video_analyses`-Zeile bleiben wie bisher am ersten
  Video; `video_analysis_parts(video_id PK, analysis_video_id, position)` verweist die übrigen
  dorthin. Alternative „eigene Tabelle für Spiele aus Teilen“ verworfen: änderte alle Routen.
- **D2 Ein Video, höchstens eine Analyse.** `video_id` ist Schlüssel; ein Teil mit eigener
  Analyse oder in einer anderen Analyse wird mit 409 `part_has_analysis` abgelehnt, statt still
  umgehängt zu werden.
- **D3 Rechte je Teil.** Upload-Recht (Rolle oder Video-Dienst) wird an jedem Teilvideo geprüft;
  Sichtbarkeit und Löschen an dem Video der Route (alle Teile gehören zum selben Team).
- **D4 Länge je Teil.** Die Archivprüfung vergleicht die Länge des ersten Teils mit dem Video der
  Route, der Handler die übrigen mit ihren Videos (`partLengthOK`, ±2 s wie bisher).
- **D5 Ersetzen.** Ein neuer Upload ersetzt die Teileliste in einer Transaktion; eine Analyse
  aus einem Video löst die Teile.
- **D6 Lebensdauer.** `ON DELETE CASCADE`: das erste Video gelöscht → Analyse und Teile weg; ein
  Teilvideo gelöscht → nur sein Verweis weg.

## Risks / Trade-offs

- Ein gelöschtes Teilvideo hinterlässt eine Analyse, deren Zeitachse länger ist als die übrigen
  Videos. SpielWERK prüft beim Laden die Teile gegen die lokalen Videos und meldet die
  Abweichung.
