package main

import (
	"fmt"
	"io"
	"math"
	"net/url"
	"strings"
)

// Precision of a candidate relative to the requested address.
type Precision int

const (
	WrongPlace  Precision = iota // other postcode / town
	StreetOnly                   // right town, house number unknown
	HouseNumber                  // exact address
	NamedPlace                   // POI found by name in the right town
)

func (p Precision) String() string {
	return [...]string{"✗ falscher Ort", "~ nur Straße", "✓ Hausnummer", "✓ Ort/POI"}[p]
}

type Candidate struct {
	Source string
	Place  Place
	Prec   Precision
	rank   int // source preference when precision ties (lower wins)
}

type Result struct {
	Input      Address
	Candidates []Candidate
	Target     *Candidate
	AppleNaive *Candidate // where Apple Maps lands when you type the address
	Errors     []string
}

type Resolver struct {
	Apple     AppleHelper
	GoogleKey string
	centers   map[string][2]float64 // town centre per "PLZ Ort", biases Apple's search
}

func (r Resolver) Resolve(s string) (*Result, error) {
	a, err := ParseAddress(s)
	if err != nil {
		return nil, err
	}
	return r.ResolveAddress(a)
}

func (r Resolver) center(a Address) (float64, float64) {
	key := a.Locality()
	if c, ok := r.centers[key]; ok {
		return c[0], c[1]
	}
	lat, lon := 51.16, 10.45 // centre of Germany
	if c, err := r.Apple.Run(lat, lon, "geocode:"+key+", Deutschland"); err == nil && len(c) > 0 && len(c[0].Results) > 0 {
		lat, lon = c[0].Results[0].Lat, c[0].Results[0].Lon
		if r.centers != nil {
			r.centers[key] = [2]float64{lat, lon}
		}
	}
	return lat, lon
}

func (r Resolver) ResolveAddress(a Address) (*Result, error) {
	res := &Result{Input: a}
	lat, lon := r.center(a)

	jobs := []string{
		"geocode:" + a.Full(),                      // what Apple Maps does with a typed address
		"search:" + a.StreetLine() + ", " + a.City, // free-text search without postcode
	}
	if a.Name != "" {
		jobs = append(jobs, "search:"+a.Name+" "+a.City)
	}
	apple, err := r.Apple.Run(lat, lon, jobs...)
	if err != nil {
		return nil, err
	}
	labels := []string{"Apple Adresse", "Apple Suche", "Apple Name"}
	for i, j := range apple {
		if j.Error != "" {
			res.Errors = append(res.Errors, labels[i]+": "+j.Error)
		}
		for k, p := range j.Results {
			if k > 0 && i == 0 {
				break // Apple Maps navigates to the first geocoder hit only
			}
			res.add(labels[i], p, 2+i)
			if i == 2 {
				break // first named hit is enough
			}
		}
	}

	if a.Name != "" {
		if osm, err := nominatim(url.Values{"q": {a.Name + ", " + a.Locality()}}, 3); err != nil {
			res.Errors = append(res.Errors, "OSM Name: "+err.Error())
		} else {
			for _, p := range osm {
				res.add("OSM Name", p, 6)
			}
		}
	}
	if osm, err := OSM(a); err != nil {
		res.Errors = append(res.Errors, "OSM: "+err.Error())
	} else {
		for _, p := range osm {
			res.add("OpenStreetMap", p, 5)
		}
	}
	if r.GoogleKey != "" {
		if g, err := Google(a, r.GoogleKey); err != nil {
			res.Errors = append(res.Errors, "Google: "+err.Error())
		} else if len(g) > 0 {
			res.add("Google", g[0], 0)
		}
	}

	res.pickTarget()
	return res, nil
}

func (r *Result) add(source string, p Place, rank int) {
	r.Candidates = append(r.Candidates, Candidate{source, p, r.Input.classify(p, source == "Apple Name" || source == "OSM Name"), rank})
}

func (a Address) classify(p Place, byName bool) Precision {
	if (a.Postcode != "" && p.Postcode != "" && p.Postcode != a.Postcode) ||
		!inTown(a.City, p) {
		return WrongPlace
	}
	if byName && p.IsPOI {
		return NamedPlace
	}
	if normStreet(p.Street) == normStreet(a.Street) && a.Number != "" && normNumber(p.Number) == normNumber(a.Number) {
		return HouseNumber
	}
	return StreetOnly
}

