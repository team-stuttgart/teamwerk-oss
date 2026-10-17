package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Address is the parsed user input: "[Name,] Street Number, [PLZ] City".
type Address struct {
	Name     string
	Street   string
	Number   string
	Postcode string
	City     string
}

var (
	reStreetNumber = regexp.MustCompile(`^(.*?)\s+(\d+\s*[a-zA-Z]?(?:\s*[/-]\s*\d+[a-zA-Z]?)?)$`)
	rePostcodeCity = regexp.MustCompile(`^(\d{5})?\s*(.*)$`)
)

func ParseAddress(s string) (Address, error) {
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	if len(parts) < 2 {
		return Address{}, fmt.Errorf("erwarte \"[Name,] Straße Nr, [PLZ] Ort\"")
	}
	var a Address
	pc := rePostcodeCity.FindStringSubmatch(parts[len(parts)-1])
	a.Postcode, a.City = pc[1], strings.TrimSpace(pc[2])

	street := parts[len(parts)-2]
	if m := reStreetNumber.FindStringSubmatch(street); m != nil {
		a.Street, a.Number = m[1], strings.ReplaceAll(m[2], " ", "")
	} else {
		a.Street = street
	}
	a.Name = strings.Join(parts[:len(parts)-2], ", ")
	if a.City == "" && a.Postcode == "" {
		return a, fmt.Errorf("Ort oder PLZ fehlt")
	}
	return a, nil
}

func (a Address) StreetLine() string { return strings.TrimSpace(a.Street + " " + a.Number) }

func (a Address) Locality() string { return strings.TrimSpace(a.Postcode + " " + a.City) }

// Full is the address as one would type it into Apple Maps (without the name).
func (a Address) Full() string { return a.StreetLine() + ", " + a.Locality() }

func (a Address) Label() string {
	if a.Name != "" {
		return a.Name
	}
	return a.Full()
}

// normStreet makes "Lindenstr." and "Lindenstraße" comparable.
func normStreet(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("straße", "str", "strasse", "str", "str.", "str", " ", "", "-", "").Replace(s)
	return s
}

func normNumber(s string) string { return strings.ToLower(strings.ReplaceAll(s, " ", "")) }

func sameCity(a, b string) bool {
	a, b = strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b))
	return a != "" && b != "" && (a == b || strings.HasPrefix(a, b) || strings.HasPrefix(b, a))
}
