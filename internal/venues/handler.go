package venues

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/UlrichFrank/teamwerk-oss/internal/background"
	appdb "github.com/UlrichFrank/teamwerk-oss/internal/db"
	"github.com/UlrichFrank/teamwerk-oss/internal/httpcache"
	"github.com/UlrichFrank/teamwerk-oss/internal/httpx"
	"github.com/UlrichFrank/teamwerk-oss/internal/hub"
)

type Handler struct {
	db  *sql.DB
	hub *hub.EventHub
	geo Geocoder // nil = kein Geocoding (Tests, GEOCODER_URL=off)

	backfillRunning atomic.Bool
}

func NewHandler(db *sql.DB, h *hub.EventHub) *Handler { return &Handler{db: db, hub: h} }

// WithGeocoder schaltet das Ermitteln fehlender Koordinaten beim Speichern ein.
func (h *Handler) WithGeocoder(g Geocoder) *Handler {
	h.geo = g
	return h
}

type Venue struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Street      string   `json:"street"`
	City        string   `json:"city"`
	PostalCode  string   `json:"postal_code"`
	Country     string   `json:"country"`
	Note        string   `json:"note"`
	IsHomeVenue bool     `json:"is_home_venue"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
}

// venueRequest ist der Rumpf von Create und Update. Latitude/Longitude sind
// beide gesetzt (von Hand gepflegt) oder beide null (ermitteln lassen).
type venueRequest struct {
	Name        string   `json:"name"`
	Street      string   `json:"street"`
	City        string   `json:"city"`
	PostalCode  string   `json:"postal_code"`
	Country     string   `json:"country"`
	Note        string   `json:"note"`
	IsHomeVenue bool     `json:"is_home_venue"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
}

// decodeVenueRequest liest und prüft den Rumpf; ok=false heißt, die Antwort
// (400) ist bereits geschrieben.
func decodeVenueRequest(w http.ResponseWriter, r *http.Request) (venueRequest, bool) {
	var req venueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return req, false
	}
	if req.Name == "" || req.Street == "" || req.City == "" || req.PostalCode == "" {
		http.Error(w, "name, street, city, postal_code required", http.StatusBadRequest)
		return req, false
	}
	if (req.Latitude == nil) != (req.Longitude == nil) ||
		(req.Latitude != nil && !ValidCoordinates(*req.Latitude, *req.Longitude)) {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_coordinates", nil)
		return req, false
	}
	if req.Country == "" {
		req.Country = "DE"
	}
	return req, true
}

func (req venueRequest) address() Address {
	return Address{Name: req.Name, Street: req.Street, PostalCode: req.PostalCode, City: req.City, Country: req.Country}
}

// geocode ermittelt Koordinaten, sofern ein Geocoder konfiguriert ist. Ohne
// Treffer bleiben sie null; der Kartenlink sucht dann wie bisher per Text.
func (h *Handler) geocode(ctx context.Context, a Address) (lat, lon sql.NullFloat64) {
	if h.geo == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	c, ok := h.geo.Geocode(ctx, a)
	if !ok {
		slog.Info("venues: keine Koordinaten gefunden", "name", a.Name, "postal_code", a.PostalCode)
		return
	}
	return sql.NullFloat64{Float64: c.Lat, Valid: true}, sql.NullFloat64{Float64: c.Lon, Valid: true}
}

func nullFloat(p *float64) sql.NullFloat64 {
	if p == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *p, Valid: true}
}