// pickTarget prefers a named place, then an exact house number, then a street
// in the right town; ties go to the preferred source (Google > Apple > OSM).
func (r *Result) pickTarget() {
	for i := range r.Candidates {
		c := &r.Candidates[i]
		if c.Prec == WrongPlace {
			continue
		}
		if r.Target == nil || c.Prec > r.Target.Prec || (c.Prec == r.Target.Prec && c.rank < r.Target.rank) {
			r.Target = c
		}
	}
	for i := range r.Candidates {
		if r.Candidates[i].Source == "Apple Adresse" {
			r.AppleNaive = &r.Candidates[i]
			break
		}
	}
}

func distance(a, b Place) float64 {
	const R = 6371000.0
	φ1, φ2 := a.Lat*math.Pi/180, b.Lat*math.Pi/180
	dφ, dλ := φ2-φ1, (b.Lon-a.Lon)*math.Pi/180
	h := math.Sin(dφ/2)*math.Sin(dφ/2) + math.Cos(φ1)*math.Cos(φ2)*math.Sin(dλ/2)*math.Sin(dλ/2)
	return 2 * R * math.Asin(math.Sqrt(h))
}

func fmtDist(m float64) string {
	if m >= 1000 {
		return strings.Replace(fmt.Sprintf("%.1f km", m/1000), ".", ",", 1)
	}
	return fmt.Sprintf("%.0f m", m)
}

func (c Candidate) coord() string { return fmt.Sprintf("%.6f,%.6f", c.Place.Lat, c.Place.Lon) }

// AppleLink routes to the coordinates only. No q= label: Apple Maps treats q
// as a search query and may navigate to that search result instead.
func (c Candidate) AppleLink() string {
	return "https://maps.apple.com/?daddr=" + c.coord() + "&dirflg=d"
}

// AppleLinkNew uses the unified Apple Maps URL scheme (iOS 18.4 / macOS 15.4+).
func (c Candidate) AppleLinkNew() string {
	return "https://maps.apple.com/directions?destination=" + c.coord() + "&mode=driving"
}

func (c Candidate) GoogleLink() string {
	return "https://www.google.com/maps/dir/?api=1&destination=" + c.coord()
}

func (r *Result) Print(w io.Writer) {
	a := r.Input
	fmt.Fprintf(w, "Eingabe   %s\n", strings.TrimPrefix(a.Name+" | "+a.Full(), " | "))
	fmt.Fprintln(w, "\nKandidaten")
	for i := range r.Candidates {
		c := &r.Candidates[i]
		mark, d := " ", ""
		switch {
		case c == r.Target:
			mark, d = "▶", "Ziel"
		case r.Target != nil:
			d = fmtDist(distance(c.Place, r.Target.Place))
		}
		fmt.Fprintf(w, " %s %-14s %-16s %8s  %s\n", mark, c.Source, c.Prec, d, c.Place)
	}
	for _, e := range r.Errors {
		fmt.Fprintf(w, "   Fehler: %s\n", e)
	}

	if r.Target == nil {
		fmt.Fprintln(w, "\n⚠ Kein Treffer im angegebenen Ort. Koordinaten manuell bestimmen.")
		return
	}
	t := r.Target
	fmt.Fprintf(w, "\nZiel      %s (%s, %s)\n", t.coord(), t.Source, t.Prec)
	if t.Prec == StreetOnly {
		fmt.Fprintln(w, "⚠ Hausnummer unbekannt: Ziel liegt nur irgendwo auf der Straße.")
	}
	if n := r.AppleNaive; n != nil {
		dist := distance(n.Place, t.Place)
		switch {
		case n.Prec == WrongPlace:
			fmt.Fprintf(w, "⚠ Apple Maps mit Adresse führt nach %s %s, %s vom Ziel entfernt.\n", n.Place.Postcode, n.Place.City, fmtDist(dist))
		case dist > 150:
			fmt.Fprintf(w, "⚠ Apple Maps mit Adresse landet %s vom Ziel entfernt.\n", fmtDist(dist))
		default:
			fmt.Fprintln(w, "✓ Apple Maps mit Adresse landet ebenfalls hier.")
		}
	}
	fmt.Fprintf(w, "\nApple     %s\nApple neu %s\nGoogle    %s\n", t.AppleLink(), t.AppleLinkNew(), t.GoogleLink())
}
