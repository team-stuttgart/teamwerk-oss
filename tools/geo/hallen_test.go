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
