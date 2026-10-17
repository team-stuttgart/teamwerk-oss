# video-tv-streaming Specification

## Purpose
HLS-Ausspielung von Spielvideos auf TV-Geräte: CODECS-Signalisierung für AirPlay/tvOS, dauerabhängige Stream-Token-TTL, CORS für Chromecast-Receiver, Chromecast-Sender und `x-webkit-airplay`-Attribut im Frontend sowie ein idempotenter Backfill für Bestandsvideos.

## Requirements

### Requirement: HLS-Master-Manifest mit CODECS-Signalisierung

Das Master-Manifest SHALL ein `CODECS`-Attribut tragen, das aus dem erzeugten Material per ffprobe abgeleitet ist: `avc1.PPCCLL,mp4a.40.X` für H.264, `hvc1.1.6.L<level>.B0,mp4a.40.X` für HEVC Main. Bei fMP4 MUST das Material über die Rendition-Playlist (Init-Segment plus erstes Segment) geprobt werden, weil das Init-Segment allein kein AAC-Profil liefert. `#EXT-X-INDEPENDENT-SEGMENTS` MUST gesetzt sein.

#### Scenario: Neu-Transcode schreibt CODECS
- **WHEN** ein Video erfolgreich transcodiert wurde
- **THEN** ist `videos.codecs` gesetzt (`avc1.PPCCLL,mp4a.40.X` für H.264, z. B. `hvc1.1.6.L123.B0,mp4a.40.2` für HEVC Level 4.1) und `processed/{id}/master.m3u8` enthält CODECS und `#EXT-X-INDEPENDENT-SEGMENTS`

#### Scenario: AirPlay auf AppleTV
- **WHEN** ein Nutzer über iPhone Safari ein Video per AirPlay auf einen AppleTV wirft
- **THEN** startet die Video-Wiedergabe (nicht nur Audio) — verifiziert durch Rauchtest, nicht durch Unit-Test

### Requirement: Nur eine 720p-Rendition

Der Server MUST pro Video genau **eine** Rendition erzeugen (kein ABR-Fallback). Ihre Höhe folgt dem Eingang (720p für H.264 im Rückfallprofil, 1080p für H.265; kleineres Material behält seine Höhe).

#### Scenario: Neu-Transcode erzeugt nur 720p
- **WHEN** ein Video transcodiert wurde
- **THEN** enthält `processed/{id}/` genau ein Rendition-Verzeichnis (z. B. `1080p/` bzw. `720p/`), `360p/` existiert NICHT, und das Master-Manifest hat genau eine `#EXT-X-STREAM-INF`-Zeile

### Requirement: pix_fmt yuv420p explizit

ffmpeg MUST beim Transcode `-pix_fmt yuv420p` als expliziten Ausgabe-Pixelformat-Parameter erhalten (vor `-c:v libx264`), damit 10-bit-Quellen (moderne iPhone-Aufnahmen) auf 8-bit umkodiert werden und tvOS/AppleTV sie dekodieren können.

#### Scenario: ffmpeg-Args enthalten pix_fmt
- **WHEN** der Transcode-Worker ffmpeg für eine Rendition aufruft
- **THEN** enthält die Arg-Liste die aufeinanderfolgenden Werte `"-pix_fmt", "yuv420p"` vor `"-c:v", "libx264"`

### Requirement: Dauerabhängige Stream-Token-TTL

`GET /api/videos/{id}/play` MUST einen Stream-Token mit einer TTL ausstellen, die sich an der Video-Dauer bemisst:

- Wenn `videos.duration_sec` bekannt und > 0: `TTL = clamp(duration_sec + 1800, 3600, 14400)` Sekunden (also mindestens 1 h, höchstens 4 h).
- Wenn `duration_sec` NULL oder 0: `TTL = 3600` Sekunden (Legacy-Verhalten).

#### Scenario: Kurzvideo bekommt 1h-Token
- **WHEN** ein Nutzer `GET /api/videos/{id}/play` für ein Video mit `duration_sec = 1200` aufruft
- **THEN** liegt `exp - now` im Bereich `[3599, 3601]` Sekunden

#### Scenario: Mittleres Video bekommt Dauer + 30min
- **WHEN** ein Nutzer `GET /api/videos/{id}/play` für ein Video mit `duration_sec = 5400` (90 min) aufruft
- **THEN** liegt `exp - now` im Bereich `[7199, 7201]` Sekunden

#### Scenario: Sehr langes Video wird auf 4h gedeckelt
- **WHEN** ein Nutzer `GET /api/videos/{id}/play` für ein Video mit `duration_sec = 100000` aufruft
- **THEN** liegt `exp - now` im Bereich `[14399, 14401]` Sekunden

