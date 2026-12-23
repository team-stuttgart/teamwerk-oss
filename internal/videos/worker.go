package videos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/background"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
)

// rendition beschreibt die erzeugte HLS-Variante. Der Verzeichnisname (z. B.
// 720p, 1080p) und das Segment-/Manifest-Schema MÜSSEN kompatibel zur
// Streaming-Schicht bleiben (stream.go: renditionRe `^[0-9]{3,4}p$`, segmentRe,
// ServeMaster erwartet `{rendition}/index.m3u8`). Es gibt genau eine Rendition
// pro Video (kein ABR, bewusster Speicher-Trade-off, siehe video-tv-streaming);
// sie folgt dem, was das Tool geliefert hat — nicht der Server-Config —, damit
// ein Profilwechsel Bestand und laufende Uploads nicht bricht.
type rendition struct {
	name      string // Verzeichnisname, z.B. "1080p"
	height    int    // EXT-X-STREAM-INF RESOLUTION-Höhe
	bandwidth int    // EXT-X-STREAM-INF BANDWIDTH (bit/s, grobe Schätzung)
	width     int    // EXT-X-STREAM-INF RESOLUTION-Breite
	fmp4      bool   // true: fMP4-Segmente (HEVC), false: MPEG-TS (H.264)
}

// legacyRendition720 ist die Rendition aller Videos vor dem HEVC-Profil.
var legacyRendition720 = rendition{name: "720p", height: 720, bandwidth: 2_800_000, width: 1280}

// inputInfo ist das Ergebnis der ffprobe-Eingangsprüfung: Codec, Pixelformat
// und Abmessungen des ersten Video-Streams.
type inputInfo struct {
	Codec  string
	PixFmt string
	Width  int
	Height int
}

// supported: H.264 und HEVC, beide 8-bit 4:2:0. Alles andere ergäbe bei einem
// Stream-Copy eine falsch signalisierte HLS-Ausgabe (Ton ohne Bild).
func (in inputInfo) supported() bool {
	return (in.Codec == codecH264 || in.Codec == codecHEVC) && in.PixFmt == "yuv420p"
}

// renditionFor leitet die Rendition aus dem Eingang ab. HEVC braucht fMP4/CMAF
// (Apple akzeptiert HEVC in HLS nicht als MPEG-TS), H.264 bleibt bei TS, damit
// Bestandsvideos und der Rückfall-Pfad byte-identisch zu früher arbeiten.
func renditionFor(in inputInfo) rendition {
	h := in.Height
	if h <= 0 {
		h = 720
	}
	w := in.Width
	if w <= 0 {
		w = h * 16 / 9
	}
	bw := 0
	for _, p := range encodingProfiles {
		if p.Codec == in.Codec && p.Height == h {
			bw = p.Bandwidth()
		}
	}
	if bw == 0 { // keine Profil-Entsprechung (Fremd-/Altmaterial): grobe Schätzung
		bw = 2_800_000
		if h > 720 {
			bw = 5_000_000
		}
	}
	return rendition{
		name: strconv.Itoa(h) + "p", height: h, width: w, bandwidth: bw,
		fmp4: in.Codec == codecHEVC,
	}
}

// failureUnsupportedInput ist der failure_reason für Rohdateien, die weder
// H.264 noch HEVC in yuv420p sind — typischerweise nicht über das Offline-Encoding-Tool
// erzeugt. Ein Stream-Copy-Remux würde daraus eine kaputte bzw. falsch
// signalisierte HLS-Ausgabe machen (Symptom wie beim 10-bit-Bug: Ton ohne Bild).
const failureUnsupportedInput = "unsupported_input_format"

const (
	// defaultPollInterval ist der Idle-Schlaf, wenn keine Jobs anstehen (4.1).
	defaultPollInterval = 30 * time.Second
	// defaultDiskRetryInterval ist der Schlaf bei Disk-Mangel vor erneutem
	// Versuch — Video bleibt 'queued', wird NICHT 'failed' (4.3).
	defaultDiskRetryInterval = time.Hour
	// fallbackEstimateBytes wird als geschätzte Output-Größe genutzt, wenn
	// size_bytes unbekannt ist (NULL/0). Bewusst großzügig.
	fallbackEstimateBytes uint64 = 2 << 30 // 2 GiB
)

