package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestReadHalls(t *testing.T) {
	src := "#Nummer;Kurzname;Name;Land;Plz;Stadt;Strasse;Telefon;Bezirks-Nr.;Bezirk;Freigabe\r\n" +
		"-601999;;Testhalle;D;40223;Düsseldorf;Teststraße 1;;;X;\r\n" +
		"1001;Musterstadt;Musterhalle;D;12345;Musterstadt-Süd;Hallenweg 2a;;1;Bezirk A;Freigabe (Spielfeld\n" +
		" zu klein; Sondergenehmigung);2024-01-01\n" +
		"Befristung bis 2026;2020-11-06\n" +
		"1002;;Zweite Halle;D;12345;Musterstadt;Ohne Nummer;;1;Bezirk A;ok\n"
	enc, _ := charmap.ISO8859_1.NewEncoder().String(src)
	halls, err := ReadHalls(strings.NewReader(enc))
	if err != nil {
		t.Fatal(err)
	}
	if len(halls) != 2 {
		t.Fatalf("got %d halls, want 2: %+v", len(halls), halls)
	}
	if h := halls[0]; h.Number != "1001" || h.City != "Musterstadt-Süd" || h.District != "Bezirk A" {
		t.Errorf("first hall = %+v", h)
	}
	if a := halls[0].Address(); a.Street != "Hallenweg" || a.Number != "2a" || a.Name != "Musterhalle" {
		t.Errorf("address = %+v", a)
	}
	if a := halls[1].Address(); a.Street != "Ohne Nummer" || a.Number != "" {
		t.Errorf("address without number = %+v", a)
	}
}

