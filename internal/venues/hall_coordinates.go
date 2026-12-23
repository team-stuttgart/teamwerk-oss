package venues

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Coordinates ist ein WGS84-Punkt.
type Coordinates struct {
	Lat float64
	Lon float64
}

// Address ist die Adresse einer Spielstätte; eine Änderung macht deren
// Koordinaten ungültig.
type Address struct {
	Name       string
	Street     string
	PostalCode string
	City       string
	Country    string
}

// ValidCoordinates prüft den Wertebereich und schließt den Nullpunkt aus, den
// ein leeres Formularfeld sonst als „Koordinaten“ speichern würde.
func ValidCoordinates(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180 && !(lat == 0 && lon == 0)
}

// Herkunft der Koordinaten einer Spielstätte (venues.coordinates_source).
// Der Server ermittelt keine Koordinaten mehr selbst (Nominatim lieferte für
// viele Hallen nur die Straßenmitte, bis 1,3 km daneben): sie kommen aus der
// offline erstellten Hallenliste oder werden im Formular eingetragen.
const (
	SourceManual   = "manual"    // im Formular gepflegt, wird nie überschrieben
	SourceHallList = "hall_list" // hall_coordinates (offline ermittelt)
	SourceGeocoder = "geocoder"  // Bestand: früher von Nominatim ermittelt
	sourceLegacy   = "legacy"    // Bestand vor Migration 082, Herkunft unbekannt
)

// execQuerier ist *sql.DB oder *sql.Tx.
type execQuerier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// sameStreet vergleicht Straßenangaben tolerant: „Lindenstr. 7“ und
// „Lindenstraße 7“ sind dieselbe Adresse. Hallenliste und Vereins-CSV
// schreiben Straßen nicht immer gleich.
func sameStreet(a, b string) bool {
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.NewReplacer("straße", "str", "strasse", "str", "str.", "str", " ", "", "-", "", ".", "").Replace(s)
		return s
	}
	return norm(a) == norm(b)
}

// hallCoordinates liefert den offline ermittelten Punkt einer Halle, sofern er
// für genau diese Adresse bestimmt wurde.
func hallCoordinates(ctx context.Context, q execQuerier, hallNumber sql.NullInt64, a Address) (Coordinates, bool) {
	if !hallNumber.Valid {
		return Coordinates{}, false
	}
	var c Coordinates
	var street string
	err := q.QueryRowContext(ctx,
		`SELECT street, latitude, longitude FROM hall_coordinates WHERE hall_number = ? AND postal_code = ?`,
		hallNumber.Int64, strings.TrimSpace(a.PostalCode)).Scan(&street, &c.Lat, &c.Lon)
	if err != nil || !sameStreet(street, a.Street) {
		return Coordinates{}, false
	}
	return c, true
}

