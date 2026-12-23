package venues_test

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/venues"
)

// Offline ermittelte Hallen-Koordinaten (geo -hallen) sind neben dem Formular
// die einzige Quelle für Koordinaten. Diese Tests sichern Import, Übertragung
// auf die Spielstätten und die Verwendung beim Bearbeiten und beim
// Hallenlisten-Import; von Hand gepflegte Werte bleiben unberührt.

var stadion = venues.Coordinates{Lat: 50.070358, Lon: 9.726589}

func hallServer(t *testing.T, h *venues.Handler) *httptest.Server {
	t.Helper()
	return testutil.NewServer(t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth.RequirePermission(rights.Spielbetrieb, rights.Write))
			r.Get("/api/venues", h.List)
			r.Put("/api/venues/{id}", h.Update)
			r.Post("/api/venues/import", h.Import)
			r.Post("/api/venues/coordinates/import", h.ImportCoordinates)
		})
	})
}

// geoCSV ist die Ausgabe von `geo -hallen` (Kopfzeile wie dort).
func geoCSV(rows ...string) []byte {
	return []byte(strings.Join(append([]string{
		"nummer,name,plz,ort,strasse,lat,lon,quelle,genauigkeit,streuung_m,apple_adresse_abstand_m,pruefen,grund",
	}, rows...), "\n") + "\n")
}

const stadionRow = "4711,Stadion Bachtal,54321,Musterbach,Lindenstr. 7,50.070358,9.726589,Apple Name,Ort/POI,310,3600,ja,Quellen weichen ab"

type coordImport struct {
	Stored, Skipped, Applied, Protected, Review int
	Errors                                      []struct{ Line int }
}

func importCoordinates(t *testing.T, srv *httptest.Server, tok string, body []byte) coordImport {
	t.Helper()
	res := testutil.PostMultipart(t, srv, "/api/venues/coordinates/import", tok, "file", "hallen-koordinaten.csv", body)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("ImportCoordinates: status %d (%s)", res.StatusCode, b)
	}
	var out coordImport
	json.NewDecoder(res.Body).Decode(&out)
	return out
}

func insertVenue(t *testing.T, database *sql.DB, query string, args ...any) int64 {
	t.Helper()
	res, err := database.Exec(query, args...)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func venueSource(t *testing.T, database *sql.DB, id int64) string {
	t.Helper()
	var s sql.NullString
	database.QueryRow(`SELECT coordinates_source FROM venues WHERE id=?`, id).Scan(&s)
	return s.String
}

func TestVenues_ImportCoordinates_UebertraegtAufSpielstaetten(t *testing.T) {
	database := testutil.NewDB(t)
	// Nominatim-Straßenmitte: wird ersetzt. Schreibweise „Straße“ statt „Str.“.
	geocoded := insertVenue(t, database, `INSERT INTO venues (name, street, city, postal_code, hall_number, latitude, longitude, coordinates_source)
		VALUES ('Stadion Bachtal', 'Lindenstraße 7', 'Musterbach', '54321', 4711, 50.0712, 9.7254, 'geocoder')`)
	// Von Hand gepflegt: bleibt, wird als geschützt gezählt.
	manual := insertVenue(t, database, `INSERT INTO venues (name, street, city, postal_code, hall_number, latitude, longitude, coordinates_source)
		VALUES ('Halle 2', 'Am Bachtal 2', 'Musterbach', '54321', 4712, 50.1, 8.7, 'manual')`)
	// Andere Straße als in der Datei (umgezogen): nicht übertragen.
	moved := insertVenue(t, database, `INSERT INTO venues (name, street, city, postal_code, hall_number)
		VALUES ('Halle 3', 'Neue Straße 1', 'Musterbach', '54321', 4713)`)
	srv := hallServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)

	out := importCoordinates(t, srv, tok, geoCSV(
		stadionRow,
		"4712,Halle 2,54321,Musterbach,Am Bachtal 2,50.0716,9.7275,Apple Suche,Hausnummer,10,0,nein,",
		"4713,Halle 3,54321,Musterbach,Alte Straße 9,50.07,9.72,Apple Suche,Hausnummer,0,0,nein,",
		"4714,Ohne Treffer,54321,Musterbach,Irgendwo 1,,,,,,,ja,kein Treffer im Ort",
		"abc,Kaputt,54321,Musterbach,X 1,50.0,8.0,,,,,nein,",
		"4715,Nullpunkt,54321,Musterbach,X 1,0,0,,,,,nein,",
	))
	if out.Stored != 3 || out.Skipped != 3 || len(out.Errors) != 2 || out.Review != 1 {
		t.Errorf("stored/skipped/errors/review = %d/%d/%d/%d, want 3/3/2/1", out.Stored, out.Skipped, len(out.Errors), out.Review)
	}
	if out.Applied != 1 || out.Protected != 1 {
		t.Errorf("applied/protected = %d/%d, want 1/1", out.Applied, out.Protected)
	}
	if lat, lon := venueCoords(t, database, geocoded); lat.Float64 != stadion.Lat || lon.Float64 != stadion.Lon {
		t.Errorf("Stadion = %v,%v, want %v", lat, lon, stadion)
	}
	if s := venueSource(t, database, geocoded); s != venues.SourceHallList {
		t.Errorf("Herkunft = %q, want hall_list", s)
	}
	if lat, _ := venueCoords(t, database, manual); lat.Float64 != 50.1 {
		t.Errorf("Handpflege überschrieben: %v", lat)
	}
	if lat, _ := venueCoords(t, database, moved); lat.Valid {
		t.Errorf("Punkt einer anderen Adresse übertragen: %v", lat)
	}

	// Erneuter Import derselben Datei ändert nichts.
	if again := importCoordinates(t, srv, tok, geoCSV(stadionRow)); again.Applied != 0 {
		t.Errorf("zweiter Import applied = %d, want 0", again.Applied)
	}
}