// transcodeFunc ist die injizierbare Naht (4.4/4.10): Produktion ruft echtes
// ffmpeg, Tests injizieren eine Fake, die nur HLS-Dummy-Dateien schreibt. Sie
// transcodiert rawPath in das ProcessedDir des Videos (HLS 720p + master) und
// liefert die zusammengesetzten CODECS-Attribute (`avc1.PPCCLL,mp4a.40.X`)
// zurück, damit der Worker sie in `videos.codecs` persistieren kann. Für
// AirPlay/tvOS ist die CODECS-Signalisierung im master.m3u8 pflicht — sonst
// kommt Ton ohne Bild.
type transcodeFunc func(ctx context.Context, rawPath, processedDir string, in inputInfo) (codecs string, err error)

// probeInputFunc ist die ffprobe-Naht für die Eingangsformat-Prüfung vor dem
// Remux: liefert Codec, Pixelformat und Abmessungen des ersten Video-Streams.
type probeInputFunc func(ctx context.Context, rawPath string) (inputInfo, error)

// Worker zieht serielle (eine Goroutine) Transcode-Jobs aus der DB.
type Worker struct {
	db  *sql.DB
	hub broadcaster
	cfg workerConfig

	// transcode ist die ffmpeg-Naht; in NewWorker auf realFFmpegTranscode gesetzt.
	transcode transcodeFunc
	// probeInput ist die ffprobe-Naht; in NewWorker auf probeInputFormat gesetzt.
	probeInput probeInputFunc

	// pollInterval / diskRetryInterval sind für Tests injizierbar.
	pollInterval      time.Duration
	diskRetryInterval time.Duration

	// now ist für Tests injizierbar (Default time.Now).
	now func() time.Time

	// sleep wartet auf d oder ctx-Ende; für Tests injizierbar.
	sleep func(ctx context.Context, d time.Duration)

	// goAsync startet die nachgelagerte Push (Default background.Go). Tests
	// warten darüber auf die Goroutine, bevor t.TempDir() aufräumt — sonst liest
	// sie noch aus der bereits gelöschten Test-DB und legt die Datei neu an.
	goAsync func(name string, fn func())
}

// broadcaster ist die kleine Teilmenge von *hub.EventHub, die der Worker nutzt —
// erleichtert Tests (Fake-Hub) ohne das ganze Hub-Paket nachzubauen.
type broadcaster interface {
	Broadcast(event string)
}

// workerConfig ist die Teilmenge der App-Config, die der Worker braucht.
type workerConfig interface {
	storageDir() string
	reservedBytes() uint64
	// notifySend leitet an die notify-Fassade weiter (Event-Log-Fan-out +
	// Push/Email je nach Präferenz). Ersetzt die früheren pushSend/emailSend-
	// Methoden — die Vorfilterung entfällt, notify.Send übernimmt sie.
	notifySend(userIDs []int, category, title, body, url string)
}

// NewWorker baut einen Produktions-Worker mit echtem ffmpeg und den Defaults für
// Poll-/Retry-Intervalle. h liefert DB, Hub und Config.
func NewWorker(h *Handler) *Worker {
	return &Worker{
		db:                h.db,
		hub:               h.hub,
		cfg:               handlerWorkerConfig{h},
		transcode:         realFFmpegTranscode,
		probeInput:        probeInputFormat,
		pollInterval:      defaultPollInterval,
		diskRetryInterval: defaultDiskRetryInterval,
		now:               time.Now,
		sleep:             ctxSleep,
		goAsync:           background.Go,
	}
}

// handlerWorkerConfig adaptiert den Handler/Config an workerConfig (Produktion).
type handlerWorkerConfig struct{ h *Handler }

func (c handlerWorkerConfig) storageDir() string    { return c.h.cfg.VideoStorageDir }
func (c handlerWorkerConfig) reservedBytes() uint64 { return c.h.cfg.VideoReservedBytes }
func (c handlerWorkerConfig) notifySend(userIDs []int, category, title, body, url string) {
	notify.Send(c.h.db, c.h.cfg, userIDs, category, title, body, url)
}

