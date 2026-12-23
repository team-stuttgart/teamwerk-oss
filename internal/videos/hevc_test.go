package videos

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

var hevc1080 = inputInfo{Codec: "hevc", PixFmt: "yuv420p", Width: 1920, Height: 1080}

func TestRenditionFor(t *testing.T) {
	r := renditionFor(hevc1080)
	if r.name != "1080p" || !r.fmp4 || r.bandwidth != 5_000_000 || r.width != 1920 || r.height != 1080 {
		t.Fatalf("hevc/1080 = %+v", r)
	}
	if !renditionRe.MatchString(r.name) || !renditionLinePrefix.MatchString(r.name+"/index.m3u8") {
		t.Fatalf("rendition %q passes not the streaming allowlist", r.name)
	}
	r = renditionFor(inputInfo{Codec: "h264", PixFmt: "yuv420p", Width: 1280, Height: 720})
	if r.name != "720p" || r.fmp4 || r.bandwidth != 2_800_000 {
		t.Fatalf("h264/720 = %+v, want MPEG-TS wie bisher", r)
	}
}

func TestInputSupported(t *testing.T) {
	for _, c := range []struct {
		in   inputInfo
		want bool
	}{
		{inputInfo{Codec: "h264", PixFmt: "yuv420p"}, true},
		{inputInfo{Codec: "hevc", PixFmt: "yuv420p"}, true},
		{inputInfo{Codec: "hevc", PixFmt: "yuv420p10le"}, false},
		{inputInfo{Codec: "vp9", PixFmt: "yuv420p"}, false},
		{inputInfo{}, false},
	} {
		if got := c.in.supported(); got != c.want {
			t.Errorf("%+v supported = %v, want %v", c.in, got, c.want)
		}
	}
}

// HEVC wird zu fMP4 umgepackt, mit hvc1-Tag — ohne ihn spielen Apple-Geräte nur
// den Ton. Es bleibt ein reiner Stream-Copy.
func TestBuildFFmpegRenditionArgs_HEVC_fMP4(t *testing.T) {
	args := buildFFmpegRenditionArgs("/raw/1.mp4", "/dir", renditionFor(hevc1080))
	for _, seq := range [][2]string{
		{"-c:v", "copy"}, {"-c:a", "copy"}, {"-tag:v", "hvc1"}, {"-f", "hls"},
		{"-hls_segment_type", "fmp4"}, {"-hls_fmp4_init_filename", "init.mp4"},
		{"-hls_segment_filename", filepath.Join("/dir", "seg_%03d.m4s")},
	} {
		if !hasArgSequence(args, seq[0], seq[1]) {
			t.Fatalf("%s %s missing in %v", seq[0], seq[1], args)
		}
	}
	for _, forbidden := range []string{"libx265", "libx264", "-crf", "-preset", "-vf"} {
		if idxOf(args, forbidden) >= 0 {
			t.Fatalf("remux args must not contain %q: %v", forbidden, args)
		}
	}
	if got := args[len(args)-1]; got != filepath.Join("/dir", "index.m3u8") {
		t.Fatalf("output = %q", got)
	}
	// H.264 bleibt unverändert MPEG-TS ohne fMP4-Optionen.
	ts := buildFFmpegRenditionArgs("/raw/1.mp4", "/dir", renditionFor(inputInfo{Codec: "h264", Height: 720}))
	if idxOf(ts, "-hls_segment_type") >= 0 || idxOf(ts, "-tag:v") >= 0 {
		t.Fatalf("h264 args must stay MPEG-TS: %v", ts)
	}
}

func TestHevcCodecString(t *testing.T) {
	got, err := hevcCodecString("Main", 123)
	if err != nil || got != "hvc1.1.6.L123.B0" {
		t.Fatalf("hevcCodecString = %q, %v", got, err)
	}
	if _, err := hevcCodecString("Main 10", 123); err == nil {
		t.Fatal("Main 10 must be rejected")
	}
}

func TestParseVideoCodecName(t *testing.T) {
	if got := parseVideoCodecName("codec_name=hevc\nprofile=Main\nlevel=123\n"); got != "hevc" {
		t.Fatalf("got %q", got)
	}
	if got := parseVideoCodecName("profile=High\nlevel=40\n"); got != "h264" {
		t.Fatalf("missing codec_name must default to h264, got %q", got)
	}
}

