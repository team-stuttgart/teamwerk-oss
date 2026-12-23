package upload

import (
	"context"
	"database/sql"
	"sort"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"golang.org/x/text/unicode/norm"
)

func TestNormalizeName(t *testing.T) {
	t.Parallel()
	// NFD-Form (decomposed: a + combining diaeresis), wie macOS Finder
	// Dateinamen liefert. Explizit per norm.NFD aufgebaut, damit der Test
	// nicht davon abhängt, in welcher Form das Source-Literal eingebettet ist.
	nfdKaercher := norm.NFD.String("Kärcher")
	cases := []struct {
		in, want string
	}{
		{"Max Mustermann", "maxmustermann"},
		{"MaxMustermann", "maxmustermann"},
		{"Jürgen Mustermüller", "juergenmustermueller"},
		{"Heß", "hess"},
		{"Anna-Lena O'Connor", "annalenaoconnor"},
		{"  Max_Mustermann.PDF ", "maxmustermannpdf"},
		{nfdKaercher, "kaercher"},
		{"", ""},
	}
	for _, c := range cases {
		if got := normalizeName(c.in); got != c.want {
			t.Errorf("normalizeName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func insertMatchMember(t *testing.T, db *sql.DB, first, last string) int {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO members (first_name, last_name, status) VALUES (?, ?, 'aktiv')`,
		first, last)
	if err != nil {
		t.Fatalf("insert member: %v", err)
	}
	id, _ := res.LastInsertId()
	return int(id)
}

func TestMatchMemberByFilename(t *testing.T) {
	t.Parallel()
	db := testutil.NewDB(t)

	maxID := insertMatchMember(t, db, "Max", "Mustermann")
	jurgenID := insertMatchMember(t, db, "Jürgen", "Mustermüller")
	annaID := insertMatchMember(t, db, "Anna-Lena", "O'Connor")
	dupA := insertMatchMember(t, db, "Lukas", "Musterschmidt")
	dupB := insertMatchMember(t, db, "Lukas", "Musterschmidt")
	// Member mit Zweitname im first_name → erster-Token-Fallback muss greifen
	timID := insertMatchMember(t, db, "Tim Niklas", "Musterkovac")
	// Member mit Umlaut → NFD-Input (macOS) muss matchen
	felixID := insertMatchMember(t, db, "Felix", "Kärcher")

	cases := []struct {
		name     string
		basename string
		wantIDs  []int
	}{
		{"unique forward", "MaxMustermann", []int{maxID}},
		{"unique reverse", "MustermannMax", []int{maxID}},
		{"umlaut", "JuergenMustermueller", []int{jurgenID}},
		{"hyphen+apostrophe", "AnnaLenaOConnor", []int{annaID}},
		{"reverse hyphen+apostrophe", "OConnorAnnaLena", []int{annaID}},
		{"no match", "Unbekannt", nil},
		{"ambiguous", "LukasMusterschmidt", []int{dupA, dupB}},
		{"first-token fallback forward", "TimMusterkovac", []int{timID}},
		{"first-token fallback reverse", "MusterkovacTim", []int{timID}},
		{"full name with second name still matches", "TimNiklasMusterkovac", []int{timID}},
		{"NFD basename matcht NFC-DB-Name", norm.NFD.String("KärcherFelix"), []int{felixID}},
		{"empty basename", "", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := matchMemberByFilename(context.Background(), db, c.basename)
			if err != nil {
				t.Fatalf("err: %v", err)
			}
			sort.Ints(got)
			want := append([]int(nil), c.wantIDs...)
			sort.Ints(want)
			if !equalIntSlice(got, want) {
				t.Errorf("matchMemberByFilename(%q) = %v, want %v", c.basename, got, c.wantIDs)
			}
		})
	}
}

func equalIntSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
