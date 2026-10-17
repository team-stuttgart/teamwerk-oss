package main

import (
	"fmt"
	"io"
	"net/url"
	"strings"
)

// Approach is the result of a server-side, Nominatim-only geocoding strategy
// as TeamWERK can run it on Linux (no Apple frameworks there).
type Approach struct {
	Label string
	Place *Place
	Prec  Precision
	Step  string // which query produced the hit
}

// NominatimApproaches runs TeamWERK's query sequence once and evaluates it with
// two acceptance rules:
//
//	"TeamWERK heute"  hit counts if the postcode matches (internal/venues/geocode.go)
//	"Nominatim + Ort" postcode AND town must match (as in geo)
//
// Sequence: 1. "Name, PLZ Ort" (only with a name)  2. structured street search,
// house number preferred, else first hit on the street.
func NominatimApproaches(a Address) ([]Approach, error) {
	var byName, byStreet []Place
	var err error
	if a.Name != "" {
		if byName, err = nominatim(url.Values{"q": {a.Name + ", " + a.Locality()}}, 10); err != nil {
			return nil, err
		}
	}
	if a.Street != "" {
		if byStreet, err = nominatim(url.Values{"street": {a.StreetLine()}, "postalcode": {a.Postcode}, "city": {a.City}}, 10); err != nil {
			return nil, err
		}
	}
	postcodeOnly := func(p Place) bool { return a.Postcode != "" && p.Postcode == a.Postcode }
	withTown := func(p Place) bool { return postcodeOnly(p) && inTown(a.City, p) }
	return []Approach{
		pick("TeamWERK heute", a, byName, byStreet, postcodeOnly, false),
		pick("Nominatim + Ort", a, byName, byStreet, withTown, true),
	}, nil
}

func inTown(city string, p Place) bool {
	if city == "" {
		return true
	}
	for _, t := range append([]string{p.City}, p.Areas...) {
		if sameCity(city, t) {
			return true
		}
	}
	return false
}

// exact=false mirrors TeamWERK: the first hit with any house number wins.
func pick(label string, a Address, byName, byStreet []Place, accept func(Place) bool, exact bool) Approach {
	for i := range byName {
		if accept(byName[i]) {
			return Approach{label, &byName[i], NamedPlace, "Name"}
		}
	}
	var street *Place
	for i := range byStreet {
		p := &byStreet[i]
		if !accept(*p) {
			continue
		}
		same := p.Number != "" && normNumber(p.Number) == normNumber(a.Number)
		if same || (!exact && p.Number != "") {
			prec := StreetOnly
			if same {
				prec = HouseNumber
			}
			return Approach{label, p, prec, "Adresse"}
		}
		if street == nil {
			street = p
		}
	}
	if street != nil {
		return Approach{label, street, StreetOnly, "Adresse"}
	}
	return Approach{Label: label}
}

// PrintCompare prints one line per approach: precision, where it landed and
// the distance to geo's target (Apple sources + town check).
func (r *Result) PrintCompare(w io.Writer, approaches []Approach) {
	ref := "kein Ziel"
	if r.Target != nil {
		ref = fmt.Sprintf("%s, %s", r.Target.Source, r.Target.Prec)
	}
	fmt.Fprintf(w, "%s\n  %-16s %s\n", strings.TrimPrefix(r.Input.Name+" | "+r.Input.Full(), " | "), "geo-Ziel", ref)
	for _, ap := range approaches {
		if ap.Place == nil {
			fmt.Fprintf(w, "  %-16s %-16s\n", ap.Label, "– kein Treffer")
			continue
		}
		d := ""
		if r.Target != nil {
			d = fmtDist(distance(*ap.Place, r.Target.Place))
		}
		fmt.Fprintf(w, "  %-16s %-16s %8s  %s (%s)\n", ap.Label, ap.Prec, d, ap.Place, ap.Step)
	}
}

// compareStats buckets each approach by its distance to geo's target.
type compareStats map[string]map[string]int

var buckets = []string{"≤ 50 m", "51–300 m", "> 300 m", "kein Treffer", "kein geo-Ziel"}

func (s compareStats) add(r *Result, aps []Approach) {
	for _, ap := range aps {
		b := buckets[4]
		switch {
		case ap.Place == nil:
			b = buckets[3]
		case r.Target == nil:
		default:
			switch d := distance(*ap.Place, r.Target.Place); {
			case d <= 50:
				b = buckets[0]
			case d <= 300:
				b = buckets[1]
			default:
				b = buckets[2]
			}
		}
		if s[ap.Label] == nil {
			s[ap.Label] = map[string]int{}
		}
		s[ap.Label][b]++
	}
}

func (s compareStats) print(w io.Writer) {
	fmt.Fprintf(w, "\nAbstand zum geo-Ziel\n  %-16s", "")
	for _, b := range buckets {
		fmt.Fprintf(w, " %13s", b)
	}
	fmt.Fprintln(w)
	for _, label := range []string{"TeamWERK heute", "Nominatim + Ort"} {
		fmt.Fprintf(w, "  %-16s", label)
		for _, b := range buckets {
			fmt.Fprintf(w, " %13d", s[label][b])
		}
		fmt.Fprintln(w)
	}
}
