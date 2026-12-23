package members_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// Ein Bankdaten-Antrag ist nur der Envelope; Klartext (eigener Client) → 400,
// nichts gespeichert.
func TestCreateChangeRequest_BankdatenKlartext400(t *testing.T) {
	db := testutil.NewDB(t)
	ownerID := testutil.CreateUser(t, db, "standard")
	memberID := testutil.CreateMember(t, db, ownerID)
	srv := prodserver.New(t, db)
	tok := testutil.Token(t, ownerID, "standard", nil)
	path := fmt.Sprintf("/api/members/%d/change-request", memberID)

	for name, val := range map[string]any{
		"klartext":      map[string]string{"iban": "DE02120300000000202051", "account_holder": "Max Mustermann"},
		"gemischt":      map[string]string{"bank_ciphertext": "c", "bank_dek_enc": "d", "iban": "DE02120300000000202051"},
		"unvollständig": map[string]string{"bank_ciphertext": "c"},
	} {
		res := testutil.Post(t, srv, path, tok, map[string]any{"field_name": "bankdaten", "new_value": val})
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: erwartet 400, bekam %d", name, res.StatusCode)
		}
	}
	if n := draftCountFor(t, db, memberID, "bankdaten"); n != 0 {
		t.Errorf("kein Entwurf darf gespeichert sein, gefunden %d", n)
	}

	res := testutil.Post(t, srv, path, tok, map[string]any{"field_name": "bankdaten",
		"new_value": map[string]string{"bank_ciphertext": "c", "bank_dek_enc": "d"}})
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Errorf("Envelope: erwartet 201, bekam %d", res.StatusCode)
	}
}

// Annehmen: der Entwurf muss zum Mitglied im Pfad gehören, und ein
// Bankdaten-Entwurf braucht finanzen: write (nicht nur mitglieder: write).
func TestAcceptChangeRequest_BindungUndFinanzrecht(t *testing.T) {
	db := testutil.NewDB(t)
	ownerID := testutil.CreateUser(t, db, "standard")
	memberID := testutil.CreateMember(t, db, ownerID)
	otherMember := testutil.CreateMember(t, db, 0)
	// Wie CreateOrUpdateDraft: json.RawMessage wird als BLOB gespeichert.
	res, err := db.Exec(`INSERT INTO member_change_drafts (member_id, field_name, old_value, new_value) VALUES (?, 'bankdaten', ?, ?)`,
		memberID, []byte("null"), []byte(`{"bank_ciphertext":"c","bank_dek_enc":"d"}`))
	if err != nil {
		t.Fatal(err)
	}
	draftID, _ := res.LastInsertId()

	// Mitgliederwart: eigene Vereinsfunktion mit mitglieder: write, ohne Finanzen.
	fres, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('mitgliederwart', 'Mitgliederwart', 'verein')`)
	if err != nil {
		t.Fatal(err)
	}
	fid, _ := fres.LastInsertId()
	db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, 'mitglieder', 'write')`, fid)
	wartUser := testutil.CreateUser(t, db, "standard")
	wartMember := testutil.CreateMember(t, db, wartUser)
	db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, 'mitgliederwart')`, wartMember)
	wartTok := testutil.DBToken(t, db, wartUser)
	vorstandTok := testutil.Token(t, testutil.CreateUser(t, db, "standard"), "standard", []string{"vorstand"})
	srv := prodserver.New(t, db)

	accept := func(member int, tok string) int {
		r := testutil.Post(t, srv, fmt.Sprintf("/api/members/%d/change-drafts/%d/accept", member, draftID), tok, nil)
		r.Body.Close()
		return r.StatusCode
	}
	if got := accept(otherMember, vorstandTok); got != http.StatusNotFound {
		t.Errorf("fremde {id}: erwartet 404, bekam %d", got)
	}
	if got := accept(memberID, wartTok); got != http.StatusForbidden {
		t.Errorf("ohne Finanzrecht: erwartet 403, bekam %d", got)
	}
	if n := draftCountFor(t, db, memberID, "bankdaten"); n != 1 {
		t.Fatalf("Entwurf darf nicht verbraucht sein, gefunden %d", n)
	}
	if got := accept(memberID, vorstandTok); got != http.StatusOK {
		t.Errorf("Vorstand: erwartet 200, bekam %d", got)
	}
}

// Ein Trainer (ohne mitglieder: read) sucht vereinsweit nach Trainern, sieht
// aber keine Adressen — die Suche darf deshalb auch nicht über die Straße treffen.
func TestMemberSearch_TrainerKeinAdressOrakel(t *testing.T) {
	db := testutil.NewDB(t)
	otherTrainerUser := testutil.CreateUser(t, db, "standard")
	other := testutil.CreateMember(t, db, otherTrainerUser)
	db.Exec(`UPDATE members SET street = 'Geheimweg 7' WHERE id = ?`, other)
	db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, 'trainer')`, other)
	searcher := testutil.CreateUser(t, db, "standard")
	srv := prodserver.New(t, db)
	tok := testutil.Token(t, searcher, "standard", []string{"trainer"})

	res := testutil.Get(t, srv, "/api/members?club_function=trainer&search=Geheimweg", tok)
	var body struct {
		Total int `json:"total"`
	}
	json.NewDecoder(res.Body).Decode(&body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || body.Total != 0 {
		t.Errorf("Suche nach Straße als Trainer: status %d, total %d — want 200, 0", res.StatusCode, body.Total)
	}
}
