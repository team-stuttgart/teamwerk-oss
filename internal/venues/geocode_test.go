package venues

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Nominatim liefert für „Lindenstraße 7, 54321 Musterbach“ zuerst die
// gleichnamige Straße mit Hausnummer in 54322 Nachbarbach (echte Antwort, gekürzt).
// Übernommen werden darf nur ein Treffer mit der PLZ der Spielstätte.

const nameHit = `[{"lat":"48.0716112","lon":"8.7275320","address":{"postcode":"54321"}}]`

const addressHits = `[
 {"lat":"48.0934158","lon":"8.7042119","address":{"postcode":"54322","house_number":"7"}},
 {"lat":"48.0712421","lon":"8.7254328","address":{"postcode":"54321"}}
]`

func fakeNominatim(t *testing.T, byName, byAddress string) (*Nominatim, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.URL.RawQuery)
		mu.Unlock()
		if r.Header.Get("User-Agent") != NominatimUserAgent {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Query().Get("q") != "" {
			w.Write([]byte(byName))
			return
		}
		w.Write([]byte(byAddress))
	}))
	t.Cleanup(srv.Close)
	n := NewNominatim(srv.URL)
	n.gap = 0
	return n, &seen
}

var bachtalAddr = Address{Name: "Sporthalle Bachtal", Street: "Lindenstraße 7", PostalCode: "54321", City: "Musterbach", Country: "DE"}

func TestNominatim_HallennameZuerst(t *testing.T) {
	n, seen := fakeNominatim(t, nameHit, addressHits)
	c, ok := n.Geocode(context.Background(), bachtalAddr)
	if !ok || c.Lat != 48.0716112 || c.Lon != 8.727532 {
		t.Fatalf("got %v %v, want Halle", c, ok)
	}
	if len(*seen) != 1 {
		t.Errorf("%d Anfragen, want 1 (Name genügt)", len(*seen))
	}
}

func TestNominatim_AdresseNurMitPassenderPLZ(t *testing.T) {
	n, _ := fakeNominatim(t, `[]`, addressHits)
	c, ok := n.Geocode(context.Background(), bachtalAddr)
	if !ok || c.Lat != 48.0712421 {
		t.Fatalf("got %v %v, want Musterbach (54321), nicht Nachbarbach", c, ok)
	}
}

func TestNominatim_FremdePLZIstKeinTreffer(t *testing.T) {
	n, _ := fakeNominatim(t,
		`[{"lat":"48.1","lon":"8.7","address":{"postcode":"54323"}}]`,
		`[{"lat":"48.0934158","lon":"8.7042119","address":{"postcode":"54322","house_number":"7"}}]`)
	if c, ok := n.Geocode(context.Background(), bachtalAddr); ok {
		t.Fatalf("Treffer in fremder PLZ übernommen: %v", c)
	}
}

func TestNominatim_ServerfehlerIstKeinTreffer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	n := NewNominatim(srv.URL)
	n.gap = 0
	if _, ok := n.Geocode(context.Background(), bachtalAddr); ok {
		t.Fatal("Treffer trotz 429")
	}
}
