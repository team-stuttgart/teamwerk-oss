package videos

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
)

// Prüfung des Analyse-Archivs aus SpielWERK (Change spielwerk-analyse). Der
// Server vertraut nur dem Inhalt: ZIP-Signatur, feste Namensliste, Grenzen für
// Archiv- und entpackte Größe, Manifest und keine Namen in match.json. Die
// Namensliste steht identisch in spielwerk-oss (crates/library, ANALYSIS_FILES);
// wer sie erweitert, erweitert beide Seiten.

const (
	// analysisMaxArchive begrenzt den Body (Testspiel 60 min: 21 MB).
	analysisMaxArchive = 100 << 20
	// analysisMaxUnpacked begrenzt die Summe der entpackten Größen (Zip-Bombe).
	analysisMaxUnpacked = 400 << 20
	// analysisFormatVersion ist die einzige angenommene format_version.
	analysisFormatVersion = 1
	// analysisMaxLengthDiff: so weit (Sekunden) darf die Videolänge aus dem
	// Manifest von videos.duration_sec abweichen.
	analysisMaxLengthDiff = 2.0
	// analysisMaxParts begrenzt die Videos eines Spiels aus mehreren Teilen
	// (Change spielwerk-analyse-teile).
	analysisMaxParts = 20
)

// analysisFiles sind die Einträge, die ein Archiv enthalten darf. Keine
// Zwischenstände der Analyse (Erkennungen, Embeddings, Ziffernlesungen,
// Bildausschnitte) und nichts mit Namen (events.csv).
var analysisFiles = map[string]bool{
	"manifest.json":     true,
	"match.json":        true,
	"run.json":          true,
	"calibration.json":  true,
	"keyframes.json":    true,
	"annotations.json":  true,
	"teams.json":        true,
	"teams_colors.json": true,
	"tracks.csv":        true,
	"poses.csv":         true,
	"ball.csv":          true,
	"ball_sam3.csv":     true,
	"flights.json":      true,
	"scoreboard.csv":    true,
	"scoreboard.json":   true,
	"goals.json":        true,
	"phases.json":       true,
	"scenes.json":       true,
	"scene_edits.json":  true,
	"number_edits.json": true,
	"segments.json":     true,
}

var analysisStatsRe = regexp.MustCompile(`^stats/[a-z_]+\.csv$`)

// analysisSegmentRe: Kamera-Abschnitte eines Spiels aus mehreren Teilen, deren
// Kamera umgestellt wurde (cam1/ … cam99/), je mit eigener Vermessung und Tafel.
var analysisSegmentRe = regexp.MustCompile(`^cam[1-9][0-9]?/(calibration|keyframes|annotations|scoreboard)\.json$`)

// nameKeys dürfen in match.json nirgends vorkommen: die Aufstellung geht nur
// mit Seite, Rückennummer und Torwart-Kennzeichen hinaus.
var nameKeys = map[string]bool{"name": true, "first_name": true, "last_name": true, "member_id": true, "user_id": true}

func allowedAnalysisFile(name string) bool {
	return analysisFiles[name] || analysisStatsRe.MatchString(name) || analysisSegmentRe.MatchString(name)
}

// analysisManifest ist manifest.json im Archiv.
type analysisManifest struct {
	FormatVersion    int     `json:"format_version"`
	SpielwerkVersion string  `json:"spielwerk_version"`
	CreatedAt        string  `json:"created_at"`
	VideoFrames      int64   `json:"video_frames"`
	FPS              float64 `json:"fps"`
	// Parts: ein Spiel aus mehreren Videos (Change spielwerk-analyse-teile),
	// die Videos in Reihenfolge; die Analyse liegt am ersten. Leer bei einem Video.
	Parts []analysisPart `json:"parts,omitempty"`
}

// analysisPart ist ein Video eines Spiels aus mehreren Teilen.
type analysisPart struct {
	VideoID     int   `json:"video_id"`
	VideoFrames int64 `json:"video_frames"`
}

