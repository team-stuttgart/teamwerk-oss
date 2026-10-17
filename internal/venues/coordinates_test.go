package venues_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/UlrichFrank/teamwerk-oss/internal/auth"
	"github.com/UlrichFrank/teamwerk-oss/internal/hub"
	"github.com/UlrichFrank/teamwerk-oss/internal/rights"
	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
	"github.com/UlrichFrank/teamwerk-oss/internal/venues"
	"github.com/go-chi/chi/v5"
)

// Der Apple-Karten-Link landet nur über Koordinaten sicher am Ziel (Apple stellt
// bei der Adresssuche die Hausnummer über die PLZ). Diese Tests sichern, dass
// eine Spielstätte ihre Koordinaten bekommt, von Hand gepflegte Werte Vorrang
// haben und eine geänderte Adresse keine alten Koordinaten behält.

var bachtal = venues.Coordinates{Lat: 48.0716112, Lon: 8.727532}

type stubGeocoder struct {
	mu    sync.Mutex
	calls []venues.Address
	hit   map[string]venues.Coordinates // nach PLZ
}

func (s *stubGeocoder) Geocode(_ context.Context, a venues.Address) (venues.Coordinates, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, a)
	c, ok := s.hit[a.PostalCode]
	return c, ok
}

func (s *stubGeocoder) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func coordServer(t *testing.T, h *venues.Handler) *httptest.Server {
	t.Helper()
	return testutil.NewServer(t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth.RequirePermission(rights.Spielbetrieb, rights.Write))
			r.Get("/api/venues", h.List)
			r.Post("/api/venues", h.Create)
			r.Put("/api/venues/{id}", h.Update)
			r.Post("/api/venues/geocode", h.GeocodeMissing)
		})
	})
}

func venueCoords(t *testing.T, database *sql.DB, id int64) (sql.NullFloat64, sql.NullFloat64) {
	t.Helper()
	var lat, lon sql.NullFloat64
	if err := database.QueryRow(`SELECT latitude, longitude FROM venues WHERE id=?`, id).Scan(&lat, &lon); err != nil {
		t.Fatalf("coords: %v", err)
	}
	return lat, lon
}

func hallBody(extra map[string]any) map[string]any {
	b := map[string]any{"name": "Sporthalle Bachtal", "street": "Lindenstraße 7", "postal_code": "54321", "city": "Musterbach"}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func createdID(t *testing.T, res *http.Response) int64 {
	t.Helper()
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("Create: status %d, want 201", res.StatusCode)
	}
	var out struct{ ID int64 }
	json.NewDecoder(res.Body).Decode(&out)
	return out.ID
}

func TestVenues_Create_ErmitteltKoordinaten(t *testing.T) {
	database := testutil.NewDB(t)
	geo := &stubGeocoder{hit: map[string]venues.Coordinates{"54321": bachtal}}
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()).WithGeocoder(geo))
	tok := vorstandToken(t, database)

	id := createdID(t, testutil.Post(t, srv, "/api/venues", tok, hallBody(nil)))
	lat, lon := venueCoords(t, database, id)
	if !lat.Valid || lat.Float64 != bachtal.Lat || lon.Float64 != bachtal.Lon {
		t.Fatalf("Koordinaten = %v,%v, want %v", lat, lon, bachtal)
	}

	// Die Liste liefert sie an den Kartenlink aus.
	res := testutil.Get(t, srv, "/api/venues", tok)
	defer res.Body.Close()
	var list []venues.Venue
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 1 || list[0].Latitude == nil || *list[0].Latitude != bachtal.Lat {
		t.Fatalf("GET /api/venues ohne Koordinaten: %+v", list)
	}
}

func TestVenues_Create_HandgepflegteKoordinatenHabenVorrang(t *testing.T) {
	database := testutil.NewDB(t)
	geo := &stubGeocoder{hit: map[string]venues.Coordinates{"54321": {Lat: 1, Lon: 1}}}
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()).WithGeocoder(geo))
	tok := vorstandToken(t, database)

	id := createdID(t, testutil.Post(t, srv, "/api/venues", tok,
		hallBody(map[string]any{"latitude": bachtal.Lat, "longitude": bachtal.Lon})))
	lat, _ := venueCoords(t, database, id)
	if lat.Float64 != bachtal.Lat {
		t.Errorf("latitude = %v, want %v", lat.Float64, bachtal.Lat)
	}
	if geo.count() != 0 {
		t.Errorf("Geocoder trotz gepflegter Koordinaten gefragt (%d×)", geo.count())
	}
}

