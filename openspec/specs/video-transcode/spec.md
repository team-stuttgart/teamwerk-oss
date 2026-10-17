# video-transcode Specification

## Purpose
TBD - created by archiving change spielvideo-ablage. Update Purpose after archive.

## Requirements

### Requirement: Serielle Transcode-Verarbeitung

Der Server SHALL genau eine Worker-Goroutine betreiben, die Videos mit `status='queued'` in FIFO-Reihenfolge nacheinander transcodiert. Parallele FFmpeg-Aufrufe MUST NOT vorkommen.

#### Scenario: Zwei Videos in Queue
- **WHEN** zwei Videos gleichzeitig `status='queued'` haben
- **THEN** wird das ältere zuerst auf `status='processing'` gesetzt, vollständig verarbeitet und erst danach das jüngere gestartet

#### Scenario: Crash-Recovery
- **WHEN** der Server beim Start ein Video mit `status='processing'` vorfindet
- **THEN** wird der Status auf `queued` zurückgesetzt, bevor der Worker startet

### Requirement: Pre-Transcode-Disk-Check

Der Worker SHALL vor jedem FFmpeg-Aufruf prüfen, dass im Storage-Verzeichnis mindestens das 1,5-Fache der geschätzten Output-Größe frei ist. Bei Unterschreitung MUST der Status auf `queued` bleiben und der Worker für eine Stunde schlafen.

#### Scenario: Speicher reicht nicht
- **WHEN** der Pre-Transcode-Check fehlschlägt
- **THEN** bleibt `status='queued'`, der FFmpeg-Aufruf unterbleibt, und der Worker schläft 1 h vor dem nächsten Versuch

### Requirement: HLS-Transcode-Format

FFmpeg MUST mit `nice -n 19` aufgerufen werden. Die eingehende Datei ist bereits vom Offline-Encoding-Tool normalisiert (H.264 oder HEVC, `yuv420p`, AAC) — der Server MUST daher KEINEN erneuten Encode durchführen, sondern die Datei per Stream-Copy (`-c:v copy -c:a copy`) in **eine** HLS-Rendition umpacken, deren Verzeichnisname aus der tatsächlichen Videohöhe stammt (z. B. `720p`, `1080p`). H.264 MUST als MPEG-TS-Segmente (`seg_NNN.ts`), HEVC als fMP4 (`init.mp4`, `seg_NNN.m4s`, `-tag:v hvc1`) geschrieben werden. Die Master-Playlist MUST genau eine `#EXT-X-STREAM-INF`-Zeile (`{höhe}p/index.m3u8`) enthalten, bei fMP4 mit `#EXT-X-VERSION:7`. Segmentlänge MUST 4 Sekunden betragen. Rendition und Format MUST der Datei folgen, nicht der Server-Konfiguration.

#### Scenario: Output-Struktur nach erfolgreichem Transcode
- **WHEN** eine bereits normalisierte Videodatei erfolgreich umgepackt wurde
- **THEN** existieren `processed/{id}/master.m3u8` und `processed/{id}/{höhe}p/index.m3u8`; bei HEVC (1080p) zusätzlich `init.mp4` und `seg_NNN.m4s`, bei H.264 (720p) `.ts`-Segmente; ein Verzeichnis `360p/` existiert NICHT

#### Scenario: Master-Playlist verweist auf beide Renditions
- **WHEN** die Master-Playlist gelesen wird (Szenarioname historisch: es gibt genau eine Rendition)
- **THEN** enthält sie genau einen `#EXT-X-STREAM-INF`-Eintrag, z. B. `1080p/index.m3u8` für HEVC bzw. `720p/index.m3u8` für H.264

#### Scenario: Kein Re-Encode findet statt
- **WHEN** der Worker eine Rendition erzeugt
- **THEN** enthält der ffmpeg-Aufruf `-c:v copy` und `-c:a copy`, weder `libx264` noch `libx265`