// analysisInfo ist das Ergebnis einer erfolgreichen Prüfung.
type analysisInfo struct {
	Unpacked int64
	Manifest analysisManifest
}

// archiveError trägt Status und Fehlercode für die Antwort.
type archiveError struct {
	status int
	code   string
	detail string
}

func (e *archiveError) Error() string { return e.code + ": " + e.detail }

func badArchive(code, detail string) error {
	return &archiveError{status: http.StatusBadRequest, code: code, detail: detail}
}

// checkAnalysisArchive prüft das Archiv r (Größe size). durationSec ist die
// Länge des Videos (0 = unbekannt, dann kein Längenabgleich).
func checkAnalysisArchive(r io.ReaderAt, size int64, durationSec int64) (analysisInfo, error) {
	var info analysisInfo
	if size > analysisMaxArchive {
		return info, &archiveError{status: http.StatusRequestEntityTooLarge, code: "too_large", detail: "Archiv größer als 100 MB"}
	}
	var sig [4]byte
	if _, err := r.ReadAt(sig[:], 0); err != nil || string(sig[:]) != "PK\x03\x04" {
		return info, badArchive("invalid_archive", "kein ZIP-Archiv")
	}
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return info, badArchive("invalid_archive", "ZIP nicht lesbar")
	}

	seen := map[string]bool{}
	var declared uint64
	for _, f := range zr.File {
		name := f.Name
		if strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || strings.Contains(name, "..") {
			return info, badArchive("invalid_entry", "Pfad im Archiv: "+name)
		}
		if !allowedAnalysisFile(name) {
			return info, badArchive("invalid_entry", "nicht erlaubter Eintrag: "+name)
		}
		if !f.Mode().IsRegular() {
			return info, badArchive("invalid_entry", "kein normaler Eintrag: "+name)
		}
		if f.Method != zip.Store && f.Method != zip.Deflate {
			return info, badArchive("invalid_entry", "unbekannte Kompression: "+name)
		}
		if seen[name] {
			return info, badArchive("invalid_entry", "doppelter Eintrag: "+name)
		}
		seen[name] = true
		declared += f.UncompressedSize64
		if declared > analysisMaxUnpacked {
			return info, badArchive("too_large_unpacked", "entpackt größer als 400 MB")
		}
	}
	if !seen["manifest.json"] {
		return info, badArchive("invalid_archive", "manifest.json fehlt")
	}

	// Jeden Eintrag tatsächlich lesen: die Größen im Zentralverzeichnis kann
	// ein Archiv fälschen, gezählt wird, was beim Entpacken herauskommt.
	var total int64
	for _, f := range zr.File {
		budget := int64(analysisMaxUnpacked) - total
		var keep []byte
		n, err := readEntry(f, budget, f.Name == "manifest.json" || f.Name == "match.json", &keep)
		if err != nil {
			return info, err
		}
		total += n
		switch f.Name {
		case "manifest.json":
			if err := json.Unmarshal(keep, &info.Manifest); err != nil {
				return info, badArchive("invalid_manifest", "manifest.json nicht lesbar")
			}
		case "match.json":
			if err := checkNoNames(keep); err != nil {
				return info, err
			}
		}
	}
	info.Unpacked = total

	m := info.Manifest
	if m.FormatVersion != analysisFormatVersion {
		return info, badArchive("unsupported_format", "format_version nicht unterstützt")
	}
	if v := strings.TrimSpace(m.SpielwerkVersion); v == "" || len(v) > 64 {
		return info, badArchive("invalid_manifest", "spielwerk_version fehlt")
	}
	if m.VideoFrames <= 0 || m.FPS <= 0 || m.FPS > 1000 {
		return info, badArchive("invalid_manifest", "video_frames/fps fehlen")
	}
	frames := m.VideoFrames
	if len(m.Parts) > 0 {
		if err := checkParts(m); err != nil {
			return info, err
		}
		// die übrigen Teile prüft der Handler gegen ihre Videos
		frames = m.Parts[0].VideoFrames
	}
	if durationSec > 0 {
		length := float64(frames) / m.FPS
		if math.Abs(length-float64(durationSec)) > analysisMaxLengthDiff {
			return info, badArchive("video_mismatch", "Videolänge passt nicht zum Video")
		}
	}
	return info, nil
}

