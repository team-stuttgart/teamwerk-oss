# Design — SpielWERK-Analysen am Video und SpielWERK-Verteilung

## Ausgangslage

SpielWERK importiert ein Spiel aus TeamWERK (`match.json` merkt sich `source.teamwerk.game_id`),
lädt das Video über `GET /api/videos/{id}/download` oder streamt es über HLS und analysiert es
lokal. Ein Spielordner enthält danach rund 25 Dateien. Für die Anzeige braucht der Viewer:

| Datei | Inhalt | roh | gzip |
|---|---|---|---|
| `tracks.csv` | Spielerwege: Bild, Weg-ID, Feldposition, Rolle, Rückennummer | 80 MB | 20 MB |
| `poses.csv` | Körperhaltung je Spieler (Wurfbild) | 7,6 MB | 2,8 MB |
| `ball.csv` | Ballposition je Bild | 3,0 MB | 0,7 MB |
| `scenes.json`, `phases.json`, `stats/*.csv`, `teams.json`, `calibration.json`, `run.json`, `scoreboard.json`, `annotations.json`, `scene_edits.json` | Szenen, Phasen, Statistik, Teams/Farben, Feldkalibrierung, Laufinfo, Spielstand, Korrekturen | < 2 MB | < 0,5 MB |

Nicht nötig für die Anzeige und nicht hochgeladen: das Video selbst (liegt in TeamWERK), Zwischenstände
der Analyse (Erkennungen, Embeddings, `jerseys.json` mit Ziffernlesungen), Bildausschnitte.

## Entscheidung 1: Am Video, nicht am Spiel

Die Analyse rechnet auf der Zeitachse **eines** Videos (Bildnummern, Videosekunden). Ein Spiel
kann mehrere Videos haben (zwei Halbzeiten, zweite Kamera). Deshalb gehört die Analyse an
`videos.id`, nicht an `games.id`. Daraus folgt direkt:

- Sichtbarkeit = `CanViewVideo` am selben Objekt. Keine vierte Stelle der Video-Sichtbarkeit
  (Gotcha „Video-Sichtbarkeit steht an drei Stellen“): die Analyse-Routen laden das Video und
  rufen `CanViewVideo`; die Liste liefert das Flag über einen `LEFT JOIN` innerhalb des
  vorhandenen `visibilityFilter`.
- Lebensdauer: `video_analyses.video_id … REFERENCES videos(id) ON DELETE CASCADE`; der
  Video-Lösch-Handler entfernt zusätzlich die Datei (best effort, wie Rohdatei und HLS).
- Eine Analyse je Video (`video_id` ist Primärschlüssel). Neu hochladen ersetzt.

## Entscheidung 2: Ein ZIP-Archiv mit Namensliste

Ein einziges Archiv statt einzelner Datei-Uploads: ein atomarer Austausch, ein Download, eine
Größenprüfung. ZIP statt tar.gz, weil Go (`archive/zip`) und Rust (`zip`-Crate) es ohne
weitere Abhängigkeit lesen und Einträge einzeln komprimiert sind (Deflate, ~4:1 bei CSV).

Geprüft wird beim Hochladen (`internal/videos/analysis_archive.go`):

1. Body höchstens 100 MB (`http.MaxBytesReader`), sonst 413.
2. ZIP-Signatur am Inhalt (`PK\x03\x04`), Zentralverzeichnis lesbar, sonst 400 `invalid_archive`.
3. Jeder Eintrag steht in der festen Namensliste: `manifest.json`, `match.json`, `run.json`,
   `calibration.json`, `keyframes.json`, `annotations.json`, `teams.json`, `teams_colors.json`,
   `tracks.csv`, `poses.csv`, `ball.csv`, `ball_sam3.csv`, `flights.json`, `scoreboard.csv`,
   `scoreboard.json`, `goals.json`, `phases.json`, `scenes.json`, `scene_edits.json`,
   `number_edits.json` und `stats/<name>.csv` mit `[a-z_]+`. Keine Verzeichnisse, kein `..`, kein
   absoluter Pfad, keine Symlinks. Nicht darin: `events.csv` (enthält Namen aus dem Spielbericht,
   SpielWERK baut die Datei beim Import neu) und `stats/*.png` (rechnet der Viewer neu).
