package venues_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/venues"
)

// Der Apple-Karten-Link landet nur über Koordinaten sicher am Ziel (Apple stellt
// bei der Adresssuche die Hausnummer über die PLZ). Der Server ermittelt keine
// Koordinaten selbst: sie kommen aus dem Formular oder der Hallenliste
// (hall_coordinates_test.go). Diese Tests sichern das Formular: gepflegte Werte
// werden gespeichert, eine geänderte Adresse behält keine alten Koordinaten.

var bachtal = venues.Coordinates{Lat: 50.0716112, Lon: 9.727532}

func coordServer(t *testing.T, h *venues.Handler) *httptest.Server {
	t.Helper()
	return testutil.NewServer(t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth.RequirePermission(rights.Spielbetrieb, rights.Write))
			r.Get("/api/venues", h.List)
			r.Post("/api/venues", h.Create)
			r.Put("/api/venues/{id}", h.Update)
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

func TestVenues_Create_SpeichertGepflegteKoordinaten(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)

	id := createdID(t, testutil.Post(t, srv, "/api/venues", tok,
		hallBody(map[string]any{"latitude": bachtal.Lat, "longitude": bachtal.Lon})))
	lat, lon := venueCoords(t, database, id)
	if lat.Float64 != bachtal.Lat || lon.Float64 != bachtal.Lon {
		t.Fatalf("Koordinaten = %v,%v, want %v", lat, lon, bachtal)
	}
	if s := venueSource(t, database, id); s != venues.SourceManual {
		t.Errorf("Herkunft = %q, want manual", s)
	}

	// Die Liste liefert sie samt Herkunft an Kartenlink und Admin-Seite aus.
	res := testutil.Get(t, srv, "/api/venues", tok)
	defer res.Body.Close()
	var list []venues.Venue
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 1 || list[0].Latitude == nil || *list[0].Latitude != bachtal.Lat ||
		list[0].CoordinatesSource == nil || *list[0].CoordinatesSource != venues.SourceManual {
		t.Fatalf("GET /api/venues: %+v", list)
	}
}

func TestVenues_Create_OhneKoordinatenBleibtNull(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()))
	id := createdID(t, testutil.Post(t, srv, "/api/venues", vorstandToken(t, database), hallBody(nil)))
	if lat, _ := venueCoords(t, database, id); lat.Valid {
		t.Errorf("ohne Eingabe Koordinaten gespeichert: %v", lat)
	}
	if s := venueSource(t, database, id); s != "" {
		t.Errorf("Herkunft ohne Koordinaten = %q, want leer", s)
	}
}

func TestVenues_Create_UngueltigeKoordinaten400(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)

	for name, extra := range map[string]map[string]any{
		"nur Breite":         {"latitude": 50.07},
		"außerhalb":          {"latitude": 148.07, "longitude": 9.72},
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

func TestVenues_Update_NeueAdresseVerwirftAlteKoordinaten(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)

	// Alte Adresse mit alten Koordinaten (Nachbarbach); das Formular schickt sie
	// unverändert mit, ändert aber PLZ und Ort.
	id := insertVenue(t, database, `INSERT INTO venues (name, street, city, postal_code, latitude, longitude, coordinates_source)
		VALUES ('Sporthalle Bachtal', 'Lindenstraße 7', 'Nachbarbach', '54322', 50.0934158, 9.7042119, 'manual')`)
	path := "/api/venues/" + strconv.FormatInt(id, 10)

	put := testutil.Put(t, srv, path, tok, hallBody(map[string]any{"latitude": 50.0934158, "longitude": 9.7042119}))
	put.Body.Close()
	if put.StatusCode != http.StatusNoContent {
		t.Fatalf("Update: status %d, want 204", put.StatusCode)
	}
	if lat, _ := venueCoords(t, database, id); lat.Valid {
		t.Errorf("nach Adressänderung alte Koordinaten behalten: %v", lat)
	}

	// Gleiche Adresse, von Hand eingetragene Koordinaten → übernommen.
	put = testutil.Put(t, srv, path, tok, hallBody(map[string]any{"latitude": 50.1, "longitude": 8.7}))
	put.Body.Close()
	if lat, _ := venueCoords(t, database, id); lat.Float64 != 50.1 {
		t.Errorf("Handeintrag nicht übernommen: %v", lat.Float64)
	}
}

func TestVenues_Update_NotFound(t *testing.T) {
	database := testutil.NewDB(t)
	srv := coordServer(t, venues.NewHandler(database, hub.NewHub()))
	res := testutil.Put(t, srv, "/api/venues/9999", vorstandToken(t, database), hallBody(nil))
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d, want 404", res.StatusCode)
	}
}
