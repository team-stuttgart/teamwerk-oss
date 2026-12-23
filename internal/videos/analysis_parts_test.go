package videos

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Change spielwerk-analyse-teile: ein Spiel aus zwei Videos desselben Teams.
// Video 1 (f.vid) dauert 2400 s, Video 2 1200 s; die Analyse liegt an Video 1.

func (f *analysisFixture) secondVideo(t *testing.T, durationSec int) int {
	t.Helper()
	var team, season, game, by int
	if err := f.db.QueryRow(`SELECT team_id, season_id, game_id, created_by FROM videos WHERE id = ?`, f.vid).
		Scan(&team, &season, &game, &by); err != nil {
		t.Fatal(err)
	}
	vid := testutil.CreateVideo(t, f.db, team, season, by, "ready")
	if _, err := f.db.Exec(`UPDATE videos SET duration_sec = ?, game_id = ? WHERE id = ?`, durationSec, game, vid); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`UPDATE videos SET duration_sec = 2400 WHERE id = ?`, f.vid); err != nil {
		t.Fatal(err)
	}
	return vid
}

func partsAnalysis(t *testing.T, first, second int) []byte {
	t.Helper()
	parts := `[{"video_id":` + strconv.Itoa(first) + `,"video_frames":60000},{"video_id":` + strconv.Itoa(second) + `,"video_frames":30000}]`
	return buildZip(t,
		zipEntry{"manifest.json", partsManifest(parts, 90000)},
		zipEntry{"match.json", []byte(`{"home":"Heim","guest":"Gast"}`)},
		zipEntry{"segments.json", []byte(`{"segments":[]}`)},
		zipEntry{"cam1/calibration.json", []byte(`{}`)},
	)
}

func (f *analysisFixture) doVideo(t *testing.T, method string, vid int, suffix, token string, body []byte) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, f.srv.URL+"/api/videos/"+strconv.Itoa(vid)+suffix, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

