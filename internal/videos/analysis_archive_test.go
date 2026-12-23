package videos

import (
	"archive/zip"
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// zipEntry ist ein Eintrag eines im Test erzeugten Archivs.
type zipEntry struct {
	name string
	body []byte
}

const testManifest = `{"format_version":1,"spielwerk_version":"0.9.0","created_at":"2026-12-17T20:00:00Z","video_frames":90000,"fps":25}`

func buildZip(t *testing.T, entries ...zipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatalf("zip create %s: %v", e.name, err)
		}
		if _, err := w.Write(e.body); err != nil {
			t.Fatalf("zip write: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

// validAnalysis ist ein gültiges Archiv für ein Video von 3600 s.
func validAnalysis(t *testing.T, extra ...zipEntry) []byte {
	t.Helper()
	entries := []zipEntry{
		{"manifest.json", []byte(testManifest)},
		{"match.json", []byte(`{"home":"Heim","guest":"Gast","lineup":{"heim":[{"number":7}],"gast":[{"number":12,"goalkeeper":true}]}}`)},
		{"tracks.csv", []byte("frame,track,x,y\n1,1,10,5\n")},
		{"scenes.json", []byte(`[]`)},
		{"stats/players.csv", []byte("side,number\nheim,7\n")},
	}
	return buildZip(t, append(entries, extra...)...)
}

func check(t *testing.T, b []byte, dur int64) (analysisInfo, error) {
	t.Helper()
	return checkAnalysisArchive(bytes.NewReader(b), int64(len(b)), dur)
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	ae, ok := asArchiveError(err)
	if !ok {
		t.Fatalf("err = %v, erwartet Archivfehler %s", err, code)
	}
	if ae.code != code {
		t.Fatalf("code = %s (%s), erwartet %s", ae.code, ae.detail, code)
	}
}

func TestAnalysisArchive_Gueltig(t *testing.T) {
	info, err := check(t, validAnalysis(t), 3600)
	if err != nil {
		t.Fatalf("gültiges Archiv abgelehnt: %v", err)
	}
	if info.Manifest.SpielwerkVersion != "0.9.0" || info.Unpacked <= 0 {
		t.Errorf("info = %+v", info)
	}
}

func TestAnalysisArchive_KeinZip(t *testing.T) {
	_, err := check(t, []byte("<html>kein zip</html>"), 0)
	wantCode(t, err, "invalid_archive")
}

func TestAnalysisArchive_FremderEintrag(t *testing.T) {
	for _, name := range []string{"../etc/passwd", "/abs.csv", "detections.csv", "stats/heat.png", "events.csv", "sub/tracks.csv", `stats\players.csv`} {
		t.Run(name, func(t *testing.T) {
			_, err := check(t, validAnalysis(t, zipEntry{name, []byte("x")}), 3600)
			wantCode(t, err, "invalid_entry")
		})
	}
}

func TestAnalysisArchive_ManifestFehlt(t *testing.T) {
	_, err := check(t, buildZip(t, zipEntry{"tracks.csv", []byte("x")}), 0)
	wantCode(t, err, "invalid_archive")
}

func TestAnalysisArchive_UnbekanntesFormat(t *testing.T) {
	b := buildZip(t, zipEntry{"manifest.json", []byte(strings.Replace(testManifest, `"format_version":1`, `"format_version":2`, 1))})
	_, err := check(t, b, 0)
	wantCode(t, err, "unsupported_format")
}

func TestAnalysisArchive_FalschesVideo(t *testing.T) {
	_, err := check(t, validAnalysis(t), 1800) // Manifest: 90000/25 = 3600 s
	wantCode(t, err, "video_mismatch")
	if _, err := check(t, validAnalysis(t), 3602); err != nil {
		t.Errorf("2 s Abweichung abgelehnt: %v", err)
	}
}

func TestAnalysisArchive_NamenInMatch(t *testing.T) {
	for _, m := range []string{
		`{"lineup":{"heim":[{"number":7,"name":"Max Mustermann"}]}}`,
		`{"roster":{"gast":[{"number":3,"member_id":5}]}}`,
	} {
		b := buildZip(t, zipEntry{"manifest.json", []byte(testManifest)}, zipEntry{"match.json", []byte(m)})
		_, err := check(t, b, 0)
		wantCode(t, err, "names_not_allowed")
	}
}

func TestAnalysisArchive_ZuGrossEntpackt(t *testing.T) {
	// 401 MB Nullen packen sich auf wenige hundert KB.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("manifest.json")
	_, _ = w.Write([]byte(testManifest))
	w, _ = zw.Create("tracks.csv")
	chunk := make([]byte, 1<<20)
	for i := 0; i < 401; i++ {
		_, _ = w.Write(chunk)
	}
	_ = zw.Close()
	_, err := check(t, buf.Bytes(), 0)
	wantCode(t, err, "too_large_unpacked")
}

func TestAnalysisArchive_ZuGross(t *testing.T) {
	b := validAnalysis(t)
	_, err := checkAnalysisArchive(bytes.NewReader(b), analysisMaxArchive+1, 0)
	ae, ok := asArchiveError(err)
	if !ok || ae.status != 413 {
		t.Fatalf("err = %v, erwartet 413", err)
	}
}

// Change spielwerk-analyse-teile: Teileliste und Kamera-Abschnitte.

func partsManifest(parts string, frames int) []byte {
	return []byte(`{"format_version":1,"spielwerk_version":"0.9.0","created_at":"2026-12-17T20:00:00Z","video_frames":` +
		strconv.Itoa(frames) + `,"fps":25,"parts":` + parts + `}`)
}

func TestAnalysisArchive_TeileUndAbschnitte(t *testing.T) {
	b := buildZip(t,
		zipEntry{"manifest.json", partsManifest(`[{"video_id":1,"video_frames":60000},{"video_id":2,"video_frames":30000}]`, 90000)},
		zipEntry{"segments.json", []byte(`{"segments":[]}`)},
		zipEntry{"cam1/calibration.json", []byte(`{}`)},
		zipEntry{"cam1/scoreboard.json", []byte(`{}`)},
	)
	// die Länge zählt für das erste Video: 60000 Bilder bei 25 fps = 2400 s
	info, err := check(t, b, 2400)
	if err != nil {
		t.Fatalf("gültiges Archiv aus zwei Videos abgelehnt: %v", err)
	}
	if len(info.Manifest.Parts) != 2 || info.Manifest.Parts[1].VideoID != 2 {
		t.Errorf("parts = %+v", info.Manifest.Parts)
	}
	_, err = check(t, b, 3600)
	wantCode(t, err, "video_mismatch")
}

func TestAnalysisArchive_TeileFehlerhaft(t *testing.T) {
	for _, tc := range []struct{ name, parts string }{
		{"ein Teil", `[{"video_id":1,"video_frames":90000}]`},
		{"Summe", `[{"video_id":1,"video_frames":60000},{"video_id":2,"video_frames":20000}]`},
		{"doppelt", `[{"video_id":1,"video_frames":60000},{"video_id":1,"video_frames":30000}]`},
		{"ohne Video", `[{"video_id":0,"video_frames":60000},{"video_id":2,"video_frames":30000}]`},
	} {
		_, err := check(t, buildZip(t, zipEntry{"manifest.json", partsManifest(tc.parts, 90000)}), 0)
		if ae, ok := asArchiveError(err); !ok || ae.code != "parts_mismatch" {
			t.Errorf("%s: err = %v", tc.name, err)
		}
	}
}

func TestAnalysisArchive_AbschnittNamen(t *testing.T) {
	for _, ok := range []string{"cam1/calibration.json", "cam12/keyframes.json", "cam3/annotations.json", "segments.json"} {
		if !allowedAnalysisFile(ok) {
			t.Errorf("%s abgelehnt", ok)
		}
	}
	for _, bad := range []string{"cam0/calibration.json", "cam01/calibration.json", "cam100/calibration.json", "cam1/poses.csv", "cam/calibration.json", "cam1/x/calibration.json"} {
		if allowedAnalysisFile(bad) {
			t.Errorf("%s erlaubt", bad)
		}
	}
}
