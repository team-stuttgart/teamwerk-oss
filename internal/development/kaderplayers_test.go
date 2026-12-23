package development_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Die Kader-Übersicht liefert je Spieler das Konto (für den Personen-Chip wie
// im Reiter „Team“) und sortiert wie die Team-Liste nach Vor-, dann Nachname.
func TestListRounds_SpielerMitKontoUndReihenfolge(t *testing.T) {
	e := newEnv(t)
	uid := testutil.CreateUser(t, e.db, "standard")
	withUser := testutil.CreateMemberWithFields(t, e.db, testutil.MemberOpts{FirstName: "Anna", LastName: "Zett", UserID: uid})
	testutil.AddKaderMember(t, e.db, e.kaderA, withUser)
	closedUID := testutil.CreateUser(t, e.db, "standard")
	if _, err := e.db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP, can_login = 0 WHERE id = ?`, closedUID); err != nil {
		t.Fatal(err)
	}
	closed := testutil.CreateMemberWithFields(t, e.db, testutil.MemberOpts{FirstName: "Bernd", LastName: "Abel", UserID: closedUID})
	testutil.AddKaderMember(t, e.db, e.kaderA, closed)

	out := e.want(http.MethodGet, fmt.Sprintf("/api/kader/%d/development-rounds", e.kaderA), e.tokA, nil, http.StatusOK)
	var order []int
	users := map[int]int{}
	for _, it := range out["players"].([]any) {
		p := it.(map[string]any)
		id := int(p["member_id"].(float64))
		order = append(order, id)
		users[id] = int(p["user_id"].(float64))
	}
	if users[withUser] != uid {
		t.Errorf("user_id Anna = %d, erwartet %d", users[withUser], uid)
	}
	if users[closed] != 0 {
		t.Errorf("geschlossenes Konto liefert user_id %d, erwartet 0", users[closed])
	}
	if users[e.p1] != 0 {
		t.Errorf("Spieler ohne Konto liefert user_id %d", users[e.p1])
	}
	// Anna Zett vor Bernd Abel (Vorname zuerst), erweiterter Kader (p2) zuletzt.
	idx := map[int]int{}
	for i, id := range order {
		idx[id] = i
	}
	if idx[withUser] > idx[closed] {
		t.Errorf("Reihenfolge nicht nach Vorname: %v", order)
	}
	if order[len(order)-1] != e.p2 {
		t.Errorf("erweiterter Kader nicht zuletzt: %v", order)
	}
}

func TestListRounds_FremderKaderVerboten(t *testing.T) {
	e := newEnv(t)
	e.want(http.MethodGet, fmt.Sprintf("/api/kader/%d/development-rounds", e.kaderA), e.tokB, nil, http.StatusNotFound)
}