func TestReadHalls_BWHVList(t *testing.T) {
	src := "\ufeffHallenliste Gesamt BWHV,,,,,Stand 16.12.2025,\n,,,,,,\n" +
		"Name,Nummer,Straße,PLZ,Ort,Kennzeichnung,\n" +
		"Musterhalle,1001,Hallenweg 2a,12345,Musterstadt-Süd,Haftmittel verboten,\n" +
		"Ohne Nummer,,Weg 1,12345,Musterstadt,,\n"
	halls, err := ReadHalls(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(halls) != 1 || halls[0].Number != "1001" || halls[0].Street != "Hallenweg 2a" || halls[0].City != "Musterstadt-Süd" {
		t.Fatalf("halls = %+v", halls)
	}
}

func TestPrintReview(t *testing.T) {
	p := filepath.Join(t.TempDir(), "out.csv")
	os.WriteFile(p, []byte(strings.Join(hallColumns, ",")+"\n"+
		"1001,Musterhalle,12345,Musterstadt,Hallenweg 2,50.1,9.1,Apple Suche,nur Straße,0,0,ja,nur Straße\n"+
		"1002,Zweite Halle,12345,Musterstadt,Weg 1,50.2,9.2,Apple Name,Ort/POI,10,5,nein,\n"), 0o644)
	var b strings.Builder
	if err := PrintReview(&b, p); err != nil {
		t.Fatal(err)
	}
	if out := b.String(); !strings.Contains(out, "2 Hallen, 1 zum Prüfen") || !strings.Contains(out, "Musterhalle") || strings.Contains(out, "Zweite Halle") {
		t.Errorf("output = %q", out)
	}
}

func TestThrottled_NurEchteDrosselungWiederholen(t *testing.T) {
	cases := []struct {
		errs []string
		want bool
	}{
		{nil, false},
		{[]string{"Apple Adresse: The operation couldn’t be completed. (kCLErrorDomain error 8.)"}, false},
		{[]string{"Apple Name: The operation couldn’t be completed. (MKErrorDomain error 4.)"}, false},
		{[]string{"Apple Suche: The operation couldn’t be completed. (MKErrorDomain error 3.)"}, true},
		{[]string{"Apple Adresse: The operation couldn’t be completed. (kCLErrorDomain error 2.)"}, true},
		{[]string{"Apple Name: timeout"}, true},
		{[]string{"OSM: status 503"}, false},
	}
	for _, c := range cases {
		if got := throttled(c.errs); got != c.want {
			t.Errorf("throttled(%q) = %v, want %v", c.errs, got, c.want)
		}
	}
}

func TestHallRow_PruefMarkierung(t *testing.T) {
	at := func(lat, lon float64) Place { return Place{Lat: lat, Lon: lon} }
	ziel := Candidate{Source: "OSM Name", Place: at(50.1000, 9.7000), Prec: NamedPlace}
	nah := Candidate{Source: "Apple Adresse", Place: at(50.1005, 9.7000), Prec: HouseNumber}     // ~55 m
	ausreisser := Candidate{Source: "Apple Suche", Place: at(50.1100, 9.7000), Prec: StreetOnly} // ~1,1 km
	fern := Candidate{Source: "Apple Adresse", Place: at(50.1100, 9.7000), Prec: HouseNumber}
	h := Hall{Number: "1", Name: "Halle", Postcode: "12345", City: "Musterstadt", Street: "Weg 1"}
	cases := []struct {
		name  string
		res   Result
		check string
		grund string
	}{
		{"bestätigt trotz Ausreißer", Result{Candidates: []Candidate{ziel, nah, ausreisser}, Target: &ziel, AppleNaive: &nah}, "nein", ""},
		{"keine zweite Quelle in der Nähe", Result{Candidates: []Candidate{ziel, fern}, Target: &ziel}, "ja", "Quellen weichen ab"},
		{"einziger Treffer im Ort", Result{Candidates: []Candidate{ziel}, Target: &ziel}, "nein", ""},
		{"Apple-Adresse weit daneben", Result{Candidates: []Candidate{ziel, nah}, Target: &ziel, AppleNaive: &fern}, "ja", "Apple-Adresse weicht ab"},
		{"nur Straße", Result{Candidates: []Candidate{ausreisser}, Target: &ausreisser}, "ja", "nur Straße"},
	}
	for _, c := range cases {
		row := hallRow(h, &c.res)
		if got := row[len(row)-2]; got != c.check {
			t.Errorf("%s: pruefen = %q, want %q (Grund %q)", c.name, got, c.check, row[len(row)-1])
		}
		if got := row[len(row)-1]; got != c.grund {
			t.Errorf("%s: grund = %q, want %q", c.name, got, c.grund)
		}
	}
}

func TestLoadDone_Fortsetzen(t *testing.T) {
	header := strings.Join(hallColumns, ",") + "\n"
	row := func(nr, grund string) string {
		check := "nein"
		if grund != "" {
			check = "ja"
		}
		return nr + ",Halle,12345,Musterstadt,Weg 1,50.1,9.7,OSM Name,Ort/POI,10,5," + check + "," + grund + "\n"
	}
	cases := []struct {
		name     string
		content  string
		wantDone []string
		wantFile string
	}{
		{"keine Datei", "", nil, ""},
		{"nur Kopfzeile", header, nil, header},
		{"vollständig", header + row("1", "") + row("2", "nur Straße"), []string{"1", "2"}, header + row("1", "") + row("2", "nur Straße")},
		{"abgeschnittene letzte Zeile", header + row("1", "") + "2,Halle,12345,Muster", []string{"1"}, header + row("1", "")},
		{"Apple-Fehler wird neu ermittelt", header + row("1", "") + row("2", "Apple-Fehler"), []string{"1"}, header + row("1", "")},
		{"doppelte Hallennummer", header + row("1", "") + row("1", ""), []string{"1"}, header + row("1", "")},
	}
	for _, c := range cases {
		path := filepath.Join(t.TempDir(), "out.csv")
		if c.name != "keine Datei" {
			if err := os.WriteFile(path, []byte(c.content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		done, err := loadDone(path)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(done) != len(c.wantDone) {
			t.Errorf("%s: %d erledigt, want %v", c.name, len(done), c.wantDone)
		}
		for _, nr := range c.wantDone {
			if !done[nr] {
				t.Errorf("%s: %s fehlt in done", c.name, nr)
			}
		}
		if c.name == "keine Datei" {
			continue
		}
		got, _ := os.ReadFile(path)
		if string(got) != c.wantFile {
			t.Errorf("%s: Datei =\n%q\nwant\n%q", c.name, got, c.wantFile)
		}
	}
}
