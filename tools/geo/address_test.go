package main

import "testing"

func TestParseAddress(t *testing.T) {
	cases := []struct {
		in   string
		want Address
	}{
		{"Stadion Bachtal, Lindenstr. 7, 54321 Musterbach", Address{"Stadion Bachtal", "Lindenstr.", "7", "54321", "Musterbach"}},
		{"Lindenstr. 7, Musterbach", Address{"", "Lindenstr.", "7", "", "Musterbach"}},
		{"Lindenstraße 15/1, 54321 Musterbach", Address{"", "Lindenstraße", "15/1", "54321", "Musterbach"}},
		{"Hauptstraße 12 a, 54322 Nachbarbach", Address{"", "Hauptstraße", "12a", "54322", "Nachbarbach"}},
	}
	for _, c := range cases {
		got, err := ParseAddress(c.in)
		if err != nil || got != c.want {
			t.Errorf("ParseAddress(%q) = %+v, %v; want %+v", c.in, got, err, c.want)
		}
	}
}

func TestClassify(t *testing.T) {
	a, _ := ParseAddress("Lindenstr. 7, 54321 Musterbach")
	if p := a.classify(Place{Street: "Lindenstraße", Number: "7", Postcode: "54323", City: "Drittbach"}, false); p != WrongPlace {
		t.Errorf("Drittbach: got %v", p)
	}
	if p := a.classify(Place{Street: "Lindenstraße", Number: "7", Postcode: "54321", City: "Musterbach"}, false); p != HouseNumber {
		t.Errorf("Musterbach: got %v", p)
	}
	b, _ := ParseAddress("Obernheimer Straße 26, 78564 Reichenbach am Heuberg")
	if p := b.classify(Place{Street: "Obernheimer Straße", Number: "26", Postcode: "78564", City: "Wehingen"}, false); p != WrongPlace {
		t.Errorf("same postcode, other town: got %v", p)
	}
}
