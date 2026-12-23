package members_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

type exportResp struct {
	Header []string            `json:"header"`
	Rows   [][]string          `json:"rows"`
	Bank   []map[string]string `json:"bank"`
}

func cell(t *testing.T, res exportResp, row int, col string) string {
	t.Helper()
	i := slices.Index(res.Header, col)
	if i < 0 {
		t.Fatalf("Spalte %q fehlt im Export", col)
	}
	return res.Rows[row][i]
}

// Export liefert alle Mitgliedsfelder; Tresor-Spalten tragen "gesperrt" plus den
// Envelope zum clientseitigen Entschlüsseln — nie Klartext.
func TestExport_AlleFelderUndTresorGesperrt(t *testing.T) {
	db := testutil.NewDB(t)
	withBank := testutil.CreateMember(t, db, 0)
	db.Exec(`UPDATE members SET first_name='Max', last_name='Mustermann', street='Musterweg 1',
	         zip='10000', city='Musterstadt', join_date='2025-07-01', beitragsfrei=1 WHERE id=?`, withBank)
	db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, 'spieler')`, withBank)
	db.Exec(`INSERT INTO member_sensitive (member_id, ciphertext, dek_enc_vorstand) VALUES (?, ?, ?)`,
		withBank, testCiphertext, testDekEnc)
	noBank := testutil.CreateMember(t, db, 0)
	db.Exec(`UPDATE members SET first_name='Erika', last_name='Zett' WHERE id=?`, noBank)

	srv := prodserver.New(t, db)
	tok := testutil.Token(t, 5, "standard", []string{"kassierer"})
	res := testutil.Get(t, srv, "/api/members/export", tok)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", res.StatusCode)
	}
	var body exportResp
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Rows) != 2 || len(body.Bank) != 2 {
		t.Fatalf("rows=%d bank=%d, want 2/2", len(body.Rows), len(body.Bank))
	}
	// Sortiert nach Nachname: Mustermann vor Zett.
	if got := cell(t, body, 0, "Straße"); got != "Musterweg 1" {
		t.Errorf("Straße = %q", got)
	}
	if got := cell(t, body, 0, "Eintrittsdatum"); got != "2025-07-01" {
		t.Errorf("Eintrittsdatum = %q", got)
	}
	if got := cell(t, body, 0, "Beitragsfrei"); got != "ja" {
		t.Errorf("Beitragsfrei = %q", got)
	}
	if got := cell(t, body, 0, "Vereinsfunktionen"); got != "spieler" {
		t.Errorf("Vereinsfunktionen = %q", got)
	}
	for _, col := range []string{"IBAN", "Kontoinhaber"} {
		if got := cell(t, body, 0, col); got != "gesperrt" {
			t.Errorf("%s mit Bankdaten = %q, want gesperrt", col, got)
		}
		if got := cell(t, body, 1, col); got != "" {
			t.Errorf("%s ohne Bankdaten = %q, want leer", col, got)
		}
	}
	if body.Bank[0]["bank_ciphertext"] != testCiphertext || body.Bank[0]["bank_dek_enc"] != testDekEnc {
		t.Errorf("Envelope fehlt: %v", body.Bank[0])
	}
	if body.Bank[1] != nil {
		t.Errorf("Mitglied ohne Bankdaten hat Envelope: %v", body.Bank[1])
	}
}

func TestExport_SpielerVerboten(t *testing.T) {
	db := testutil.NewDB(t)
	srv := prodserver.New(t, db)
	tok := testutil.Token(t, 9, "standard", []string{"spieler"})
	if res := testutil.Get(t, srv, "/api/members/export", tok); res.StatusCode != http.StatusForbidden {
		t.Errorf("status %d, want 403", res.StatusCode)
	}
}

// Telefonnummern folgen der Sichtbarkeit wie GET /api/members/{id}: Kassierer sieht
// nicht freigegebene Nummern nicht, Vorstand schon.
func TestExport_TelefonNurBeiFreigabe(t *testing.T) {
	db := testutil.NewDB(t)
	uid := testutil.CreateUser(t, db, "standard")
	testutil.CreateMember(t, db, uid)
	if _, err := db.Exec(`INSERT INTO user_phones (user_id, label, number) VALUES (?, 'Mobil', '0170 0000000')`, uid); err != nil {
		t.Fatal(err)
	}
	srv := prodserver.New(t, db)

	get := func(fns []string) string {
		t.Helper()
		res := testutil.Get(t, srv, "/api/members/export", testutil.Token(t, 999, "standard", fns))
		var body exportResp
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return cell(t, body, 0, "Telefon")
	}
	if got := get([]string{"kassierer"}); got != "" {
		t.Errorf("Kassierer sieht nicht freigegebene Nummer: %q", got)
	}
	if got := get([]string{"vorstand"}); got != "Mobil: 0170 0000000" {
		t.Errorf("Vorstand Telefon = %q", got)
	}
	db.Exec(`INSERT INTO user_visibility (user_id, phones_visible) VALUES (?, 1)`, uid)
	if got := get([]string{"kassierer"}); got != "Mobil: 0170 0000000" {
		t.Errorf("Kassierer bei Freigabe = %q", got)
	}
}