func TestWriteMasterManifest_HEVC(t *testing.T) {
	dir := t.TempDir()
	rd := renditionFor(hevc1080)
	if err := writeMasterManifest(dir, rd, "hvc1.1.6.L123.B0,mp4a.40.2"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "master.m3u8"))
	m := string(b)
	for _, want := range []string{
		"#EXT-X-VERSION:7", "RESOLUTION=1920x1080", "BANDWIDTH=5000000",
		`CODECS="hvc1.1.6.L123.B0,mp4a.40.2"`, "\n1080p/index.m3u8\n",
	} {
		if !strings.Contains(m, want) {
			t.Errorf("master missing %q:\n%s", want, m)
		}
	}
	// Legacy-H.264 bleibt Version 3 (byte-kompatibel zu Bestandsvideos).
	if err := writeMasterManifest(dir, legacyRendition720, "avc1.640028,mp4a.40.2"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(dir, "master.m3u8"))
	if !strings.Contains(string(b), "#EXT-X-VERSION:3") || !strings.Contains(string(b), "RESOLUTION=1280x720") {
		t.Errorf("legacy master changed:\n%s", b)
	}
}

// Ein HEVC-Upload läuft durch den Worker (Probe → Remux → ready) und landet als
// 1080p-Rendition im Master — unabhängig davon, was VIDEO_ENCODE_PROFILE gerade
// sagt: der Worker folgt dem Eingang, nicht der Config.
func TestProcess_HEVCInput_Remuxes1080p(t *testing.T) {
	db := testutil.NewDB(t)
	user := testutil.CreateUser(t, db, "standard")
	team := testutil.CreateTeam(t, db, "D1")
	season := testutil.CreateSeason(t, db, "2025/26")
	v := testutil.CreateVideo(t, db, team, season, user, "queued")

	wk, _, cfg := newTestWorker(t, db, fakeHLSTranscode)
	wk.probeInput = func(context.Context, string) (inputInfo, error) { return hevc1080, nil }
	writeRaw(t, cfg.root, v)

	wk.process(context.Background(), v)

	if got := statusOf(t, db, v); got != "ready" {
		t.Fatalf("status = %q, want ready", got)
	}
	master, err := os.ReadFile(MasterManifestPath(cfg.root, v))
	if err != nil {
		t.Fatal(err)
	}
	if !containsLine(string(master), "1080p/index.m3u8") || containsLine(string(master), "720p/index.m3u8") {
		t.Fatalf("master must reference the 1080p rendition only:\n%s", master)
	}
}

// ---- Streaming -------------------------------------------------------------