func TestVenues_ImportCoordinates_FehlendeSpalte400(t *testing.T) {
	database := testutil.NewDB(t)
	srv := hallServer(t, venues.NewHandler(database, hub.NewHub()))
	res := testutil.PostMultipart(t, srv, "/api/venues/coordinates/import", vorstandToken(t, database),
		"file", "x.csv", []byte("nummer,plz,lat,lon\n4711,54321,50.07,9.72\n"))
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status %d, want 400", res.StatusCode)
	}
}

func TestVenues_ImportCoordinates_OhneVereinsfunktion403(t *testing.T) {
	database := testutil.NewDB(t)
	srv := hallServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := testutil.Token(t, testutil.CreateUser(t, database, "standard"), "standard", nil)
	res := testutil.PostMultipart(t, srv, "/api/venues/coordinates/import", tok, "file", "x.csv", geoCSV(stadionRow))
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
}

// Leert das Formular die Koordinaten, kommt der Punkt aus der Hallenliste
// zurück — vorausgesetzt, die Adresse passt noch.
func TestVenues_Update_LeereKoordinatenNehmenHallenpunkt(t *testing.T) {
	database := testutil.NewDB(t)
	srv := hallServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)
	importCoordinates(t, srv, tok, geoCSV(stadionRow))

	id := insertVenue(t, database, `INSERT INTO venues (name, street, city, postal_code, hall_number, latitude, longitude, coordinates_source)
		VALUES ('Stadion Bachtal', 'Lindenstr. 7', 'Musterbach', '54321', 4711, 50.1, 8.7, 'manual')`)
	path := "/api/venues/" + strconv.FormatInt(id, 10)
	body := map[string]any{"name": "Stadion Bachtal", "street": "Lindenstr. 7", "postal_code": "54321", "city": "Musterbach"}

	put := testutil.Put(t, srv, path, tok, body)
	put.Body.Close()
	if lat, _ := venueCoords(t, database, id); lat.Float64 != stadion.Lat {
		t.Errorf("nach Leeren latitude = %v, want Hallenpunkt %v", lat.Float64, stadion.Lat)
	}
	if s := venueSource(t, database, id); s != venues.SourceHallList {
		t.Errorf("Herkunft = %q, want hall_list", s)
	}

	// Andere Straße: der Hallenpunkt gilt nicht, die Koordinaten bleiben leer.
	body["street"] = "Am Bachtal 4"
	put = testutil.Put(t, srv, path, tok, body)
	put.Body.Close()
	if lat, _ := venueCoords(t, database, id); lat.Valid {
		t.Errorf("Hallenpunkt trotz anderer Straße übernommen: %v", lat)
	}
}

// Das Formular schickt die Koordinaten unverändert zurück: die Herkunft
// bleibt, damit ein späterer Import sie weiter ersetzen darf. Erst eine echte
// Änderung macht sie zur Handpflege.
func TestVenues_Update_HerkunftNurBeiAenderungManual(t *testing.T) {
	database := testutil.NewDB(t)
	id := insertVenue(t, database, `INSERT INTO venues (name, street, city, postal_code, latitude, longitude, coordinates_source)
		VALUES ('Sporthalle Bachtal', 'Lindenstraße 7', 'Musterbach', '54321', 50.0712, 9.7254, 'geocoder')`)
	srv := hallServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)
	path := "/api/venues/" + strconv.FormatInt(id, 10)

	put := testutil.Put(t, srv, path, tok, hallBody(map[string]any{"latitude": 50.0712, "longitude": 9.7254, "note": "neu"}))
	put.Body.Close()
	if s := venueSource(t, database, id); s != venues.SourceGeocoder {
		t.Errorf("unverändert zurückgeschickt: Herkunft %q, want geocoder", s)
	}
	put = testutil.Put(t, srv, path, tok, hallBody(map[string]any{"latitude": 50.0716, "longitude": 9.7275}))
	put.Body.Close()
	if s := venueSource(t, database, id); s != venues.SourceManual {
		t.Errorf("von Hand geändert: Herkunft %q, want manual", s)
	}
}

// Der Hallenlisten-Import gibt neuen Hallen sofort den Hallenpunkt.
func TestVenues_Import_NeueHalleBekommtHallenpunkt(t *testing.T) {
	database := testutil.NewDB(t)
	srv := hallServer(t, venues.NewHandler(database, hub.NewHub()))
	tok := vorstandToken(t, database)
	importCoordinates(t, srv, tok, geoCSV(stadionRow))

	csv := "Name,Nummer,Straße,PLZ,Ort\nStadion Bachtal,4711,Lindenstraße 7,54321,Musterbach\n"
	res := testutil.PostMultipart(t, srv, "/api/venues/import", tok, "file", "venues.csv", []byte(csv))
	defer res.Body.Close()
	var out struct {
		Imported                int `json:"imported"`
		CoordinatesFromHallList int `json:"coordinates_from_hall_list"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	if out.Imported != 1 || out.CoordinatesFromHallList != 1 {
		t.Fatalf("imported/coordinates_from_hall_list = %d/%d, want 1/1", out.Imported, out.CoordinatesFromHallList)
	}
	var lat sql.NullFloat64
	database.QueryRow(`SELECT latitude FROM venues WHERE hall_number = 4711`).Scan(&lat)
	if lat.Float64 != stadion.Lat {
		t.Errorf("latitude = %v, want %v", lat, stadion.Lat)
	}
}