// applyHallCoordinates überträgt hall_coordinates auf alle Spielstätten mit
// passender Hallennummer und Adresse. Von Hand gepflegte Koordinaten bleiben
// unberührt; protected zählt die, bei denen der Hallenpunkt abweicht.
func applyHallCoordinates(ctx context.Context, q execQuerier) (applied, protected int, err error) {
	rows, err := q.QueryContext(ctx, `
		SELECT v.id, v.street, hc.street, hc.latitude, hc.longitude,
		       v.latitude, v.longitude, COALESCE(v.coordinates_source, '')
		FROM venues v JOIN hall_coordinates hc
		  ON hc.hall_number = v.hall_number AND hc.postal_code = TRIM(v.postal_code)`)
	if err != nil {
		return 0, 0, fmt.Errorf("apply hall coordinates: %w", err)
	}
	type update struct {
		id       int
		lat, lon float64
	}
	var todo []update
	for rows.Next() {
		var u update
		var venueStreet, hallStreet, source string
		var curLat, curLon sql.NullFloat64
		if err := rows.Scan(&u.id, &venueStreet, &hallStreet, &u.lat, &u.lon, &curLat, &curLon, &source); err != nil {
			rows.Close()
			return 0, 0, fmt.Errorf("apply hall coordinates: %w", err)
		}
		same := curLat.Valid && curLat.Float64 == u.lat && curLon.Float64 == u.lon
		switch {
		case !sameStreet(venueStreet, hallStreet), same && source == SourceHallList:
		case curLat.Valid && source == SourceManual:
			if !same {
				protected++
			}
		default:
			todo = append(todo, u)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, 0, fmt.Errorf("apply hall coordinates: %w", err)
	}
	for _, u := range todo {
		if _, err := q.ExecContext(ctx,
			`UPDATE venues SET latitude = ?, longitude = ?, coordinates_source = ?, geocoded_at = CURRENT_TIMESTAMP WHERE id = ?`,
			u.lat, u.lon, SourceHallList, u.id); err != nil {
			return 0, 0, fmt.Errorf("apply hall coordinates: %w", err)
		}
	}
	return len(todo), protected, nil
}

type coordinatesImportResult struct {
	Stored    int           `json:"stored"`    // Zeilen in hall_coordinates geschrieben
	Skipped   int           `json:"skipped"`   // ohne Koordinaten oder ungültig
	Applied   int           `json:"applied"`   // Spielstätten mit neuen Koordinaten
	Protected int           `json:"protected"` // von Hand gepflegt, abweichend, nicht ersetzt
	Review    int           `json:"review"`    // laut Datei „prüfen“
	Errors    []importError `json:"errors"`
}

// coordinateColumns sind die Spalten der geo-Ausgabe (hallen-koordinaten.csv),
// die der Import braucht; die übrigen werden ignoriert.
var coordinateColumns = []string{"nummer", "strasse", "plz", "lat", "lon"}

// POST /api/venues/coordinates/import — liest die Ausgabe von
// `geo -hallen` (CSV mit Kopfzeile nummer,name,plz,ort,strasse,lat,lon,
// quelle,genauigkeit,…,pruefen,…), speichert sie je Hallennummer und überträgt
// sie auf die passenden Spielstätten.
func (h *Handler) ImportCoordinates(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	header, err := reader.Read()
	if err != nil {
		http.Error(w, "header row not found", http.StatusBadRequest)
		return
	}
	col := map[string]int{}
	for i, name := range header {
		col[strings.ToLower(strings.TrimPrefix(strings.TrimSpace(name), "\xEF\xBB\xBF"))] = i
	}
	for _, c := range coordinateColumns {
		if _, ok := col[c]; !ok {
			httpx.WriteError(w, r, http.StatusBadRequest, "missing_column", fmt.Errorf("column %q missing", c))
			return
		}
	}
	field := func(row []string, name string) string {
		if i, ok := col[name]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}

	result := coordinatesImportResult{Errors: []importError{}}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	for line := 2; ; line++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, importError{Line: line, Reason: err.Error()})
			result.Skipped++
			continue
		}
		number, errN := strconv.Atoi(field(row, "nummer"))
		lat, errLat := strconv.ParseFloat(field(row, "lat"), 64)
		lon, errLon := strconv.ParseFloat(field(row, "lon"), 64)
		switch {
		case field(row, "lat") == "" && field(row, "lon") == "":
			result.Skipped++ // geo hat keinen Treffer im Ort gefunden
			continue
		case errN != nil || number <= 0:
			result.Errors = append(result.Errors, importError{Line: line, Reason: "ungültige Hallennummer"})
			result.Skipped++
			continue
		case errLat != nil || errLon != nil || !ValidCoordinates(lat, lon):
			result.Errors = append(result.Errors, importError{Line: line, Reason: "ungültige Koordinaten"})
			result.Skipped++
			continue
		}
		review := field(row, "pruefen") == "ja"
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO hall_coordinates (hall_number, street, postal_code, latitude, longitude, source, precision, needs_review)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (hall_number) DO UPDATE SET street = excluded.street, postal_code = excluded.postal_code,
			  latitude = excluded.latitude, longitude = excluded.longitude, source = excluded.source,
			  precision = excluded.precision, needs_review = excluded.needs_review, imported_at = CURRENT_TIMESTAMP`,
			number, field(row, "strasse"), field(row, "plz"), lat, lon,
			field(row, "quelle"), field(row, "genauigkeit"), review); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, fmt.Errorf("venues ImportCoordinates: %w", err))
			return
		}
		result.Stored++
		if review {
			result.Review++
		}
	}

	result.Applied, result.Protected, err = applyHallCoordinates(r.Context(), tx)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.hub.Broadcast("venues")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
