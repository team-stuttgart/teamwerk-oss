package members_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestUpdateMember_Extern_FunktionenNachEigenschaft: bei Status extern bleiben
// nur Funktionen mit „extern erlaubt“ (club_functions.extern_allowed) — auch
// eine neu angelegte; vorstand wird wie bisher verworfen.
func TestUpdateMember_Extern_FunktionenNachEigenschaft(t *testing.T) {
	database := testutil.NewDB(t)
	if _, err := database.Exec(`INSERT INTO club_functions (key, label, scope, extern_allowed)
		VALUES ('helfer', 'Externe Helfer', 'verein', 1)`); err != nil {
		t.Fatal(err)
	}
	memberID := testutil.CreateMember(t, database, 0)
	vorstandID := testutil.CreateUser(t, database, "standard")
	tok := testutil.Token(t, vorstandID, "standard", []string{"vorstand"})
	srv := newMembersServer(t, database)

	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d", memberID), tok,
		map[string]any{
			"first_name":     "Max",
			"last_name":      "Mustermann",
			"status":         "extern",
			"join_date":      "2026-01-01",
			"club_functions": []string{"helfer", "trainer", "vorstand"},
		})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("PUT: expected 204, got %d", res.StatusCode)
	}
	var got string
	database.QueryRow(`SELECT COALESCE(GROUP_CONCAT(function, ','), '') FROM
		(SELECT function FROM member_club_functions WHERE member_id = ? ORDER BY function)`, memberID).Scan(&got)
	if got != "helfer,trainer" {
		t.Errorf("Funktionen = %q, erwartet helfer,trainer", got)
	}
	if strings.Contains(got, "vorstand") {
		t.Error("vorstand darf an einem externen Mitglied nicht gespeichert werden")
	}
}
