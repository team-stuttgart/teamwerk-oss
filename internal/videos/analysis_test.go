package videos

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// analysisFixture: Team A mit fertigem Video (3600 s, an einem Spiel), Trainer
// von A und B, Spieler von A, Spieler von B, ein Filmender mit Video-Dienst.
type analysisFixture struct {
	h       *Handler
	db      *sql.DB
	srv     *httptest.Server
	events  chan string
	vid     int
	trainer string // Trainer Team A
	foreign string // Trainer Team B (sieht alle Videos, darf A nicht hochladen)
	player  string // Spieler Team A
	outside string // Spieler Team B (sieht das Video nicht)
	duty    string // Video-Dienst am Spiel, sonst ohne Bezug
	dir     string
}

func newAnalysisFixture(t *testing.T) *analysisFixture {
	t.Helper()
	db := testutil.NewDB(t)
	dir := t.TempDir()
	cfg := &appconfig.Config{JWTSecret: testutil.TestJWTSecret, VideoStorageDir: t.TempDir(), VideoAnalysisDir: dir}
	hb := hub.NewHub()
	h := NewHandler(db, hb, cfg)

	season := testutil.CreateSeason(t, db, "2025/26")
	teamA := testutil.CreateTeam(t, db, "Team A")
	teamB := testutil.CreateTeam(t, db, "Team B")
	kaderA := testutil.CreateKader(t, db, teamA, season)
	kaderB := testutil.CreateKader(t, db, teamB, season)
	game := testutil.CreateGame(t, db, season, teamA, "2026-03-01")

	uploader := testutil.CreateUser(t, db, "standard")
	vid := testutil.CreateVideo(t, db, teamA, season, uploader, "ready")
	if _, err := db.Exec(`UPDATE videos SET duration_sec = 3600, game_id = ? WHERE id = ?`, game, vid); err != nil {
		t.Fatalf("video: %v", err)
	}

	mk := func(kader int, trainer bool) string {
		u := testutil.CreateUser(t, db, "standard")
		m := testutil.CreateMember(t, db, u)
		if trainer {
			testutil.AddKaderTrainer(t, db, kader, m)
			return testutil.Token(t, u, "standard", []string{"trainer"})
		}
		addKaderMember(t, db, kader, m)
		return testutil.Token(t, u, "standard", []string{"spieler"})
	}
	f := &analysisFixture{h: h, db: db, vid: vid, dir: dir,
		trainer: mk(kaderA, true), foreign: mk(kaderB, true),
		player: mk(kaderA, false), outside: mk(kaderB, false)}

	dutyType := createDutyTypeWithVideoFlag(t, db, "Video", true)
	slot := testutil.CreateDutySlot(t, db, dutyType, season, teamA, game, "2026-03-01")
	dutyUser := testutil.CreateUser(t, db, "standard")
	addDutyAssignment(t, db, slot, dutyUser)
	f.duty = testutil.Token(t, dutyUser, "standard", nil)

	ch := hb.Subscribe()
	t.Cleanup(func() { hb.Unsubscribe(ch) })
	f.events = ch

	r := chi.NewRouter()
	r.Use(auth.Middleware(testutil.TestJWTSecret))
	r.Get("/api/videos", h.List)
	r.Get("/api/videos/{id}", h.Get)
	r.Delete("/api/videos/{id}", h.Delete)
	r.Get("/api/videos/{id}/analysis", h.AnalysisMeta)
	r.Get("/api/videos/{id}/analysis/file", h.AnalysisFile)
	r.Put("/api/videos/{id}/analysis", h.PutAnalysis)
	r.Delete("/api/videos/{id}/analysis", h.DeleteAnalysis)
	f.srv = httptest.NewServer(r)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *analysisFixture) url(suffix string) string {
	return f.srv.URL + "/api/videos/" + strconv.Itoa(f.vid) + suffix
}

func (f *analysisFixture) do(t *testing.T, method, suffix, token string, body []byte) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, f.url(suffix), bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/zip")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

func (f *analysisFixture) put(t *testing.T, token string, body []byte) *http.Response {
	t.Helper()
	return f.do(t, http.MethodPut, "/analysis", token, body)
}

func wantStatus(t *testing.T, res *http.Response, want int) {
	t.Helper()
	if res.StatusCode != want {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("status = %d (%s), erwartet %d", res.StatusCode, b, want)
	}
}

func wantError(t *testing.T, res *http.Response, status int, code string) {
	t.Helper()
	wantStatus(t, res, status)
	var e struct{ Error string }
	_ = json.NewDecoder(res.Body).Decode(&e)
	if e.Error != code {
		t.Fatalf("error = %q, erwartet %q", e.Error, code)
	}
}

func (f *analysisFixture) wantEvent(t *testing.T, name string) {
	t.Helper()
	for {
		select {
		case ev := <-f.events:
			if ev == name {
				return
			}
		default:
			t.Fatalf("kein Broadcast %q", name)
		}
	}
}