#### Scenario: Video ohne Dauer bekommt Legacy-1h
- **WHEN** ein Nutzer `GET /api/videos/{id}/play` für ein Video mit `duration_sec IS NULL` aufruft
- **THEN** liegt `exp - now` im Bereich `[3599, 3601]` Sekunden

### Requirement: CORS für HLS-Routen (Chromecast-Kompatibilität)

`GET /api/videos/{id}/hls/master.m3u8` und `GET /api/videos/{id}/hls/{rendition}/{segment}` MUST den Response-Header `Access-Control-Allow-Origin: *` setzen. Ein `OPTIONS`-Preflight auf denselben Pfaden MUST mit HTTP 204 und den gleichen Headern beantwortet werden. Die Authentifizierung bleibt ausschließlich der `?st=`-Token; es werden KEINE Credentials/Cookies gesendet oder akzeptiert.

#### Scenario: Master-Playlist trägt CORS-Header
- **WHEN** ein Chromecast-Receiver `GET /api/videos/{id}/hls/master.m3u8?st=<gültig>` aufruft
- **THEN** enthält der Response den Header `Access-Control-Allow-Origin: *`

#### Scenario: CORS-Preflight liefert 204
- **WHEN** ein Chromecast-Receiver `OPTIONS /api/videos/{id}/hls/master.m3u8` sendet
- **THEN** antwortet der Server mit HTTP 204 und `Access-Control-Allow-Origin: *`, `Access-Control-Allow-Methods: GET`

#### Scenario: Fehlender Token bleibt 403
- **WHEN** ein Aufruf `GET /api/videos/{id}/hls/master.m3u8` ohne `?st=` erfolgt
- **THEN** antwortet der Server mit HTTP 403 (CORS-Header ändern nichts am Auth-Verhalten)

### Requirement: Backfill der Bestandsvideos beim Scheduler-Start

Beim Start des `scheduler:run`-Prozesses MUST einmalig ein idempotenter Backfill-Lauf für alle Videos mit `status='ready' AND codecs IS NULL` ausgeführt werden: Codec-Strings via `ffprobe` auf `720p/seg_001.ts` ermitteln (Fallback `360p/seg_001.ts`), in DB schreiben, `master.m3u8` mit CODECS und ohne 360p-Referenz neu schreiben, und ein vorhandenes `360p/`-Verzeichnis löschen. Einzelne fehlgeschlagene Videos MUST geloggt und übersprungen werden — der Gesamtlauf MUST NOT abbrechen.

#### Scenario: Erster Lauf migriert Alt-Videos
- **WHEN** ein Video mit `status='ready', codecs IS NULL` existiert und `processed/{id}/720p/seg_001.ts` vorhanden ist
- **THEN** ist nach dem Backfill `videos.codecs` gesetzt, `master.m3u8` enthält CODECS + INDEPENDENT-SEGMENTS und referenziert nur `720p/index.m3u8`, und `processed/{id}/360p/` existiert nicht mehr

#### Scenario: Zweiter Lauf ist No-Op
- **WHEN** derselbe Backfill zum zweiten Mal ausgeführt wird
- **THEN** werden keine Videos in der Ergebnis-Query zurückgeliefert und keine Datei-Änderungen vorgenommen

#### Scenario: Fehlgeschlagenes Video blockiert nicht
- **WHEN** eines der zu migrierenden Videos keine `seg_001.ts` mehr besitzt
- **THEN** wird der Fehler geloggt und andere Videos werden trotzdem erfolgreich migriert

### Requirement: Frontend AirPlay-Attribut

Das `<video>`-Element in `VideoDetailPage` MUST das Attribut `x-webkit-airplay="allow"` tragen, um AirPlay auf Safari explizit zu erlauben (belt-and-suspenders gegen künftige Safari-Default-Verschärfungen).

#### Scenario: Rendered Video hat AirPlay-Attribut
- **WHEN** `VideoDetailPage` gerendert wird
- **THEN** trägt das `<video>`-Element das Attribut `x-webkit-airplay="allow"`

### Requirement: Chromecast-Sender im Frontend

`VideoDetailPage` MUST eine Cast-Schaltfläche rendern, sobald die Google-Cast-Framework-API im Browser verfügbar ist. Das Cast-SDK (`https://www.gstatic.com/cv/js/sender/v1/cast_sender.js?loadCastFramework=1`) MUST erst nach dem ersten Klick auf die Schaltfläche geladen werden (kein passives Google-Ping beim Seitenaufruf). Der Script-Tag MUST `crossorigin="anonymous"` tragen; ein `integrity=`-Attribut MUST NICHT gesetzt werden, da Google das Script serverseitig ohne stabile Hashes versioniert. Eine Cast-Session MUST dem Default-Media-Receiver die Master-URL mit `application/vnd.apple.mpegurl` und Stream-Type `BUFFERED` übergeben.