4. Summe der entpackten Größen (aus dem Zentralverzeichnis **und** beim Lesen gezählt, gegen
   Zip-Bomben) höchstens 400 MB.
5. `manifest.json` ist Pflicht: `{format_version, spielwerk_version, created_at, video_frames,
   fps}`. `video_frames`/`fps` dürfen von `duration_sec` des Videos höchstens 2 s abweichen,
   sonst 400 `video_mismatch`: verhindert, dass eine Analyse am falschen Video landet.

Der Server entpackt nicht dauerhaft; er speichert das geprüfte Archiv unverändert unter
`VIDEO_ANALYSIS_DIR/<video_id>.zip` (erst `.<id>.zip.part`, dann `rename`, damit ein Abbruch nie
eine halbe Datei hinterlässt). Ausgeliefert wird per `http.ServeContent` mit
`Content-Type: application/zip`, `Content-Disposition: attachment` und `nosniff`.

**Hochladen nur für Videos mit Status `ready`** (sonst 409): erst dann ist die Zeitachse fest.

## Entscheidung 3: Keine Namen im Archiv

`match.json` enthält lokal die Aufstellung mit Namen (aus dem BWHV-Spielbericht oder dem Kader).
SpielWERK reduziert sie vor dem Hochladen auf Seite, Rückennummer und Torwart-Kennzeichen und
lässt Namen weg; der Viewer holt Namen beim Laden wieder aus TeamWERK (Spielbericht/Kader, mit
den Rechten des Ladenden). Der Server prüft das zusätzlich: ein `match.json` mit Feldern `name`,
`first_name`, `last_name` oder `member_id` in der Aufstellung wird mit 400 `names_not_allowed`
abgelehnt. So liegen auf dem Server nur Positionen und Nummern; die Verbindung zur Person
entsteht nur bei jemandem, der den Kader ohnehin sehen darf.

## Entscheidung 4: Rechte

| Aktion | Wer | Prüfung |
|---|---|---|
| Metadaten, Archiv laden | wer das Video sehen darf | `CanViewVideo` (fremd → 404) |
| Hochladen/Ersetzen | wer für das Video hochladen darf | `CanUploadToTeam(video.TeamID)` oder `CanUploadForGameViaDuty(video.GameID)` |
| Löschen | Videoverwalter des Teams oder wer hochgeladen hat | `CanManageTeamVideos` oder `uploaded_by = claims.UserID` |

Alle Routen im Authenticated-Tier; die Prüfung erfolgt am Objekt. Kein neuer Rechte-Block: die
Analyse ist Teil des Videos (Block `videos`), wie Download und Stream.

SpielWERK ist ein Desktop-Client mit Bearer-Token; die Datei-Route braucht deshalb **keinen**
`?dt=`-Token. Ein Download im Browser ist nicht vorgesehen (Entscheidung 6).

## Entscheidung 5: Schema