// GET /api/admin/venues
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, name, street, city, postal_code, country, note, is_home_venue, latitude, longitude
		 FROM venues ORDER BY is_home_venue DESC, name`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "venues List: %v\n", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []Venue{}
	for rows.Next() {
		var v Venue
		var lat, lon sql.NullFloat64
		rows.Scan(&v.ID, &v.Name, &v.Street, &v.City, &v.PostalCode, &v.Country, &v.Note, &v.IsHomeVenue, &lat, &lon)
		v.Latitude, v.Longitude = appdb.FloatPtr(lat), appdb.FloatPtr(lon)
		result = append(result, v)
	}
	// Referenzdaten: ETag/304-Revalidierung, kein geteilter max-age.
	httpcache.ServeJSON(w, r, "private, no-cache", result)
}

// POST /api/admin/venues
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeVenueRequest(w, r)
	if !ok {
		return
	}
	lat, lon := nullFloat(req.Latitude), nullFloat(req.Longitude)
	if !lat.Valid {
		lat, lon = h.geocode(r.Context(), req.address())
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	if req.IsHomeVenue {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE venues SET is_home_venue=0 WHERE is_home_venue=1`); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	res, err := tx.ExecContext(r.Context(),
		`INSERT INTO venues (name, street, city, postal_code, country, note, is_home_venue, latitude, longitude)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Name, req.Street, req.City, req.PostalCode, req.Country, req.Note, req.IsHomeVenue, lat, lon)
	if err != nil {
		fmt.Fprintf(os.Stderr, "venues Create: %v\n", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	id, _ := res.LastInsertId()
	// "venues" ist ein vereinsweites Referenzdaten-Topic (Spielstätten,
	// niederfrequent) → bewusst global (siehe scoped-live-updates).
	h.hub.Broadcast("venues")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"id": id})
}

// PUT /api/admin/venues/{id}
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	req, ok := decodeVenueRequest(w, r)
	if !ok {
		return
	}
	var cur venueRequest
	var curLat, curLon sql.NullFloat64
	err = h.db.QueryRowContext(r.Context(),
		`SELECT name, street, city, postal_code, country, latitude, longitude FROM venues WHERE id=?`, id).
		Scan(&cur.Name, &cur.Street, &cur.City, &cur.PostalCode, &cur.Country, &curLat, &curLon)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, fmt.Errorf("venues Update lookup: %w", err))
		return
	}
	lat, lon := nullFloat(req.Latitude), nullFloat(req.Longitude)
	// Neu ermitteln, wenn das Formular die Koordinaten leer schickt oder sich
	// die Adresse geändert hat, die Koordinaten aber noch die alten sind —
	// die zeigten sonst auf den früheren Ort.
	addrChanged := cur.address() != req.address()
	if !lat.Valid || (addrChanged && lat == curLat && lon == curLon) {
		lat, lon = h.geocode(r.Context(), req.address())
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	if req.IsHomeVenue {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE venues SET is_home_venue=0 WHERE is_home_venue=1 AND id != ?`, id); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	res, err := tx.ExecContext(r.Context(),
		`UPDATE venues SET name=?, street=?, city=?, postal_code=?, country=?, note=?, is_home_venue=?, latitude=?, longitude=? WHERE id=?`,
		req.Name, req.Street, req.City, req.PostalCode, req.Country, req.Note, req.IsHomeVenue, lat, lon, id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "venues Update: %v\n", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.hub.Broadcast("venues")
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/admin/venues/{id}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	res, err := h.db.ExecContext(r.Context(), `DELETE FROM venues WHERE id=?`, id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "venues Delete: %v\n", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	h.hub.Broadcast("venues")
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/venues/geocode — ermittelt im Hintergrund die Koordinaten aller
// Spielstätten, die noch keine haben (Bestand vor Migration 075, CSV-Import).
// Nominatim erlaubt eine Anfrage pro Sekunde; bei einer vollen BWHV-Hallenliste
// läuft das deshalb lange und meldet Zwischenstände per SSE "venues".
func (h *Handler) GeocodeMissing(w http.ResponseWriter, r *http.Request) {
	if h.geo == nil {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "geocoding_disabled", nil)
		return
	}
	var pending int
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM venues WHERE latitude IS NULL`).Scan(&pending); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, fmt.Errorf("venues GeocodeMissing: %w", err))
		return
	}
	if !h.backfillRunning.CompareAndSwap(false, true) {
		httpx.WriteError(w, r, http.StatusConflict, "geocoding_running", nil)
		return
	}
	background.Go("venues-geocode", func() {
		defer h.backfillRunning.Store(false)
		h.geocodeMissing(context.Background(), false, func() { h.hub.Broadcast("venues") })
	})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]any{"pending": pending})
}

// AutoGeocode ermittelt nach dem Serverstart im Hintergrund die Koordinaten
// aller Spielstätten, die noch keine haben und noch nie versucht wurden
// (geocoded_at IS NULL). So braucht nach einem Deploy niemand die Aktion
// „Koordinaten ermitteln“ auszulösen, damit der Apple-Kartenlink sicher führt.
func (h *Handler) AutoGeocode(ctx context.Context) {
	if h.geo == nil || !h.backfillRunning.CompareAndSwap(false, true) {
		return
	}
	background.Go("venues-geocode-auto", func() {
		defer h.backfillRunning.Store(false)
		h.geocodeMissing(ctx, true, func() { h.hub.Broadcast("venues") })
	})
}

// geocodeMissing arbeitet die Orte ohne Koordinaten ab; Orte mit anstehenden
// Terminen zuerst, damit die gebrauchten Links bald stimmen. onlyUntried
// lässt Orte aus, die schon einmal ohne Treffer versucht wurden (Start-
// Nachtrag); die Admin-Aktion versucht alle erneut.
func (h *Handler) geocodeMissing(ctx context.Context, onlyUntried bool, notify func()) {
	where := `latitude IS NULL`
	if onlyUntried {
		where += ` AND geocoded_at IS NULL`
	}
	rows, err := h.db.QueryContext(ctx,
		`SELECT id, name, street, postal_code, city, country FROM venues v WHERE `+where+`
		 ORDER BY is_home_venue DESC,
		   EXISTS (SELECT 1 FROM games g WHERE g.venue_id = v.id AND date(g.date) >= date('now')) DESC,
		   EXISTS (SELECT 1 FROM training_sessions ts WHERE ts.venue_id = v.id AND date(ts.date) >= date('now')) DESC,
		   EXISTS (SELECT 1 FROM bwhv_games b WHERE v.hall_number IS NOT NULL AND b.hall_number = CAST(v.hall_number AS TEXT)
		                                       AND date(b.date) >= date('now')) DESC,
		   id`)
	if err != nil {
		slog.Error("venues geocode: lookup", "err", err)
		return
	}
	type item struct {
		id   int
		addr Address
	}
	var todo []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.addr.Name, &it.addr.Street, &it.addr.PostalCode, &it.addr.City, &it.addr.Country); err == nil {
			todo = append(todo, it)
		}
	}
	rows.Close()

	found := 0
	for _, it := range todo {
		if ctx.Err() != nil {
			return
		}
		lat, lon := h.geocode(ctx, it.addr)
		if !lat.Valid {
			if ctx.Err() == nil {
				if _, err := h.db.ExecContext(ctx,
					`UPDATE venues SET geocoded_at = CURRENT_TIMESTAMP WHERE id = ? AND latitude IS NULL`, it.id); err != nil {
					slog.Error("venues geocode: mark", "id", it.id, "err", err)
				}
			}
			continue
		}
		// Nur übernehmen, wenn in der Zwischenzeit niemand Adresse oder
		// Koordinaten geändert hat.
		res, err := h.db.ExecContext(ctx,
			`UPDATE venues SET latitude=?, longitude=?, geocoded_at=CURRENT_TIMESTAMP
			 WHERE id=? AND latitude IS NULL AND name=? AND street=? AND postal_code=? AND city=?`,
			lat, lon, it.id, it.addr.Name, it.addr.Street, it.addr.PostalCode, it.addr.City)
		if err != nil {
			slog.Error("venues geocode: update", "id", it.id, "err", err)
			continue
		}
		if n, _ := res.RowsAffected(); n > 0 {
			found++
			if found%20 == 0 {
				notify()
			}
		}
	}
	slog.Info("venues geocode: fertig", "geprueft", len(todo), "gefunden", found)
	notify()
}

type importError struct {
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

type importResult struct {
	Imported int           `json:"imported"`
	Updated  int           `json:"updated"`
	Skipped  int           `json:"skipped"`
	Errors   []importError `json:"errors"`

	// Hallennummer-Backfill (H4A-Import, design.md §5): assigned = erfolgreich
	// gesetzte hall_number (Insert oder Update); ambiguous = Anzahl distinkter
	// (Name,Ort,Straße)-Adressen mit >1 unterschiedlicher Nummer in der CSV
	// (BWHV-Datenfehler, z.B. Lindenbühlhalle Talbach); unmatched = Zeile mit
	// eindeutiger Nummer, die aber keinem Venue exakt per (Name,Ort,Straße)
	// zugeordnet werden konnte (Namens-/Ortstreffer mit abweichender Straße,
	// oder Nummer bereits an ein anderes Venue vergeben — Partial-Unique-Index).
	HallNumbersAssigned  int `json:"hall_numbers_assigned"`
	HallNumbersAmbiguous int `json:"hall_numbers_ambiguous"`
	HallNumbersUnmatched int `json:"hall_numbers_unmatched"`
}

// isUniqueViolation erkennt SQLite-UNIQUE-Constraint-Verletzungen (z.B. der
// Partial-Unique-Index auf venues.hall_number). Treiber-agnostischer
// Fehlertext-Match, weil modernc/sqlite keine typisierten Constraint-Errors
// exportiert (gleiches Muster wie internal/matchreports/create.go).
func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// POST /api/admin/venues/import
func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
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

	// Skip until header row (first cell == "Name" after stripping BOM)
	headerFound := false
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(row) == 0 {
			continue
		}
		if strings.TrimPrefix(strings.TrimSpace(row[0]), "\xEF\xBB\xBF") == "Name" {
			headerFound = true
			break
		}
	}
	if !headerFound {
		http.Error(w, "header row not found", http.StatusBadRequest)
		return
	}

	type venueRow struct {
		name, street, postalCode, city, note string
		hallNumber                           int
		hasHallNumber                        bool // row[1] war eine gültige Zahl
	}

	var rows []venueRow
	result := importResult{Errors: []importError{}}
	lineNum := 4 // 3 preamble lines + header = line 4 is first data line

	for {
		row, err := reader.Read()
		lineNum++
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, importError{Line: lineNum, Reason: err.Error()})
			continue
		}
		if len(row) == 0 {
			continue
		}
		name := strings.TrimSpace(row[0])
		if name == "" {
			result.Errors = append(result.Errors, importError{Line: lineNum, Reason: "kein Name"})
			result.Skipped++
			continue
		}
		vr := venueRow{name: name}
		// row[1] = Nummer (Hallennummer). Nicht-numerisch oder leer → keine
		// Nummer für diese Zeile (bewusst kein Fehler, BWHV-Liste hat auch
		// Zeilen ohne Nummer).
		if len(row) > 1 {
			if n, convErr := strconv.Atoi(strings.TrimSpace(row[1])); convErr == nil {
				vr.hallNumber = n
				vr.hasHallNumber = true
			}
		}
		if len(row) > 2 {
			vr.street = strings.TrimSpace(row[2])
		}
		if len(row) > 3 {
			vr.postalCode = strings.TrimSpace(row[3])
		}
		if len(row) > 4 {
			vr.city = strings.TrimSpace(row[4])
		}
		if len(row) > 5 {
			vr.note = strings.TrimSpace(row[5])
		}
		if len(row) > 6 && strings.TrimSpace(row[6]) != "" {
			extra := strings.TrimSpace(row[6])
			if vr.note != "" {
				vr.note += " — " + extra
			} else {
				vr.note = extra
			}
		}
		rows = append(rows, vr)
	}

	// Pre-Pass (design.md §5): Hallenlisten-Zeilen nach (Name, Ort, Straße)
	// gruppieren. Trägt eine Adresse mehr als eine distinkte Hallennummer,
	// ist das ein BWHV-Datenfehler (z.B. „Lindenbühlhalle, Talbach, Talheimer
	// Straße" → 1018 UND 1066) — für alle Zeilen dieser Adresse bleibt
	// hall_number NULL, egal welche Nummer einzeln dastünde.
	type addrKey struct{ name, city, street string }
	numbersByAddr := make(map[addrKey]map[int]bool)
	for _, vr := range rows {
		if !vr.hasHallNumber {
			continue
		}
		k := addrKey{vr.name, vr.city, vr.street}
		if numbersByAddr[k] == nil {
			numbersByAddr[k] = make(map[int]bool)
		}
		numbersByAddr[k][vr.hallNumber] = true
	}
	ambiguousAddr := make(map[addrKey]bool)
	for k, nums := range numbersByAddr {
		if len(nums) > 1 {
			ambiguousAddr[k] = true
		}
	}
	result.HallNumbersAmbiguous = len(ambiguousAddr)

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	for _, vr := range rows {
		// Nummer nur verwenden, wenn sie geparst und ihre Adresse nicht
		// mehrdeutig ist.
		useHallNumber := vr.hasHallNumber && !ambiguousAddr[addrKey{vr.name, vr.city, vr.street}]

		var existingID int
		var existingStreet string
		var existingHallNumber sql.NullInt64
		err := tx.QueryRowContext(r.Context(),
			`SELECT id, street, hall_number FROM venues WHERE name = ? AND city = ?`,
			vr.name, vr.city).Scan(&existingID, &existingStreet, &existingHallNumber)
		if err == sql.ErrNoRows {
			var hallParam sql.NullInt64
			if useHallNumber {
				hallParam = sql.NullInt64{Int64: int64(vr.hallNumber), Valid: true}
			}
			numberAssigned := false
			_, err = tx.ExecContext(r.Context(),
				`INSERT INTO venues (name, street, city, postal_code, country, note, is_home_venue, hall_number)
				 VALUES (?, ?, ?, ?, 'DE', ?, 0, ?)`,
				vr.name, vr.street, vr.city, vr.postalCode, vr.note, hallParam)
			if err == nil {
				numberAssigned = hallParam.Valid
			} else if useHallNumber && isUniqueViolation(err) {
				// Nummer ist bereits an ein anderes Venue vergeben (CSV-
				// Datenfehler, z.B. exakte Dublette wie 5044) → Venue ohne
				// Nummer anlegen statt den ganzen Import zu brechen.
				_, err = tx.ExecContext(r.Context(),
					`INSERT INTO venues (name, street, city, postal_code, country, note, is_home_venue, hall_number)
					 VALUES (?, ?, ?, ?, 'DE', ?, 0, NULL)`,
					vr.name, vr.street, vr.city, vr.postalCode, vr.note)
				if err == nil {
					result.HallNumbersUnmatched++
				}
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "venues Import insert: %v\n", err)
				result.Skipped++
				continue
			}
			result.Imported++
			if numberAssigned {
				result.HallNumbersAssigned++
			}
		} else if err != nil {
			fmt.Fprintf(os.Stderr, "venues Import lookup: %v\n", err)
			result.Skipped++
		} else {
			_, err = tx.ExecContext(r.Context(),
				`UPDATE venues SET
				   latitude  = CASE WHEN street = ? AND postal_code = ? THEN latitude ELSE NULL END,
				   longitude = CASE WHEN street = ? AND postal_code = ? THEN longitude ELSE NULL END,
				   geocoded_at = CASE WHEN street = ? AND postal_code = ? THEN geocoded_at ELSE NULL END,
				   street=?, postal_code=?, note=? WHERE id=?`,
				vr.street, vr.postalCode, vr.street, vr.postalCode, vr.street, vr.postalCode,
				vr.street, vr.postalCode, vr.note, existingID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "venues Import update: %v\n", err)
				result.Skipped++
				continue
			}
			result.Updated++

			if useHallNumber {
				switch {
				case existingHallNumber.Valid:
					// hall_number bereits gesetzt (frühere Zuordnung) →
					// nichts zu tun, kein erneuter Backfill nötig.
				case strings.TrimSpace(existingStreet) != vr.street:
					// (Name,Ort) getroffen, aber Straße weicht ab → nicht die
					// per (Name,Ort,Straße) gemeinte Adresse; Nummer nicht
					// zuordnen, um nicht das falsche gleichnamige Venue zu
					// nummerieren.
					result.HallNumbersUnmatched++
				default:
					_, hnErr := tx.ExecContext(r.Context(),
						`UPDATE venues SET hall_number=? WHERE id=?`, vr.hallNumber, existingID)
					switch {
					case hnErr == nil:
						result.HallNumbersAssigned++
					case isUniqueViolation(hnErr):
						// Nummer bereits an ein anderes Venue vergeben.
						result.HallNumbersUnmatched++
					default:
						fmt.Fprintf(os.Stderr, "venues Import hall_number backfill: %v\n", hnErr)
					}
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.hub.Broadcast("venues")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// DELETE /api/admin/venues
func (h *Handler) DeleteAll(w http.ResponseWriter, r *http.Request) {
	if _, err := h.db.ExecContext(r.Context(), `DELETE FROM venues WHERE is_home_venue = 0`); err != nil {
		fmt.Fprintf(os.Stderr, "venues DeleteAll: %v\n", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.hub.Broadcast("venues")
	w.WriteHeader(http.StatusNoContent)
}