func (f *analysisFixture) partRows(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM video_analysis_parts`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAnalysisParts_HochladenUndAnJedemTeil(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	body := partsAnalysis(t, f.vid, second)
	wantStatus(t, f.put(t, f.trainer, body), http.StatusCreated)
	f.wantEvent(t, "video-updated")
	if f.rows(t) != 1 || f.partRows(t) != 1 || !f.fileExists() {
		t.Fatalf("Analyse oder Teil fehlt")
	}

	// am zweiten Video: dieselbe Analyse mit beiden Videos
	res := f.doVideo(t, http.MethodGet, second, "/analysis", f.player, nil)
	wantStatus(t, res, http.StatusOK)
	var m analysisMeta
	_ = json.NewDecoder(res.Body).Decode(&m)
	if m.VideoID != f.vid || len(m.Parts) != 2 || m.Parts[0] != f.vid || m.Parts[1] != second {
		t.Errorf("meta am zweiten Video = %+v", m)
	}
	res = f.doVideo(t, http.MethodGet, second, "/analysis/file", f.player, nil)
	wantStatus(t, res, http.StatusOK)
	if got, _ := io.ReadAll(res.Body); !bytes.Equal(got, body) {
		t.Errorf("Archiv am zweiten Video weicht ab")
	}
	res = f.doVideo(t, http.MethodGet, second, "", f.player, nil)
	var d videoDetail
	_ = json.NewDecoder(res.Body).Decode(&d)
	if d.AnalysisAt == nil {
		t.Errorf("Detail des zweiten Videos: analysis_at fehlt")
	}

	// erneut hochladen ersetzt Analyse und Teile
	wantStatus(t, f.put(t, f.trainer, body), http.StatusOK)
	if f.partRows(t) != 1 {
		t.Errorf("Teile nach dem Ersetzen = %d", f.partRows(t))
	}
	// eine Analyse aus einem Video an Video 1 löst die Teile
	if _, err := f.db.Exec(`UPDATE videos SET duration_sec = 3600 WHERE id = ?`, f.vid); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, f.put(t, f.trainer, validAnalysis(t)), http.StatusOK)
	if f.partRows(t) != 0 {
		t.Errorf("Teile nach Analyse aus einem Video = %d", f.partRows(t))
	}
}

func TestAnalysisParts_TeilBekommtKeineEigene409(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	wantStatus(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusCreated)
	res := f.doVideo(t, http.MethodPut, second, "/analysis", f.trainer, partsAnalysis(t, second, f.vid))
	wantError(t, res, http.StatusConflict, "part_of_analysis")
}

func TestAnalysisParts_ErsterTeilNichtDiesesVideo400(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	wantError(t, f.put(t, f.trainer, partsAnalysis(t, second, f.vid)), http.StatusBadRequest, "parts_mismatch")
	if f.rows(t) != 0 || f.fileExists() {
		t.Errorf("abgelehnter Upload hat etwas gespeichert")
	}
}

func TestAnalysisParts_FremdesTeam400(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	other := testutil.CreateTeam(t, f.db, "Team C")
	if _, err := f.db.Exec(`UPDATE videos SET team_id = ? WHERE id = ?`, other, second); err != nil {
		t.Fatal(err)
	}
	wantError(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusBadRequest, "parts_mismatch")
}

func TestAnalysisParts_UnbekanntesVideo400(t *testing.T) {
	f := newAnalysisFixture(t)
	f.secondVideo(t, 1200)
	wantError(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, 999999)), http.StatusBadRequest, "parts_mismatch")
}

func TestAnalysisParts_FalscheLaenge400(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1500)
	wantError(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusBadRequest, "video_mismatch")
}

func TestAnalysisParts_TeilNichtFertig409(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	if _, err := f.db.Exec(`UPDATE videos SET status = 'processing' WHERE id = ?`, second); err != nil {
		t.Fatal(err)
	}
	wantError(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusConflict, "video_not_ready")
}

func TestAnalysisParts_OhneRechtAmTeil403(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	// der Video-Dienst gilt für das Spiel von Video 1; Video 2 hängt an keinem Spiel
	if _, err := f.db.Exec(`UPDATE videos SET game_id = NULL WHERE id = ?`, second); err != nil {
		t.Fatal(err)
	}
	wantError(t, f.put(t, f.duty, partsAnalysis(t, f.vid, second)), http.StatusForbidden, "forbidden")
}

func TestAnalysisParts_TeilHatEigeneAnalyse409(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	if _, err := f.db.Exec(`UPDATE videos SET duration_sec = 3600 WHERE id = ?`, second); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, f.doVideo(t, http.MethodPut, second, "/analysis", f.trainer, validAnalysis(t)), http.StatusCreated)
	if _, err := f.db.Exec(`UPDATE videos SET duration_sec = 1200 WHERE id = ?`, second); err != nil {
		t.Fatal(err)
	}
	wantError(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusConflict, "part_has_analysis")
}

func TestAnalysisParts_LoeschenAmTeil(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	wantStatus(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusCreated)
	for len(f.events) > 0 {
		<-f.events
	}
	wantError(t, f.doVideo(t, http.MethodDelete, second, "/analysis", f.player, nil), http.StatusForbidden, "forbidden")
	wantStatus(t, f.doVideo(t, http.MethodDelete, second, "/analysis", f.trainer, nil), http.StatusNoContent)
	f.wantEvent(t, "video-updated")
	if f.rows(t) != 0 || f.partRows(t) != 0 || f.fileExists() {
		t.Errorf("Analyse des Spiels nicht ganz gelöscht")
	}
	wantError(t, f.doVideo(t, http.MethodGet, second, "/analysis", f.player, nil), http.StatusNotFound, "not_found")
}

func TestAnalysisParts_TeilvideoGeloescht(t *testing.T) {
	f := newAnalysisFixture(t)
	second := f.secondVideo(t, 1200)
	wantStatus(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusCreated)
	wantStatus(t, f.doVideo(t, http.MethodDelete, second, "", f.trainer, nil), http.StatusOK)
	if f.rows(t) != 1 || f.partRows(t) != 0 {
		t.Errorf("rows = %d, Teile = %d", f.rows(t), f.partRows(t))
	}
	// das erste Video gelöscht: Analyse und Teile weg
	second = f.secondVideo(t, 1200)
	wantStatus(t, f.put(t, f.trainer, partsAnalysis(t, f.vid, second)), http.StatusOK)
	wantStatus(t, f.do(t, http.MethodDelete, "", f.trainer, nil), http.StatusOK)
	if f.rows(t) != 0 || f.partRows(t) != 0 || f.fileExists() {
		t.Errorf("Analyse überlebt ihr erstes Video")
	}
}