func TestVenues_Create_OhneTrefferBleibtNull(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()).WithGeocoder(&stubGeocoder{}))
	tok := vorstandToken(t, database)

	id := createdID(t, testutil.Post(t, srv, "/api/venues", tok, hallBody(nil)))
	if lat, _ := venueCoords(t, database, id); lat.Valid {
		t.Errorf("ohne Treffer gespeichert: %v", lat)
	}
}

func TestVenues_Create_UngueltigeKoordinaten400(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)

	for name, extra := range map[string]map[string]any{
		"nur Breite":         {"latitude": 48.07},
		"außerhalb":          {"latitude": 148.07, "longitude": 8.72},
		"Nullpunkt (leeres)": {"latitude": 0, "longitude": 0},
	} {
		res := testutil.Post(t, srv, "/api/venues", tok, hallBody(extra))
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, res.StatusCode)
		}
	}
	var n int
	database.QueryRow(`SELECT COUNT(*) FROM venues`).Scan(&n)
	if n != 0 {
		t.Errorf("ungültige Koordinaten trotzdem gespeichert: %d Zeilen", n)
	}
}

func TestVenues_Update_NeueAdresseErmitteltNeu(t *testing.T) {
	database := testutil.NewDB(t)
	geo := &stubGeocoder{hit: map[string]venues.Coordinates{"54321": bachtal}}
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()).WithGeocoder(geo))
	tok := vorstandToken(t, database)

	// Alte Adresse mit alten Koordinaten (Nachbarbach), das Formular schickt sie
	// unverändert mit, ändert aber PLZ und Ort.
	res, err := database.Exec(`INSERT INTO venues (name, street, city, postal_code, latitude, longitude)
		VALUES ('Sporthalle Bachtal', 'Lindenstraße 7', 'Nachbarbach', '54322', 48.0934158, 8.7042119)`)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	path := "/api/venues/" + strconv.FormatInt(id, 10)

	put := testutil.Put(t, srv, path, tok, hallBody(map[string]any{"latitude": 48.0934158, "longitude": 8.7042119}))
	put.Body.Close()
	if put.StatusCode != http.StatusNoContent {
		t.Fatalf("Update: status %d, want 204", put.StatusCode)
	}
	if lat, _ := venueCoords(t, database, id); lat.Float64 != bachtal.Lat {
		t.Errorf("nach Adressänderung latitude = %v, want %v (neu ermittelt)", lat.Float64, bachtal.Lat)
	}

	// Gleiche Adresse, von Hand korrigierte Koordinaten → übernommen, kein Geocoding.
	before := geo.count()
	put = testutil.Put(t, srv, path, tok, hallBody(map[string]any{"latitude": 48.1, "longitude": 8.7}))
	put.Body.Close()
	if lat, _ := venueCoords(t, database, id); lat.Float64 != 48.1 {
		t.Errorf("Handkorrektur nicht übernommen: %v", lat.Float64)
	}
	if geo.count() != before {
		t.Errorf("Geocoder bei Handkorrektur gefragt")
	}
}

func TestVenues_Update_NotFound(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()).WithGeocoder(&stubGeocoder{}))
	res := testutil.Put(t, srv, "/api/venues/9999", vorstandToken(t, database), hallBody(nil))
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d, want 404", res.StatusCode)
	}
}