// ctxSleep schläft d lang oder kehrt früher zurück, wenn ctx endet.
func ctxSleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// Run startet die serielle Worker-Schleife (genau EINE Goroutine pro Prozess).
// Bei Start werden hängende 'processing'-Jobs auf 'queued' zurückgesetzt
// (Crash-Recovery, 4.2). Die Schleife endet, wenn ctx abgebrochen wird (4.9).
func (wk *Worker) Run(ctx context.Context) {
	wk.recoverStuck()
	slog.Info("video transcode worker started")
	for {
		if ctx.Err() != nil {
			slog.Info("video transcode worker stopped")
			return
		}
		id, ok, err := wk.pickNextQueued()
		if err != nil {
			slog.Error("video worker pickNextQueued failed", "error", err)
			wk.sleep(ctx, wk.pollInterval)
			continue
		}
		if !ok {
			wk.sleep(ctx, wk.pollInterval)
			continue
		}
		wk.process(ctx, id)
	}
}

// recoverStuck setzt beim Start hängende 'processing'-Jobs zurück auf 'queued'
// (4.2). Ein vorheriger Crash/Restart mitten im Transcode darf ein Video nicht
// dauerhaft blockieren.
func (wk *Worker) recoverStuck() {
	res, err := wk.db.Exec(`UPDATE videos SET status='queued' WHERE status='processing'`)
	if err != nil {
		slog.Error("video worker crash-recovery failed", "error", err)
		return
	}
	if n, _ := res.RowsAffected(); n > 0 {
		slog.Info("video worker recovered stuck jobs", "count", n)
	}
}