func TestRewriteRenditionPlaylist_fMP4(t *testing.T) {
	in := "#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-MAP:URI=\"init.mp4\"\n#EXTINF:4.0,\nseg_000.m4s\n#EXTINF:4.0,\nseg_001.m4s\n#EXT-X-ENDLIST\n"
	out := rewriteRenditionPlaylist(in, "TOK")
	for _, want := range []string{`#EXT-X-MAP:URI="init.mp4?st=TOK"`, "\nseg_000.m4s?st=TOK\n", "\nseg_001.m4s?st=TOK\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	// MPEG-TS unverändert.
	ts := rewriteRenditionPlaylist("#EXTINF:4.0,\nseg_001.ts\n", "T")
	if !strings.Contains(ts, "seg_001.ts?st=T") {
		t.Errorf("ts rewrite broken: %s", ts)
	}
}

func TestSegmentRe_FMP4(t *testing.T) {
	for name, want := range map[string]bool{
		"init.mp4": true, "seg_001.m4s": true, "seg_001.ts": true, "index.m3u8": true,
		"seg_001.mp4": false, "init.m4s": false, "../init.mp4": false, "other.mp4": false,
	} {
		if got := segmentRe.MatchString(name); got != want {
			t.Errorf("segmentRe(%q) = %v, want %v", name, got, want)
		}
	}
}

// writeFakeFMP4HLS legt statt der TS-Fixture eine HEVC-Rendition (1080p, fMP4) an.
func writeFakeFMP4HLS(t *testing.T, root string, id int) {
	t.Helper()
	procDir := ProcessedDir(root, id)
	if err := os.RemoveAll(procDir); err != nil {
		t.Fatal(err)
	}
	dir := RenditionDir(root, id, "1080p")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	idx := "#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-MAP:URI=\"init.mp4\"\n#EXTINF:4.0,\nseg_000.m4s\n#EXT-X-ENDLIST\n"
	for name, content := range map[string]string{
		"index.m3u8": idx, "init.mp4": "init-bytes", "seg_000.m4s": strings.Repeat("x", 4096),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	master := "#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080,CODECS=\"hvc1.1.6.L123.B0,mp4a.40.2\"\n1080p/index.m3u8\n"
	if err := os.WriteFile(filepath.Join(procDir, "master.m3u8"), []byte(master), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHLS_FMP4_ServesInitSegmentAndPlaylist(t *testing.T) {
	h, vid, _ := setupStreamFixture(t)
	writeFakeFMP4HLS(t, h.cfg.VideoStorageDir, vid)
	srv := newStreamServer(t, h)
	tok := signFor(t, h, vid, viewerUID(t, h))
	base := srv.URL + "/api/videos/" + strconv.Itoa(vid) + "/hls/1080p/"

	res, err := http.Get(base + "index.m3u8?st=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), `URI="init.mp4?st=`+tok+`"`) ||
		!strings.Contains(string(body), "seg_000.m4s?st="+tok) {
		t.Fatalf("playlist status %d, tokens not rewritten:\n%s", res.StatusCode, body)
	}

	for _, name := range []string{"init.mp4", "seg_000.m4s"} {
		res, err := http.Get(base + name + "?st=" + tok)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "video/mp4" {
			t.Errorf("%s: status %d, content-type %q", name, res.StatusCode, res.Header.Get("Content-Type"))
		}
		if res.Header.Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("%s: CORS header missing (Chromecast)", name)
		}
	}
	// Ohne Token bleibt auch das Init-Segment zu.
	res, _ = http.Get(base + "init.mp4")
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("init.mp4 without token: %d, want 403", res.StatusCode)
	}
}

// ---- Download --------------------------------------------------------------

// fMP4-Download liest die index.m3u8 (Init-Segment inklusive) statt einer
// Concat-Liste — ein einzelnes .m4s ist ohne Init nicht abspielbar.
func TestDownload_FMP4_RemuxesFromPlaylist(t *testing.T) {
	h, vid, bearer := setupDownloadFixture(t, 1024)
	writeFakeFMP4HLS(t, h.cfg.VideoStorageDir, vid)
	var gotInput string
	h.remux = func(ctx context.Context, input, outPath string) error {
		gotInput = input
		return fakeRemuxSuccess(ctx, input, outPath)
	}
	srv := newDownloadServer(t, h)

	res := doGetBearer(t, srv.URL+"/api/videos/"+strconv.Itoa(vid)+"/download", bearer)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	if want := filepath.Join(RenditionDir(h.cfg.VideoStorageDir, vid, "1080p"), "index.m3u8"); gotInput != want {
		t.Fatalf("remux input = %q, want %q", gotInput, want)
	}
}

func TestBestRendition(t *testing.T) {
	dir := t.TempDir()
	if _, ok := bestRendition(dir); ok {
		t.Fatal("empty dir must yield no rendition")
	}
	for _, r := range []string{"360p", "720p", "1080p"} {
		_ = os.MkdirAll(filepath.Join(dir, r), 0o755)
		_ = os.WriteFile(filepath.Join(dir, r, "index.m3u8"), nil, 0o644)
	}
	_ = os.MkdirAll(filepath.Join(dir, "2160p"), 0o755) // ohne Playlist: zählt nicht
	if got, ok := bestRendition(dir); !ok || got != "1080p" {
		t.Fatalf("bestRendition = %q, %v, want 1080p", got, ok)
	}
}

// ---- Encodier-Profil -------------------------------------------------------

func newProfileServer(t *testing.T, profile string) *httptest.Server {
	t.Helper()
	db := testutil.NewDB(t)
	h := NewHandler(db, nil, &appconfig.Config{JWTSecret: testutil.TestJWTSecret, VideoEncodeProfile: profile})
	r := chi.NewRouter()
	r.Use(auth.Middleware(testutil.TestJWTSecret))
	r.Get("/api/videos/encoding-profile", h.EncodingProfile)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func getProfile(t *testing.T, srv *httptest.Server, bearer string) (int, EncodingProfile) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/videos/encoding-profile", nil)
	if bearer != "" {
		req.Header.Set("Authorization", bearer)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var p EncodingProfile
	_ = json.NewDecoder(res.Body).Decode(&p)
	return res.StatusCode, p
}

func TestEncodingProfile_FollowsConfig(t *testing.T) {
	user := testutil.CreateUser(t, testutil.NewDB(t), "standard")
	tok, err := auth.IssueAccessToken(testutil.TestJWTSecret, user, "u@test.local", "standard", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	bearer := "Bearer " + tok

	for _, c := range []struct {
		cfg, codec string
		height     int
	}{
		{appconfig.VideoProfileH265x1080, "hevc", 1080},
		{appconfig.VideoProfileH264x720, "h264", 720},
		{"", "h264", 720}, // nicht gesetzt (Test-Config): sicherer Rückfall
	} {
		status, p := getProfile(t, newProfileServer(t, c.cfg), bearer)
		if status != http.StatusOK || p.Codec != c.codec || p.Height != c.height ||
			p.CRF == 0 || p.MaxrateKbps == 0 || p.BufsizeKbps == 0 || p.Preset == "" {
			t.Errorf("config %q → %d %+v, want %s/%dp mit vollständigen Parametern", c.cfg, status, p, c.codec, c.height)
		}
	}
}

func TestEncodingProfile_RequiresLogin(t *testing.T) {
	if status, _ := getProfile(t, newProfileServer(t, appconfig.VideoProfileH265x1080), ""); status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", status)
	}
}

// ---- Integration mit echtem ffmpeg ----------------------------------------

// TestRealFFmpeg_HEVC_RemuxAndDownload deckt die ganze Server-Kette für HEVC
// ab: Probe → Umpacken zu fMP4 → CODECS aus init.mp4 → Download-Remux zurück zu
// MP4. Die Erzeugung der Quelle spiegelt die Tool-Parameter (encode.BuildArgs,
// hevc): Forced-IDR alle 4 s, geschlossene GOPs, hvc1-Tag. Ohne ffmpeg mit
// libx265 (CI) wird er übersprungen.
func TestRealFFmpeg_HEVC_RemuxAndDownload(t *testing.T) {
	for _, bin := range []string{"ffmpeg", "ffprobe", "nice"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skipf("%s not in PATH", bin)
		}
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src.mp4")
	gen := exec.Command("ffmpeg", "-v", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=640x360:rate=25:duration=9",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=9",
		"-pix_fmt", "yuv420p", "-c:v", "libx265", "-profile:v", "main", "-preset", "ultrafast",
		"-tag:v", "hvc1", "-x265-params", "level-idc=4.1:open-gop=0:log-level=error",
		"-force_key_frames", "expr:gte(t,n_forced*4)", "-forced-idr", "1",
		"-c:a", "aac", "-b:a", "64k", "-shortest", src)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Skipf("cannot generate HEVC input (libx265 missing?): %v: %s", err, out)
	}

	in, err := probeInputFormat(context.Background(), src)
	if err != nil || in.Codec != "hevc" || in.PixFmt != "yuv420p" || in.Height != 360 || !in.supported() {
		t.Fatalf("probeInputFormat = %+v / %v, want supported hevc/yuv420p/360", in, err)
	}

	processed := filepath.Join(dir, "processed")
	codecs, err := realFFmpegTranscode(context.Background(), src, processed, in)
	if err != nil {
		t.Fatalf("realFFmpegTranscode: %v", err)
	}
	if codecs != "hvc1.1.6.L123.B0,mp4a.40.2" {
		t.Fatalf("CODECS = %q", codecs)
	}
	renditionDir := filepath.Join(processed, "360p")
	for _, f := range []string{"init.mp4", "seg_000.m4s", "seg_001.m4s"} { // 9 s, IDR alle 4 s
		if _, err := os.Stat(filepath.Join(renditionDir, f)); err != nil {
			t.Fatalf("expected %s: %v", f, err)
		}
	}
	// Keine sdtp im Init-Segment, sonst öffnen Apple-Geräte das Video nicht.
	if init, _ := os.ReadFile(filepath.Join(renditionDir, "init.mp4")); bytes.Contains(init, []byte("sdtp")) {
		t.Fatal("init.mp4 still contains an sdtp box")
	}
	idx, _ := os.ReadFile(filepath.Join(renditionDir, "index.m3u8"))
	if !strings.Contains(string(idx), `#EXT-X-MAP:URI="init.mp4"`) {
		t.Fatalf("index.m3u8 without EXT-X-MAP:\n%s", idx)
	}
	master, _ := os.ReadFile(filepath.Join(processed, "master.m3u8"))
	if !strings.Contains(string(master), `CODECS="`+codecs+`"`) || !containsLine(string(master), "360p/index.m3u8") {
		t.Fatalf("master.m3u8:\n%s", master)
	}

	// Download: fMP4-HLS → MP4, Bild trägt weiter den hvc1-Tag.
	out := filepath.Join(dir, "download.mp4")
	if err := realFFmpegRemux(context.Background(), filepath.Join(renditionDir, "index.m3u8"), out); err != nil {
		t.Fatalf("realFFmpegRemux: %v", err)
	}
	probe, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=codec_name,codec_tag_string,nb_frames", "-of", "default=nw=1", out).Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(probe), "codec_name=hevc") || !strings.Contains(string(probe), "codec_tag_string=hvc1") {
		t.Fatalf("download probe:\n%s", probe)
	}
}

// ---- Hinweis auf die neue Tool-Version --------------------------------------

func outdatedHints(t *testing.T, h *Handler, uid int) int {
	t.Helper()
	// SendAsync schreibt in einer Goroutine; kurz auf den Eintrag warten.
	for i := 0; i < 50; i++ {
		var n int
		if err := h.db.QueryRow(`SELECT COUNT(*) FROM user_events WHERE user_id=? AND title=?`, uid, outdatedEncoderTitle).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return n
		}
		time.Sleep(20 * time.Millisecond)
	}
	return 0
}

func TestHintOutdatedEncoder(t *testing.T) {
	newHandler := func(t *testing.T, profile string) (*Handler, int) {
		db := testutil.NewDB(t)
		uid := testutil.CreateUser(t, db, "standard")
		return NewHandler(db, nil, &appconfig.Config{VideoEncodeProfile: profile}), uid
	}
	req := func(ua string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/api/videos", nil)
		r.Header.Set("User-Agent", ua)
		return r
	}

	t.Run("altes Tool bei HEVC-Profil bekommt den Hinweis, nur einmal", func(t *testing.T) {
		h, uid := newHandler(t, appconfig.VideoProfileH265x1080)
		h.hintOutdatedEncoder(req("Go-http-client/2.0"), uid)
		if outdatedHints(t, h, uid) != 1 {
			t.Fatal("expected one hint for an old tool")
		}
		h.hintOutdatedEncoder(req("Go-http-client/2.0"), uid)
		time.Sleep(150 * time.Millisecond)
		if n := outdatedHints(t, h, uid); n != 1 {
			t.Fatalf("hint repeated within the dedupe window: %d", n)
		}
	})
	t.Run("neues Tool bekommt keinen Hinweis", func(t *testing.T) {
		h, uid := newHandler(t, appconfig.VideoProfileH265x1080)
		h.hintOutdatedEncoder(req("TeamWERK-Video-Encoder/1.41.0"), uid)
		time.Sleep(150 * time.Millisecond)
		var n int
		_ = h.db.QueryRow(`SELECT COUNT(*) FROM user_events WHERE user_id=?`, uid).Scan(&n)
		if n != 0 {
			t.Fatal("current tool must not be nagged")
		}
	})
	t.Run("kein Hinweis im H.264-Rückfall", func(t *testing.T) {
		h, uid := newHandler(t, appconfig.VideoProfileH264x720)
		h.hintOutdatedEncoder(req("Go-http-client/2.0"), uid)
		time.Sleep(150 * time.Millisecond)
		var n int
		_ = h.db.QueryRow(`SELECT COUNT(*) FROM user_events WHERE user_id=?`, uid).Scan(&n)
		if n != 0 {
			t.Fatal("no hint when old and new tools deliver the same format")
		}
	})
}