func TestVenues_GeocodeMissing_FuelltBestand(t *testing.T) {
	database := testutil.NewDB(t)
	if _, err := database.Exec(`INSERT INTO venues (name, street, city, postal_code, latitude, longitude) VALUES
		('Sporthalle Bachtal', 'Lindenstraße 7', 'Musterbach', '54321', NULL, NULL),
		('Unbekannt', 'Nirgendwo 1', 'Irgendwo', '99999', NULL, NULL),
		('Hat schon', 'Teststr. 1', 'Musterstadt', '10000', 48.7, 9.1)`); err != nil {
		t.Fatal(err)
	}
	geo := &stubGeocoder{hit: map[string]venues.Coordinates{"54321": bachtal}}
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()).WithGeocoder(geo))

	res := testutil.Post(t, srv, "/api/venues/geocode", vorstandToken(t, database), nil)
	defer res.Body.Close()
	if res.StatusCode != http.StatusAccepted {
		t.Fatalf("status %d, want 202", res.StatusCode)
	}
	var out struct{ Pending int }
	json.NewDecoder(res.Body).Decode(&out)
	if out.Pending != 2 {
		t.Errorf("pending = %d, want 2", out.Pending)
	}

	deadline := time.Now().Add(5 * time.Second)
	for geo.count() < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	var lat sql.NullFloat64
	for time.Now().Before(deadline) {
		database.QueryRow(`SELECT latitude FROM venues WHERE postal_code='54321'`).Scan(&lat)
		if lat.Valid {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if lat.Float64 != bachtal.Lat {
		t.Fatalf("Bachtal nicht nachgetragen: %v", lat)
	}
	if geo.count() != 2 {
		t.Errorf("Geocoder %d× gefragt, want 2 (Ort mit Koordinaten auslassen)", geo.count())
	}
}

func TestVenues_GeocodeMissing_OhneGeocoder503(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()))
	res := testutil.Post(t, srv, "/api/venues/geocode", vorstandToken(t, database), nil)
	res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503", res.StatusCode)
	}
}

func TestVenues_GeocodeMissing_OhneVereinsfunktion403(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()).WithGeocoder(&stubGeocoder{}))
	tok := testutil.Token(t, testutil.CreateUser(t, database, "standard"), "standard", nil)
	res := testutil.Post(t, srv, "/api/venues/geocode", tok, nil)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("Bedingung nicht erreicht")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Nach dem Deploy braucht niemand „Koordinaten ermitteln“ auszulösen: der
// Server trägt beim Start nach. Ein Ort ohne Treffer wird dabei markiert und
// beim nächsten Start nicht erneut an Nominatim geschickt.
func TestVenues_AutoGeocode_TraegtNachUndFragtNurEinmal(t *testing.T) {
	database := testutil.NewDB(t)
	if _, err := database.Exec(`INSERT INTO venues (name, street, city, postal_code) VALUES
		('Sporthalle Bachtal', 'Lindenstraße 7', 'Musterbach', '54321'),
		('Unbekannt', 'Nirgendwo 1', 'Irgendwo', '99999')`); err != nil {
		t.Fatal(err)
	}
	geo := &stubGeocoder{hit: map[string]venues.Coordinates{"54321": bachtal}}
	h := venues.NewHandler(database, hub.NewHub()).WithGeocoder(geo)

	h.AutoGeocode(context.Background())
	waitFor(t, func() bool {
		var n int
		database.QueryRow(`SELECT COUNT(*) FROM venues WHERE geocoded_at IS NOT NULL`).Scan(&n)
		return n == 2
	})
	var lat sql.NullFloat64
	database.QueryRow(`SELECT latitude FROM venues WHERE postal_code='54321'`).Scan(&lat)
	if lat.Float64 != bachtal.Lat {
		t.Fatalf("Bachtal nicht nachgetragen: %v", lat)
	}

	// Zweiter Start: nichts mehr offen, kein erneuter Versuch für „Unbekannt“.
	before := geo.count()
	h.AutoGeocode(context.Background())
	time.Sleep(200 * time.Millisecond)
	if geo.count() != before {
		t.Errorf("Ort ohne Treffer erneut abgefragt (%d → %d)", before, geo.count())
	}
}

func TestVenues_AutoGeocode_OhneGeocoderTutNichts(t *testing.T) {
	database := testutil.NewDB(t)
	database.Exec(`INSERT INTO venues (name, street, city, postal_code) VALUES ('Halle', 'Str. 1', 'Ort', '10000')`)
	venues.NewHandler(database, hub.NewHub()).AutoGeocode(context.Background())
	time.Sleep(100 * time.Millisecond)
	var n int
	database.QueryRow(`SELECT COUNT(*) FROM venues WHERE geocoded_at IS NOT NULL`).Scan(&n)
	if n != 0 {
		t.Errorf("ohne Geocoder markiert: %d", n)
	}
}