### Requirement: Eingangsformat-Validierung vor dem Remux

Bevor der Worker eine eingehende Datei umpackt, MUST er per `ffprobe` (ohne Decode) prüfen, dass der erste Video-Stream den Codec H.264 oder HEVC und das Pixelformat `yuv420p` verwendet. Erfüllt die Datei das nicht, MUST der Worker den Remux unterlassen und das Video mit `status='failed'` und `failure_reason='unsupported_input_format'` markieren. Die Rohdatei MUST für 7 Tage zur Analyse erhalten bleiben.

#### Scenario: Eingehende Datei entspricht dem erwarteten Format
- **WHEN** eine Datei mit H.264- oder HEVC-Videostream in `yuv420p` zum Remux ansteht
- **THEN** wird der Remux durchgeführt

#### Scenario: Eingehende Datei entspricht nicht dem erwarteten Format
- **WHEN** eine Datei mit 10-bit-Material (`yuv420p10le`) oder einem anderen Codec (z. B. VP9, weil sie nicht über das Tool erzeugt wurde) zum Remux ansteht
- **THEN** wird `status='failed'` mit `failure_reason='unsupported_input_format'` gesetzt, kein ffmpeg-Remux erfolgt, und die Rohdatei bleibt 7 Tage erhalten

### Requirement: Erfolgs- und Fehlerpfad

Bei erfolgreichem Transcode SHALL der Worker `status='ready'` und `ready_at=now()` setzen, die raw-Datei löschen und `video-ready` broadcasten. Bei Fehler MUST `status='failed'` und `failure_reason` gesetzt werden; die raw-Datei MUST für 7 Tage zur Fehleranalyse erhalten bleiben.

#### Scenario: Erfolgreicher Transcode
- **WHEN** FFmpeg ohne Fehler beendet wird und die Master-Playlist existiert
- **THEN** ist `status='ready'`, `ready_at` gesetzt, `raw/{id}.mp4` nicht mehr vorhanden, und `video-ready` wurde broadcastet

#### Scenario: Fehlgeschlagener Transcode
- **WHEN** FFmpeg mit einem Fehlercode beendet wird
- **THEN** ist `status='failed'` mit aussagekräftigem `failure_reason`, raw-Datei bleibt erhalten

### Requirement: Push-Notification bei Fertigstellung

Bei `status='ready'` SHALL der Worker — nicht-blockierend in einer Goroutine — Push-Notifications an folgende Empfänger senden: Hochladenden (`created_by`), alle aktiven Spieler des Teams (`team_memberships`), alle Eltern dieser Spieler (`family_links`), alle Trainer des Teams (`team_trainers`) sowie die **Mitglieder des erweiterten Kaders des Teams und deren Elternteile**. Inhalt: Titel `"Neues Video: {team_name}"`, Body `"{title}"`, Ziel-URL `/videos/{id}`.

Der Empfängerkreis SHALL deckungsgleich mit der Sicht-Berechtigung aus `video-management` sein: es SHALL niemand über ein Video benachrichtigt werden, das er anschließend nicht öffnen kann.

#### Scenario: Empfängerkreis
- **WHEN** ein Video für Team `U17` fertig wird
- **THEN** erhalten Hochladender, alle aktiven U17-Spieler, deren Eltern und alle U17-Trainer eine Push-Notification

#### Scenario: Erweiterter Kader im Empfängerkreis
- **WHEN** ein Video für Team `U17` fertig wird und ein Mitglied steht nur im erweiterten Kader dieser Mannschaft
- **THEN** erhalten dieses Mitglied und seine über `family_links` verknüpften Elternteile dieselbe Push-Notification

#### Scenario: Push schlägt einzeln fehl
- **WHEN** Push-Versand an einen Empfänger fehlschlägt
- **THEN** wird der Transcode-Erfolg nicht rückgängig gemacht, der Fehler wird geloggt