// checkParts prüft die Teileliste für sich: mindestens zwei, verschiedene
// Videos, jedes mit Bildern, zusammen so viele Bilder wie die Analyse.
func checkParts(m analysisManifest) error {
	if len(m.Parts) < 2 || len(m.Parts) > analysisMaxParts {
		return badArchive("parts_mismatch", "zwei bis 20 Teile")
	}
	seen := map[int]bool{}
	var sum int64
	for _, p := range m.Parts {
		if p.VideoID <= 0 || p.VideoFrames <= 0 || seen[p.VideoID] {
			return badArchive("parts_mismatch", "Teile ohne Video, ohne Bilder oder doppelt")
		}
		seen[p.VideoID] = true
		sum += p.VideoFrames
	}
	if sum != m.VideoFrames {
		return badArchive("parts_mismatch", "Bilder der Teile ergeben nicht die Analyse")
	}
	return nil
}

// partLengthOK: passt die Länge eines Teils (Bilder, Bildrate) zur Videolänge?
// Ohne bekannte Länge (0) gilt sie als passend.
func partLengthOK(frames int64, fps float64, durationSec int64) bool {
	return durationSec <= 0 || math.Abs(float64(frames)/fps-float64(durationSec)) <= analysisMaxLengthDiff
}

// readEntry liest einen Eintrag höchstens bis budget Bytes; mit keep wird der
// Inhalt behalten (nur für die kleinen JSON-Dateien, höchstens 1 MB).
func readEntry(f *zip.File, budget int64, wantContent bool, keep *[]byte) (int64, error) {
	rc, err := f.Open()
	if err != nil {
		return 0, badArchive("invalid_archive", "Eintrag nicht lesbar: "+f.Name)
	}
	defer rc.Close()
	lr := &io.LimitedReader{R: rc, N: budget + 1}
	var n int64
	if wantContent {
		b, err := io.ReadAll(io.LimitReader(lr, 1<<20+1))
		if err != nil {
			return 0, badArchive("invalid_archive", "Eintrag nicht lesbar: "+f.Name)
		}
		if len(b) > 1<<20 {
			return 0, badArchive("invalid_entry", "zu groß: "+f.Name)
		}
		*keep = b
		n = int64(len(b))
	} else {
		n, err = io.Copy(io.Discard, lr)
		if err != nil {
			return 0, badArchive("invalid_archive", "Eintrag nicht lesbar: "+f.Name)
		}
	}
	if n > budget {
		return 0, badArchive("too_large_unpacked", "entpackt größer als 400 MB")
	}
	return n, nil
}

// checkNoNames lehnt match.json ab, wenn irgendwo ein Namens- oder ID-Feld steht.
func checkNoNames(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return badArchive("invalid_entry", "match.json nicht lesbar")
	}
	if hasNameKey(v) {
		return badArchive("names_not_allowed", "match.json enthält Namen")
	}
	return nil
}

func hasNameKey(v any) bool {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if nameKeys[k] || hasNameKey(x) {
				return true
			}
		}
	case []any:
		for _, x := range t {
			if hasNameKey(x) {
				return true
			}
		}
	}
	return false
}

// asArchiveError liefert den archiveError hinter err, falls es einer ist.
func asArchiveError(err error) (*archiveError, bool) {
	var ae *archiveError
	ok := errors.As(err, &ae)
	return ae, ok
}