func (f *analysisFixture) rows(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM video_analyses`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func (f *analysisFixture) fileExists() bool {
	_, err := os.Stat(analysisPath(f.dir, f.vid))
	return err == nil
}

func TestAnalysisUpload_TrainerDesTeams(t *testing.T) {
	f := newAnalysisFixture(t)
	res := f.put(t, f.trainer, validAnalysis(t))
	wantStatus(t, res, http.StatusCreated)
	var m analysisMeta
	if err := json.NewDecoder(res.Body).Decode(&m); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.SpielwerkVersion != "0.9.0" || len(m.SHA256) != 64 || !m.CanDelete {
		t.Errorf("meta = %+v", m)
	}
	if f.rows(t) != 1 || !f.fileExists() {
		t.Errorf("Zeile oder Datei fehlt")
	}
	f.wantEvent(t, "video-updated")
}

func TestAnalysisUpload_ErsetztVorhandene(t *testing.T) {
	f := newAnalysisFixture(t)
	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusCreated)
	second := validAnalysis(t, zipEntry{"phases.json", []byte(`[]`)})
	res := f.put(t, f.trainer, second)
	wantStatus(t, res, http.StatusOK)
	got, err := os.ReadFile(analysisPath(f.dir, f.vid))
	if err != nil || !bytes.Equal(got, second) {
		t.Errorf("Datei nicht ersetzt")
	}
	if f.rows(t) != 1 {
		t.Errorf("rows = %d", f.rows(t))
	}
	entries, _ := os.ReadDir(f.dir)
	if len(entries) != 1 {
		t.Errorf("Rückstände im Ablageordner: %d Einträge", len(entries))
	}
}

func TestAnalysisUpload_DienstPfad(t *testing.T) {
	f := newAnalysisFixture(t)
	wantStatus(t, f.put(t, f.duty, validAnalysis(t)), http.StatusCreated)
}

func TestAnalysisUpload_FremdesTeam403(t *testing.T) {
	f := newAnalysisFixture(t)
	wantError(t, f.put(t, f.foreign, validAnalysis(t)), http.StatusForbidden, "forbidden")
	wantError(t, f.put(t, f.player, validAnalysis(t)), http.StatusForbidden, "forbidden")
	wantError(t, f.put(t, f.outside, validAnalysis(t)), http.StatusNotFound, "not_found")
	if f.rows(t) != 0 || f.fileExists() {
		t.Errorf("abgelehnter Upload hat etwas gespeichert")
	}
}

func TestAnalysisUpload_KeinZip400(t *testing.T) {
	f := newAnalysisFixture(t)
	wantError(t, f.put(t, f.trainer, []byte("<html></html>")), http.StatusBadRequest, "invalid_archive")
	if entries, _ := os.ReadDir(f.dir); len(entries) != 0 {
		t.Errorf("Rückstände: %d", len(entries))
	}
}

func TestAnalysisUpload_FremderEintrag400(t *testing.T) {
	f := newAnalysisFixture(t)
	res := f.put(t, f.trainer, validAnalysis(t, zipEntry{"../x.csv", []byte("x")}))
	wantError(t, res, http.StatusBadRequest, "invalid_entry")
}

func TestAnalysisUpload_FalschesVideo400(t *testing.T) {
	f := newAnalysisFixture(t)
	if _, err := f.db.Exec(`UPDATE videos SET duration_sec = 1800 WHERE id = ?`, f.vid); err != nil {
		t.Fatal(err)
	}
	wantError(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusBadRequest, "video_mismatch")
}

func TestAnalysisUpload_ZuGross413(t *testing.T) {
	f := newAnalysisFixture(t)
	big := make([]byte, analysisMaxArchive+1)
	copy(big, "PK\x03\x04")
	wantError(t, f.put(t, f.trainer, big), http.StatusRequestEntityTooLarge, "too_large")
}

func TestAnalysisUpload_VideoNichtFertig409(t *testing.T) {
	f := newAnalysisFixture(t)
	if _, err := f.db.Exec(`UPDATE videos SET status = 'processing' WHERE id = ?`, f.vid); err != nil {
		t.Fatal(err)
	}
	wantError(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusConflict, "video_not_ready")
}

func TestAnalysisMeta_SichtbarWieVideo(t *testing.T) {
	f := newAnalysisFixture(t)
	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusCreated)

	res := f.do(t, http.MethodGet, "/analysis", f.player, nil)
	wantStatus(t, res, http.StatusOK)
	var m analysisMeta
	_ = json.NewDecoder(res.Body).Decode(&m)
	if m.CanDelete {
		t.Errorf("Spieler darf nicht löschen")
	}
	wantStatus(t, f.do(t, http.MethodGet, "/analysis", f.foreign, nil), http.StatusOK)
	wantError(t, f.do(t, http.MethodGet, "/analysis", f.outside, nil), http.StatusNotFound, "not_found")
}

func TestAnalysisMeta_Keine404(t *testing.T) {
	f := newAnalysisFixture(t)
	wantError(t, f.do(t, http.MethodGet, "/analysis", f.player, nil), http.StatusNotFound, "not_found")
}

func TestAnalysisFile_Inhalt(t *testing.T) {
	f := newAnalysisFixture(t)
	body := validAnalysis(t)
	wantStatus(t, f.put(t, f.trainer, body), http.StatusCreated)
	res := f.do(t, http.MethodGet, "/analysis/file", f.player, nil)
	wantStatus(t, res, http.StatusOK)
	if ct := res.Header.Get("Content-Type"); ct != "application/zip" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := res.Header.Get("Content-Disposition"); cd == "" || cd[:10] != "attachment" {
		t.Errorf("Content-Disposition = %q", cd)
	}
	got, _ := io.ReadAll(res.Body)
	if !bytes.Equal(got, body) {
		t.Errorf("Inhalt weicht ab")
	}
}

func TestAnalysisFile_Fremde404(t *testing.T) {
	f := newAnalysisFixture(t)
	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusCreated)
	wantError(t, f.do(t, http.MethodGet, "/analysis/file", f.outside, nil), http.StatusNotFound, "not_found")
}

func TestAnalysisDelete_Verwalter(t *testing.T) {
	f := newAnalysisFixture(t)
	wantStatus(t, f.put(t, f.duty, validAnalysis(t)), http.StatusCreated)
	for len(f.events) > 0 {
		<-f.events
	}
	wantStatus(t, f.do(t, http.MethodDelete, "/analysis", f.trainer, nil), http.StatusNoContent)
	if f.rows(t) != 0 || f.fileExists() {
		t.Errorf("Analyse nicht gelöscht")
	}
	f.wantEvent(t, "video-updated")
}

func TestAnalysisDelete_Hochladender(t *testing.T) {
	f := newAnalysisFixture(t)
	// Der Filmende sieht das Video nicht, darf seine eigene Analyse aber löschen.
	wantStatus(t, f.put(t, f.duty, validAnalysis(t)), http.StatusCreated)
	wantStatus(t, f.do(t, http.MethodDelete, "/analysis", f.duty, nil), http.StatusNoContent)
	if f.rows(t) != 0 || f.fileExists() {
		t.Errorf("Analyse nicht gelöscht")
	}
	// Ohne Analyse: 404, nicht 403, und ohne Sichtbarkeit nichts verraten.
	wantError(t, f.do(t, http.MethodDelete, "/analysis", f.duty, nil), http.StatusNotFound, "not_found")
	wantError(t, f.do(t, http.MethodDelete, "/analysis", f.outside, nil), http.StatusNotFound, "not_found")
}

func TestAnalysisDelete_FremderHochladenderBehaeltNichts(t *testing.T) {
	f := newAnalysisFixture(t)
	// Analyse eines anderen: der Filmende sieht das Video nicht → 404.
	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusCreated)
	wantError(t, f.do(t, http.MethodDelete, "/analysis", f.duty, nil), http.StatusNotFound, "not_found")
	if f.rows(t) != 1 {
		t.Errorf("Analyse gelöscht")
	}
}

func TestAnalysisDelete_Spieler403(t *testing.T) {
	f := newAnalysisFixture(t)
	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusCreated)
	wantError(t, f.do(t, http.MethodDelete, "/analysis", f.player, nil), http.StatusForbidden, "forbidden")
	if f.rows(t) != 1 {
		t.Errorf("Analyse gelöscht")
	}
}

func TestVideoList_AnalyseFlag(t *testing.T) {
	f := newAnalysisFixture(t)
	res := f.do(t, http.MethodGet, "", f.player, nil)
	wantStatus(t, res, http.StatusOK)
	var d videoDetail
	_ = json.NewDecoder(res.Body).Decode(&d)
	if d.AnalysisAt != nil {
		t.Errorf("analysis_at ohne Analyse = %v", *d.AnalysisAt)
	}

	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusCreated)
	res = f.do(t, http.MethodGet, "", f.player, nil)
	d = videoDetail{}
	_ = json.NewDecoder(res.Body).Decode(&d)
	if d.AnalysisAt == nil {
		t.Errorf("Detail: analysis_at fehlt")
	}

	req, _ := http.NewRequest(http.MethodGet, f.srv.URL+"/api/videos", nil)
	req.Header.Set("Authorization", f.player)
	lres, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer lres.Body.Close()
	var lr listResp
	_ = json.NewDecoder(lres.Body).Decode(&lr)
	if len(lr.Items) != 1 || lr.Items[0].AnalysisAt == nil {
		t.Errorf("Liste: analysis_at fehlt: %+v", lr.Items)
	}
}

func TestVideoDelete_LoeschtAnalyse(t *testing.T) {
	f := newAnalysisFixture(t)
	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusCreated)
	wantStatus(t, f.do(t, http.MethodDelete, "", f.trainer, nil), http.StatusOK)
	if f.rows(t) != 0 || f.fileExists() {
		t.Errorf("Analyse überlebt ihr Video")
	}
}