#### Scenario: Cast-Button erscheint mit verfügbarer API
- **WHEN** `VideoDetailPage` rendert und `window.chrome.cast` verfügbar ist
- **THEN** ist der Cast-Button sichtbar

#### Scenario: Cast-Button erscheint nicht ohne API
- **WHEN** `VideoDetailPage` rendert und `window.chrome.cast` NICHT verfügbar ist (z. B. Safari, Firefox)
- **THEN** ist der Cast-Button nicht sichtbar

#### Scenario: Cast-Session lädt HLS-Media
- **WHEN** der User auf den Cast-Button klickt und einen Receiver auswählt
- **THEN** wird `loadCastSDK()` einmalig ausgeführt, `chrome.cast.media.MediaInfo` mit `masterURL` (inkl. `?st=`-Token) und `application/vnd.apple.mpegurl` erzeugt und via `loadRequest` an den Default-Receiver übergeben

### Requirement: Bevorzugung nativer HLS-Wiedergabe für AirPlay-Kompatibilität

`VideoDetailPage` MUST beim Initialisieren der Wiedergabe zuerst `video.canPlayType('application/vnd.apple.mpegurl')` prüfen. Liefert dies eine nicht-leere Zeichenkette (native HLS-Unterstützung, insbesondere Safari/WebKit auf macOS und iOS), MUST die Komponente `video.src` direkt auf die Master-URL setzen und darf `hls.js` NICHT initialisieren. Nur wenn `canPlayType` eine leere Zeichenkette liefert, MUST die Komponente auf `Hls.isSupported()` und die hls.js/MediaSource-basierte Wiedergabe zurückfallen. Diese Reihenfolge ist notwendig, weil `Hls.isSupported()` auf Safari/WebKit ebenfalls `true` liefert (MediaSource Extensions sind vorhanden), eine über MediaSource gepufferte Wiedergabe aber nicht als vollständige Session an ein AirPlay-Ziel übergeben werden kann — dort routet in der Praxis nur der Audio-Pfad.

#### Scenario: Safari/WebKit nutzt native Wiedergabe
- **WHEN** `VideoDetailPage` in einem Browser mit nativer HLS-Unterstützung gerendert wird (`canPlayType` liefert `"probably"` oder `"maybe"`)
- **THEN** wird `video.src` direkt auf die Master-URL gesetzt und `hls.js` wird nicht instanziert

#### Scenario: AirPlay überträgt Bild und Ton
- **WHEN** ein Nutzer auf Safari/iOS mit aktiver nativer Wiedergabe ein Video per AirPlay an ein Apple TV überträgt
- **THEN** werden sowohl Bild als auch Ton auf dem Apple TV wiedergegeben (Rauchtest, siehe bestehendes Szenario „AirPlay auf AppleTV" unter „HLS-Master-Manifest mit CODECS-Signalisierung" — dieses Szenario gilt nach diesem Fix erstmals als tatsächlich erfüllt)

#### Scenario: Browser ohne native HLS-Unterstützung nutzen weiterhin hls.js
- **WHEN** `VideoDetailPage` in einem Browser ohne native HLS-Unterstützung gerendert wird (`canPlayType` liefert `""`)
- **THEN** wird `hls.js` wie bisher initialisiert und die Wiedergabe läuft MediaSource-basiert

### Requirement: Auslieferung von fMP4-Segmenten mit Token

Die HLS-Auslieferung SHALL zusätzlich zu `.ts`-Segmenten das Init-Segment `init.mp4` und `seg_NNN.m4s` ausliefern, jeweils nur mit gültigem Stream-Token. Beim Ausliefern der Rendition-Playlist MUST der Token an Segment-Referenzen **und** an die `#EXT-X-MAP`-URI angehängt werden.

#### Scenario: Init-Segment mit Token
- **WHEN** `init.mp4` mit gültigem `?st=`-Token angefragt wird
- **THEN** antwortet der Server mit 200 und `Content-Type: video/mp4`

#### Scenario: Init-Segment ohne Token
- **WHEN** `init.mp4` ohne Token angefragt wird
- **THEN** antwortet der Server mit 403

### Requirement: Download bei fMP4

Der Download SHALL fMP4-Videos über die Rendition-Playlist zu einer MP4-Datei muxen (mit `hvc1`-Tag) und die Rendition anhand der vorhandenen Verzeichnisse bestimmen statt fest `720p` anzunehmen.

#### Scenario: HEVC-Download
- **WHEN** ein HEVC-Video heruntergeladen wird
- **THEN** ist die Datei eine abspielbare MP4 mit Codec `hevc` und Tag `hvc1`
