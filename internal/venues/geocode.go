package venues

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Coordinates ist ein WGS84-Punkt.
type Coordinates struct {
	Lat float64
	Lon float64
}

// Address ist, was ein Geocoder über eine Spielstätte wissen muss.
type Address struct {
	Name       string
	Street     string
	PostalCode string
	City       string
	Country    string
}

// Geocoder ermittelt die Koordinaten einer Spielstätte. ok=false heißt „kein
// sicherer Treffer“; die Spielstätte bleibt dann ohne Koordinaten.
type Geocoder interface {
	Geocode(ctx context.Context, a Address) (c Coordinates, ok bool)
}

// NominatimUserAgent identifiziert die Anwendung, wie es die Nutzungsrichtlinie
// von OpenStreetMap Nominatim verlangt; mit WithContactURL hängt die Instanz
// ihre eigene Adresse an.
const NominatimUserAgent = "TeamWERK/1.0"

// Nominatim fragt OpenStreetMap Nominatim ab.
//
// Ein Treffer zählt nur, wenn seine PLZ mit der der Spielstätte übereinstimmt:
// Auch Nominatim liefert für „Lindenstraße 7, 54321 Musterbach“ zuerst die
// gleichnamige Straße in 54322 Nachbarbach. Gesucht wird zuerst nach dem
// Hallennamen (trifft die Halle selbst, auch wenn die Postadresse eine andere
// Straße nennt), danach nach der Adresse, bevorzugt mit Hausnummer.
type Nominatim struct {
	baseURL string
	client  *http.Client
	ua      string

	mu   sync.Mutex
	last time.Time
	gap  time.Duration // Mindestabstand zwischen zwei Anfragen (Richtlinie: 1/s)
}

func NewNominatim(baseURL string) *Nominatim {
	return &Nominatim{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
		gap:     1100 * time.Millisecond,
		ua:      NominatimUserAgent,
	}
}

// WithContactURL ergänzt den User-Agent um die öffentliche Adresse der Instanz
// (BASE_URL), damit der Nominatim-Betreiber sie zuordnen kann.
func (n *Nominatim) WithContactURL(u string) *Nominatim {
	if u = strings.TrimSpace(u); u != "" {
		n.ua = NominatimUserAgent + " (+" + u + ")"
	}
	return n
}

func (n *Nominatim) Geocode(ctx context.Context, a Address) (Coordinates, bool) {
	postal := strings.TrimSpace(a.PostalCode)
	if postal == "" {
		return Coordinates{}, false
	}
	place := strings.TrimSpace(postal + " " + strings.TrimSpace(a.City))
	if name := strings.TrimSpace(a.Name); name != "" {
		if c, ok := n.search(ctx, a.Country, url.Values{"q": {name + ", " + place}}, postal, false); ok {
			return c, true
		}
	}
	if street := strings.TrimSpace(a.Street); street != "" {
		return n.search(ctx, a.Country, url.Values{
			"street":     {street},
			"postalcode": {postal},
			"city":       {strings.TrimSpace(a.City)},
		}, postal, true)
	}
	return Coordinates{}, false
}

type nominatimResult struct {
	Lat     string `json:"lat"`
	Lon     string `json:"lon"`
	Address struct {
		Postcode    string `json:"postcode"`
		HouseNumber string `json:"house_number"`
	} `json:"address"`
}

func (n *Nominatim) search(ctx context.Context, country string, q url.Values, postal string, preferHouse bool) (Coordinates, bool) {
	q.Set("format", "jsonv2")
	q.Set("addressdetails", "1")
	q.Set("limit", "10")
	if cc := strings.ToLower(strings.TrimSpace(country)); len(cc) == 2 {
		q.Set("countrycodes", cc)
	}
	results, err := n.fetch(ctx, q)
	if err != nil {
		return Coordinates{}, false
	}
	var fallback *nominatimResult
	for i := range results {
		r := &results[i]
		if strings.TrimSpace(r.Address.Postcode) != postal {
			continue
		}
		if !preferHouse || r.Address.HouseNumber != "" {
			return r.coordinates()
		}
		if fallback == nil {
			fallback = r
		}
	}
	if fallback != nil {
		return fallback.coordinates()
	}
	return Coordinates{}, false
}

func (r *nominatimResult) coordinates() (Coordinates, bool) {
	lat, err1 := strconv.ParseFloat(r.Lat, 64)
	lon, err2 := strconv.ParseFloat(r.Lon, 64)
	if err1 != nil || err2 != nil || !ValidCoordinates(lat, lon) {
		return Coordinates{}, false
	}
	return Coordinates{Lat: lat, Lon: lon}, true
}

func (n *Nominatim) fetch(ctx context.Context, q url.Values) ([]nominatimResult, error) {
	if err := n.wait(ctx); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, n.baseURL+"/search?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", n.ua)
	req.Header.Set("Accept-Language", "de")
	res, err := n.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nominatim: status %d", res.StatusCode)
	}
	var out []nominatimResult
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// wait hält den Mindestabstand zwischen zwei Anfragen ein, auch über parallele
// Speichervorgänge hinweg.
func (n *Nominatim) wait(ctx context.Context) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if d := time.Until(n.last.Add(n.gap)); d > 0 {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
	n.last = time.Now()
	return nil
}

// ValidCoordinates prüft den Wertebereich und schließt den Nullpunkt aus, den
// ein leeres Formularfeld sonst als „Koordinaten“ speichern würde.
func ValidCoordinates(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180 && !(lat == 0 && lon == 0)
}
