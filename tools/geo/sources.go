package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

// Place is one geocoding hit from any source.
type Place struct {
	Lat, Lon float64
	Name     string
	Street   string
	Number   string
	Postcode string
	City     string
	IsPOI    bool
	Areas    []string // all locality names (Nominatim: town, village, suburb …)
}

func (p Place) String() string {
	street := strings.TrimSpace(p.Street + " " + p.Number)
	s := fmt.Sprintf("%s, %s %s", street, p.Postcode, p.City)
	if p.IsPOI && p.Name != "" && p.Name != street {
		s = p.Name + " · " + s
	}
	return s
}

// AppleHelper runs the Swift binary that talks to CLGeocoder / MKLocalSearch.
type AppleHelper struct{ Path string }

type appleJob struct {
	Mode    string  `json:"mode"`
	Query   string  `json:"query"`
	Error   string  `json:"error"`
	Results []Place `json:"results"`
}

func (h AppleHelper) Run(lat, lon float64, jobs ...string) ([]appleJob, error) {
	args := append([]string{fmt.Sprint(lat), fmt.Sprint(lon)}, jobs...)
	out, err := exec.Command(h.Path, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("apple helper %s: %w", h.Path, err)
	}
	var res []appleJob
	return res, json.Unmarshal(out, &res)
}

// UnmarshalJSON maps the helper's lowercase keys.
func (p *Place) UnmarshalJSON(b []byte) error {
	var r struct {
		Lat, Lon                             float64
		Name, Street, Number, Postcode, City string
		IsPOI                                bool `json:"isPOI"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return err
	}
	*p = Place{Lat: r.Lat, Lon: r.Lon, Name: r.Name, Street: r.Street, Number: r.Number, Postcode: r.Postcode, City: r.City, IsPOI: r.IsPOI}
	return nil
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

func getJSON(u string, v any) error {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "TeamWERK-geo/1.0 (+https://github.com/team-stuttgart/teamwerk-oss)")
	req.Header.Set("Accept-Language", "de")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// OSM queries Nominatim with a structured address.
func OSM(a Address) ([]Place, error) {
	return nominatim(url.Values{"street": {a.StreetLine()}, "postalcode": {a.Postcode}, "city": {a.City}}, 3)
}

var nominatimLast time.Time

// nominatim runs one search, at most one request per second (usage policy).
func nominatim(q url.Values, limit int) ([]Place, error) {
	if d := time.Until(nominatimLast.Add(1100 * time.Millisecond)); d > 0 {
		time.Sleep(d)
	}
	nominatimLast = time.Now()
	q.Set("countrycodes", "de")
	q.Set("format", "jsonv2")
	q.Set("addressdetails", "1")
	q.Set("limit", fmt.Sprint(limit))
	var raw []struct {
		Lat, Lon string
		Name     string
		Category string
		Address  map[string]string
	}
	if err := getJSON("https://nominatim.openstreetmap.org/search?"+q.Encode(), &raw); err != nil {
		return nil, err
	}
	var out []Place
	for _, r := range raw {
		var p Place
		fmt.Sscan(r.Lat, &p.Lat)
		fmt.Sscan(r.Lon, &p.Lon)
		p.Name, p.Street, p.Number, p.Postcode = r.Name, r.Address["road"], r.Address["house_number"], r.Address["postcode"]
		p.IsPOI = r.Name != "" && r.Category != "highway" && r.Category != "place"
		for _, k := range []string{"city", "town", "village", "municipality", "suburb", "hamlet"} {
			if v := r.Address[k]; v != "" {
				if p.City == "" {
					p.City = v
				}
				p.Areas = append(p.Areas, v)
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// Google uses the Geocoding API; only active with GOOGLE_MAPS_API_KEY.
func Google(a Address, key string) ([]Place, error) {
	q := url.Values{"address": {a.Full()}, "region": {"de"}, "language": {"de"}, "key": {key}}
	var raw struct {
		Status  string
		Results []struct {
			Types             []string
			AddressComponents []struct {
				LongName string   `json:"long_name"`
				Types    []string `json:"types"`
			} `json:"address_components"`
			Geometry struct{ Location struct{ Lat, Lng float64 } }
		}
	}
	if err := getJSON("https://maps.googleapis.com/maps/api/geocode/json?"+q.Encode(), &raw); err != nil {
		return nil, err
	}
	if raw.Status != "OK" && raw.Status != "ZERO_RESULTS" {
		return nil, fmt.Errorf("google: %s", raw.Status)
	}
	var out []Place
	for _, r := range raw.Results {
		p := Place{Lat: r.Geometry.Location.Lat, Lon: r.Geometry.Location.Lng}
		for _, c := range r.AddressComponents {
			if len(c.Types) == 0 {
				continue
			}
			switch c.Types[0] {
			case "route":
				p.Street = c.LongName
			case "street_number":
				p.Number = c.LongName
			case "postal_code":
				p.Postcode = c.LongName
			case "locality":
				p.City = c.LongName
			}
		}
		out = append(out, p)
	}
	return out, nil
}