```sql
CREATE TABLE video_analyses (
    video_id          INTEGER PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
    size_bytes        INTEGER NOT NULL,
    unpacked_bytes    INTEGER NOT NULL,
    format_version    INTEGER NOT NULL,
    spielwerk_version TEXT NOT NULL,
    sha256            TEXT NOT NULL,
    uploaded_by       INTEGER REFERENCES users(id) ON DELETE SET NULL,
    uploaded_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

`sha256` erlaubt SpielWERK, ein unverändertes Archiv nicht erneut zu laden. Die Liste
`GET /api/videos` und das Detail bekommen `analysis_at` (nullable). Broadcast `video-updated`
bei Hochladen und Löschen, damit Liste und Detail das Flag nachziehen.

## Entscheidung 6: Kein Analyse-Viewer im Browser

Der Viewer (Spielfeld mit Wegen, Szenenleiste, Wurfbild, Angriffsmatrix) ist eine native App in
Rust. Ihn im Browser nachzubauen wäre ein eigenes Projekt. TeamWERK zeigt deshalb nur „Analyse
vorhanden (Datum)“ und den Hinweis „in SpielWERK öffnen“. Ein späterer Web-Viewer kann auf
dieselbe Route aufsetzen.

## Entscheidung 7: SpielWERK-Verteilung wie der Encoder

- `SPIELWERK_DIR` (Default `./storage/spielwerk`, Prod `/var/lib/teamwerk/spielwerk`) mit den
  Assets **eines** Releases plus `VERSION`; atomarer Tausch über `<dir>.new` + `mv`.
- Whitelist `^spielwerk-[a-z0-9.-]+-macos-arm64\.(dmg|zip)$`.
- Download-Token mit eigenem Zweck `sw.<name>.<uid>.<exp>` (neben `dl.` für den Encoder und dem
  Stream-Token): ein Encoder-Link öffnet SpielWERK nicht und umgekehrt. TTL 2 h wie beim Encoder,
  Range-fähig.
- **Die Modelle liegen nicht auf dem TeamWERK-Server.** Die App ist ohne Modelle rund 60 MB groß;
  die Erkennungsmodelle und SAM 3.1 (zusammen 3,4 GB) lädt SpielWERK beim ersten Start selbst aus
  ihren öffentlichen Quellen (`hb setup`). Bei SAM 3.1 stimmt dabei der Nutzer der SAM License zu.
  Würde der Verein die Gewichte selbst weitergeben, wäre er der Verteiler.
- Liste im Authenticated-Tier für **alle** Angemeldeten, wie beim Encoder. Ohne Web-Viewer ist
  die App der einzige Weg, eine Analyse anzusehen, und ansehen dürfen sie auch Spieler und Eltern.
  Was jemand sieht, entscheidet der Server an der Analyse-Route (`CanViewVideo`), nicht der
  Download.
- Quelle ist das öffentliche Repository `spielwerk-oss` (GitHub-Releases, Asset
  `spielwerk-<version>-macos-arm64.zip`). `deploy/publish-spielwerk.sh` lädt per
  `gh release download -R <repo>` (bzw. `curl` ohne Token) und tauscht atomar. Kein Release-Job
  in TeamWERK: die Releases entstehen in einem anderen Repository; `make publish-spielwerk`
  läuft beim Maintainer. Das Repository ist über `SPIELWERK_REPO` konfigurierbar
  (Open-Source-Portabilität).
- nginx: `location` für `^/api/spielwerk/downloads/file/` wie beim Encoder
  (`proxy_buffering off`, `proxy_read_timeout 300s`) und für `PUT /api/videos/<id>/analysis`
  `client_max_body_size 110m`.
- `SPIELWERK_DIR` nicht ins Backup (reproduzierbar). `VIDEO_ANALYSIS_DIR` wird gesichert wie die
  Videos (`make backup-videos`), nicht im täglichen Server-Backup: 14 Tage Retention mal
  mehrere GB je Saison sprengten die Platte des VPS.

## Abgrenzung

- Kein Push beim Hochladen einer Analyse.
- Keine Versionierung: neu hochladen ersetzt.
- Keine Signierung/Notarisierung der App (wie beim Encoder: Rechtsklick → Öffnen).
- Keine Windows-/Linux-Builds.

## Risiken

- **Speicher:** 25 MB je Spiel, bei 3 Mannschaften × 20 Spielen 1,5 GB je Saison. Tragbar; die
  Analyse geht mit dem Video.
- **Falsches Video:** abgefangen durch den Längenabgleich im Manifest.
- **Ältere SpielWERK-Formate:** `format_version` im Manifest; der Server nimmt Version 1 an,
  höhere lehnt er mit 400 `unsupported_format` ab, bis die Namensliste nachgezogen ist.