// pickNextQueued liefert die ID des ältesten wartenden Videos (4.1). ok=false,
// wenn keines wartet.
func (wk *Worker) pickNextQueued() (int, bool, error) {
	var id int
	err := wk.db.QueryRow(
		`SELECT id FROM videos WHERE status='queued' ORDER BY created_at LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// process verarbeitet genau ein Video: Disk-Check → Claim → Transcode →
// ready/failed. Bei Disk-Mangel bleibt das Video 'queued' und der Worker schläft
// (4.3); es wird NICHT 'failed'.
func (wk *Worker) process(ctx context.Context, id int) {
	root := wk.cfg.storageDir()

	// 4.3 Pre-Transcode-Disk-Check: free ≥ geschätzte Output-Größe × 1.5.
	needed := wk.estimateNeeded(id)
	if free, err := FreeBytes(root); err != nil {
		slog.Error("video worker disk check failed", "video_id", id, "error", err)
		wk.sleep(ctx, wk.diskRetryInterval)
		return
	} else if free < needed {
		slog.Warn("video worker: insufficient disk for transcode, staying queued",
			"video_id", id, "free", free, "needed", needed)
		wk.sleep(ctx, wk.diskRetryInterval)
		return
	}

	// 4.4 Claim: nur übernehmen, wenn noch 'queued' (Schutz gegen Doppel-Pick).
	res, err := wk.db.Exec(
		`UPDATE videos SET status='processing' WHERE id=? AND status='queued'`, id)
	if err != nil {
		slog.Error("video worker claim failed", "video_id", id, "error", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Schon von woanders übernommen oder Status geändert — nichts tun.
		return
	}

	rawPath := RawPath(root, id)
	processedDir := ProcessedDir(root, id)

	// Eingangsformat prüfen, bevor umgepackt wird: seit dem Wegfall des
	// Browser-Uploads garantiert nur noch das Tool das Format — der Server
	// vertraut dem nicht blind (Defense in Depth).
	in, err := wk.probeInput(ctx, rawPath)
	if err != nil {
		if ctx.Err() != nil {
			wk.requeue(id)
			return
		}
		wk.fail(id, "probe input format: "+err.Error())
		return
	}
	if !in.supported() {
		slog.Warn("video worker: unsupported input format",
			"video_id", id, "codec", in.Codec, "pix_fmt", in.PixFmt)
		wk.fail(id, failureUnsupportedInput)
		return
	}

	codecs, err := wk.transcode(ctx, rawPath, processedDir, in)
	if err != nil {
		// Abbruch durch Shutdown ist kein Failure: zurück auf 'queued', damit der
		// nächste Prozess-Start es erneut versucht.
		if ctx.Err() != nil {
			wk.requeue(id)
			return
		}
		wk.fail(id, err.Error())
		return
	}

	wk.succeed(id, codecs)
}

// requeue setzt ein wegen Shutdown abgebrochenes Video zurück auf 'queued'.
func (wk *Worker) requeue(id int) {
	_, _ = wk.db.Exec(`UPDATE videos SET status='queued' WHERE id=? AND status='processing'`, id)
}

// estimateNeeded schätzt den nötigen freien Platz für den Transcode (4.3):
// geschätzte Output-Größe × 1.5. Die Output-Größe wird grob aus size_bytes der
// Quelle abgeleitet (HLS H.264 ist meist kleiner, aber wir sind konservativ und
// rechnen mit der vollen Quellgröße als Output-Schätzung). Ist size_bytes
// unbekannt, gilt fallbackEstimateBytes.
func (wk *Worker) estimateNeeded(id int) uint64 {
	var sb sql.NullInt64
	_ = wk.db.QueryRow(`SELECT size_bytes FROM videos WHERE id=?`, id).Scan(&sb)
	est := fallbackEstimateBytes
	if sb.Valid && sb.Int64 > 0 {
		est = uint64(sb.Int64)
	}
	return est + est/2 // × 1.5
}

// succeed markiert ein Video als 'ready', löscht die Rohdatei, broadcastet
// "video-ready" und stößt die Push-Notification an (4.6/4.8). codecs (kann leer
// sein, wenn ffprobe scheiterte) wird in videos.codecs persistiert — nötig für
// die CODECS-Attribute im master.m3u8, ohne die AirPlay nur Ton, kein Bild liefert.
// disk_bytes (video-speicherplatz) wird hier EINMALIG aus der HLS-Ausgabe
// ermittelt statt bei jedem Read das Verzeichnis abzulaufen; schlägt die
// Messung fehl, bleibt die Spalte NULL (Anzeige fällt auf size_bytes zurück).
func (wk *Worker) succeed(id int, codecs string) {
	var diskBytes any
	if n, err := DirSize(ProcessedDir(wk.cfg.storageDir(), id)); err != nil {
		slog.Warn("video worker: could not measure processed dir size", "video_id", id, "error", err)
	} else {
		diskBytes = n
	}
	if _, err := wk.db.Exec(
		`UPDATE videos SET status='ready', ready_at=CURRENT_TIMESTAMP, failure_reason=NULL, codecs=?, disk_bytes=? WHERE id=?`,
		nullIfEmpty(codecs), diskBytes, id); err != nil {
		slog.Error("video worker mark ready failed", "video_id", id, "error", err)
		return
	}
	// 4.6 Rohdatei löschen — Original wird nach Transcode nicht behalten.
	if err := os.Remove(RawPath(wk.cfg.storageDir(), id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("video worker: could not delete raw file", "video_id", id, "error", err)
	}
	wk.hub.Broadcast("video-ready")
	wk.notifyReady(id)
	slog.Info("video transcoded", "video_id", id)
}

// fail markiert ein Video als 'failed' mit Begründung; die Rohdatei BLEIBT für
// Debug erhalten (Cleanup nach 7 Tagen via Scheduler, 4.7).
func (wk *Worker) fail(id int, reason string) {
	if _, err := wk.db.Exec(
		`UPDATE videos SET status='failed', failure_reason=? WHERE id=?`, reason, id); err != nil {
		slog.Error("video worker mark failed failed", "video_id", id, "error", err)
	}
	slog.Error("video transcode failed", "video_id", id, "reason", reason)
}

// notifyReady sammelt die Empfänger und schickt die Push nicht-blockierend (4.8):
// Hochladender + aktive Team-Spieler + deren Eltern + Team-Trainer.
func (wk *Worker) notifyReady(id int) {
	var title, teamName string
	if err := wk.db.QueryRow(
		`SELECT v.title, COALESCE(`+appdb.TeamDisplayName("t")+`, t.name) FROM videos v JOIN teams t ON t.id = v.team_id WHERE v.id=?`,
		id).Scan(&title, &teamName); err != nil {
		slog.Error("video worker: load push meta failed", "video_id", id, "error", err)
		return
	}
	allUids, err := wk.pushRecipients(id)
	if err != nil {
		slog.Error("video worker: collect push recipients failed", "video_id", id, "error", err)
		return
	}
	if len(allUids) == 0 {
		return
	}
	body := fmt.Sprintf("Neues Video: %s — %s", teamName, title)
	url := "/videos/" + strconv.Itoa(id)
	// Vorfilterung entfällt — notify.Send übernimmt Log-Fan-out sowie Push-/
	// Email-Präferenz (Kategorie "sonstiges").
	wk.goAsync("videos.notifyReady", func() {
		wk.cfg.notifySend(allUids, "sonstiges", "Neues Video", body, url)
	})
}

// pushRecipients liefert die distinkten User-IDs für die Ready-Push (4.8):
// Hochladender, aktive Spieler des Teams, deren Eltern, Team-Trainer sowie der
// erweiterte Kader und dessen Eltern. NULL user_ids (Spieler ohne Account)
// fallen via IS NOT NULL heraus.
//
// Der Kreis MUSS deckungsgleich mit userBelongsToTeam (access.go) bleiben:
// niemand darf über ein Video benachrichtigt werden, das er anschließend nicht
// öffnen kann. Deshalb auch hier `status <> 'ausgetreten'` für die Zweige des
// erweiterten Kaders (Begründung: Förderkinder, siehe access.go).
func (wk *Worker) pushRecipients(id int) ([]int, error) {
	rows, err := wk.db.Query(`
		SELECT u FROM (
			-- Hochladender
			SELECT v.created_by AS u FROM videos v WHERE v.id = ?1
			UNION
			-- aktive Spieler des Teams
			SELECT m.user_id AS u
			FROM videos v
			JOIN player_memberships pm ON pm.team_id = v.team_id AND pm.season_id = v.season_id
			JOIN members m ON m.id = pm.member_id AND m.status = 'aktiv'
			WHERE v.id = ?1 AND m.user_id IS NOT NULL
			UNION
			-- Eltern aktiver Spieler des Teams
			SELECT fl.parent_user_id AS u
			FROM videos v
			JOIN player_memberships pm ON pm.team_id = v.team_id AND pm.season_id = v.season_id
			JOIN members m ON m.id = pm.member_id AND m.status = 'aktiv'
			JOIN family_links fl ON fl.member_id = m.id
			WHERE v.id = ?1
			UNION
			-- Trainer des Teams
			SELECT m.user_id AS u
			FROM videos v
			JOIN `+appdb.StaffMembershipsOf(rights.Videos, rights.Write)+` tm ON tm.team_id = v.team_id AND tm.season_id = v.season_id
			JOIN members m ON m.id = tm.member_id
			WHERE v.id = ?1 AND m.user_id IS NOT NULL
			UNION
			-- erweiterter Kader des Teams
			SELECT m.user_id AS u
			FROM videos v
			JOIN kader k ON k.team_id = v.team_id AND k.season_id = v.season_id
			JOIN kader_extended_members kem ON kem.kader_id = k.id
			JOIN members m ON m.id = kem.member_id AND m.status <> 'ausgetreten'
			WHERE v.id = ?1 AND m.user_id IS NOT NULL
			UNION
			-- Eltern des erweiterten Kaders
			SELECT fl.parent_user_id AS u
			FROM videos v
			JOIN kader k ON k.team_id = v.team_id AND k.season_id = v.season_id
			JOIN kader_extended_members kem ON kem.kader_id = k.id
			JOIN members m ON m.id = kem.member_id AND m.status <> 'ausgetreten'
			JOIN family_links fl ON fl.member_id = m.id
			WHERE v.id = ?1
		) WHERE u IS NOT NULL`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var uids []int
	for rows.Next() {
		var uid int
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		uids = append(uids, uid)
	}
	return uids, rows.Err()
}

// realFFmpegTranscode ist die Produktions-Naht (4.4/4.5): packt die Rohdatei per
// `nice -n 19 ffmpeg` in ein HLS-Set um (Stream-Copy, kein Re-Encode — die Datei
// ist vom Offline-Encoding-Tool bereits H.264 oder HEVC, yuv420p, 4-s-Keyframes,
// AAC; der Worker hat Codec/Pixelformat vorher geprüft) und schreibt danach die
// master.m3u8. H.264 wird zu MPEG-TS-Segmenten, HEVC zu fMP4 (init.mp4 +
// seg_NNN.m4s). Danach probet die Funktion das erste Segment bzw. die Playlist per
// ffprobe und leitet den CODECS-String (`avc1.PPCCLL,mp4a.40.X` bzw.
// `hvc1.1.6.L123.B0,mp4a.40.X`) ab, den `writeMasterManifest` in die
// STREAM-INF-Zeile hängt — Pflicht für AirPlay/tvOS.
func realFFmpegTranscode(ctx context.Context, rawPath, processedDir string, in inputInfo) (string, error) {
	if err := os.MkdirAll(processedDir, 0o755); err != nil {
		return "", err
	}
	rd := renditionFor(in)
	dir := filepath.Join(processedDir, rd.name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := runFFmpegRendition(ctx, rawPath, dir, rd); err != nil {
		return "", fmt.Errorf("ffmpeg %s: %w", rd.name, err)
	}
	if rd.fmp4 {
		// Leere sdtp aus ffmpeg 5.1 → Apple-Geräte öffnen das Video nicht.
		if _, err := stripInitSdtp(filepath.Join(dir, initSegmentName)); err != nil {
			return "", fmt.Errorf("init segment %s: %w", rd.name, err)
		}
	}
	// CODECS aus dem tatsächlich produzierten Material ableiten — auf Annahmen
	// über die Quelle zu verlassen ist brüchig, weil `-c:a copy` je nach
	// Tool-Version/Quelle HE-AAC statt LC durchreicht. Ein falscher CODECS-String
	// hätte denselben Symptomkreis wie das ursprüngliche Bug (Ton ohne Bild).
	// Bei fMP4 trägt ein einzelnes .m4s keine Codec-Parameter, und das Init-
	// Segment allein liefert ffprobe zwar das Video-, aber kein AAC-Profil
	// („unknown“) — deshalb die Playlist selbst proben, die Init + erstes
	// Segment zusammenführt.
	probeFile := "seg_001.ts"
	if rd.fmp4 {
		probeFile = "index.m3u8"
	}
	codecs, err := probeSegmentCodecs(ctx, filepath.Join(dir, probeFile))
	if err != nil {
		return "", fmt.Errorf("probe codecs: %w", err)
	}
	if err := writeMasterManifest(processedDir, rd, codecs); err != nil {
		return "", err
	}
	return codecs, nil
}

// initSegmentName ist das fMP4-Init-Segment einer HEVC-Rendition. Der Name ist
// fest, weil stream.go (segmentRe) und download.go ihn kennen müssen.
const initSegmentName = "init.mp4"

// runFFmpegRendition führt den ffmpeg-Lauf für die Rendition aus.
func runFFmpegRendition(ctx context.Context, rawPath, dir string, rd rendition) error {
	args := buildFFmpegRenditionArgs(rawPath, dir, rd)
	cmd := exec.CommandContext(ctx, "nice", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, lastLines(string(out), 5))
	}
	return nil
}

// buildFFmpegRenditionArgs baut die Argumentliste für einen Rendition-Lauf.
// Reine Funktion (keine Prozess-Ausführung), damit Tests das exakte Arg-Layout
// prüfen können. Stream-Copy für Video UND Audio: der CPU-intensive Encode
// (Skalierung, `-pix_fmt yuv420p`, CRF, 4-s-Keyframes) läuft im
// Offline-Encoding-Tool auf dem Rechner der Filmenden, nicht auf dem 1-GB-VPS.
// `-hls_time 4` passt zu den vom Tool alle 4 s erzwungenen Keyframes — beim
// Stream-Copy kann ffmpeg nur an vorhandenen Keyframes schneiden.
//
// HEVC: fMP4-Segmente (Apple verlangt für HEVC in HLS CMAF statt MPEG-TS) und
// `-tag:v hvc1` — ohne den Tag (ffmpeg-Default wäre hev1) spielen Apple-Geräte
// nur den Ton.
// rawInputGuard steht vor jedem -i auf einer hochgeladenen Rohdatei: nur das
// lokale Dateiprotokoll und nur der MP4/MOV-Demuxer. Ohne das rät ffmpeg das
// Format aus dem Inhalt; ein Uploader könnte eine HLS-Playlist oder eine
// ffconcat-Liste unterschieben, die fremde Dateien (z. B. andere Rohvideos)
// oder URLs einliest. Das Desktop-Tool liefert immer MP4 (raw/{id}.mp4).
var rawInputGuard = []string{"-protocol_whitelist", "file", "-format_whitelist", "mov,mp4,m4a,3gp,3g2,mj2"}

func buildFFmpegRenditionArgs(rawPath, dir string, rd rendition) []string {
	args := []string{
		"-n", "19", "ffmpeg",
		"-y",
	}
	args = append(args, rawInputGuard...)
	args = append(args,
		"-i", rawPath,
		"-c:v", "copy",
		"-c:a", "copy",
	)
	if rd.fmp4 {
		args = append(args,
			"-tag:v", "hvc1",
			"-f", "hls",
			"-hls_time", "4",
			"-hls_list_size", "0",
			"-hls_segment_type", "fmp4",
			"-hls_fmp4_init_filename", initSegmentName,
			"-hls_segment_filename", filepath.Join(dir, "seg_%03d.m4s"),
		)
	} else {
		args = append(args,
			"-f", "hls",
			"-hls_time", "4",
			"-hls_list_size", "0",
			"-hls_segment_filename", filepath.Join(dir, "seg_%03d.ts"),
		)
	}
	return append(args, filepath.Join(dir, "index.m3u8"))
}

// probeInputFormat liest per ffprobe (ohne Decode) Codec, Pixelformat und
// Abmessungen des ersten Video-Streams. Eine Datei ohne Video-Stream liefert
// eine leere inputInfo und keinen Fehler — der Aufrufer wertet das als nicht
// unterstütztes Format.
func probeInputFormat(ctx context.Context, rawPath string) (inputInfo, error) {
	args := append([]string{"-v", "error"}, rawInputGuard...)
	args = append(args,
		"-select_streams", "v:0",
		"-show_entries", "stream=codec_name,pix_fmt,width,height",
		"-of", "default=noprint_wrappers=1",
		rawPath)
	cmd := exec.CommandContext(ctx, "ffprobe", args...)
	out, err := cmd.Output()
	if err != nil {
		return inputInfo{}, err
	}
	return parseProbeInput(string(out)), nil
}

// parseProbeInput liest `codec_name=…`/`pix_fmt=…`/`width=…`/`height=…`-Zeilen
// aus der ffprobe-Ausgabe (Reihenfolge nicht garantiert).
func parseProbeInput(out string) inputInfo {
	var in inputInfo
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch k {
		case "codec_name":
			in.Codec = strings.ToLower(v)
		case "pix_fmt":
			in.PixFmt = strings.ToLower(v)
		case "width":
			in.Width, _ = strconv.Atoi(v)
		case "height":
			in.Height, _ = strconv.Atoi(v)
		}
	}
	return in
}

// writeMasterManifest schreibt die master.m3u8 für die Rendition rd. Die
// Rendition-Referenz MUSS exakt `{rendition}/index.m3u8` lauten (stream.go
// renditionLinePrefix `^[0-9]{3,4}p/index\.m3u8$`), sonst hängt ServeMaster den
// ?st=-Token nicht an → Playback-404. codecs im Format `avc1.PPCCLL,mp4a.40.X`
// bzw. `hvc1.1.6.LLLL.B0,mp4a.40.X` wird als CODECS-Attribut in die STREAM-INF-
// Zeile gehängt (Pflicht für AirPlay/tvOS). Leerer codecs-String lässt das
// Attribut weg — betrifft nur Legacy-Videos vor Backfill; AirPlay/Cast greifen
// dort noch nicht.
// `#EXT-X-INDEPENDENT-SEGMENTS` signalisiert, dass jedes Segment mit einem
// Keyframe startet (dank `-force_key_frames` inhaltlich schon erfüllt).
// fMP4 (EXT-X-MAP) verlangt HLS-Protokollversion ≥ 6; ffmpeg schreibt in die
// Rendition-Playlist 7, das Master zieht gleich.
func writeMasterManifest(processedDir string, rd rendition, codecs string) error {
	version := 3
	if rd.fmp4 {
		version = 7
	}
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	fmt.Fprintf(&b, "#EXT-X-VERSION:%d\n", version)
	b.WriteString("#EXT-X-INDEPENDENT-SEGMENTS\n")
	b.WriteString("#EXT-X-STREAM-INF:")
	fmt.Fprintf(&b, "BANDWIDTH=%d,RESOLUTION=%dx%d", rd.bandwidth, rd.width, rd.height)
	if codecs != "" {
		fmt.Fprintf(&b, ",CODECS=%q", codecs)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "%s/index.m3u8\n", rd.name)
	return os.WriteFile(filepath.Join(processedDir, "master.m3u8"), []byte(b.String()), 0o644)
}

// nullIfEmpty gibt sql.NullString mit Valid=false zurück, wenn s leer ist —
// damit `videos.codecs` sauber NULL bleibt statt "" zu speichern (Backfill
// nutzt `codecs IS NULL` als Selektor).
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// lastLines liefert die letzten n Zeilen von s (für kompakte ffmpeg-Fehlermeldungen).
func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
