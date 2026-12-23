package chat_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Wer aus einer Gruppe entfernt wurde, behält den Verlauf bis zum Austritt,
// liest aber keine Nachrichten, die danach geschrieben werden.
func TestLeftMember_SiehtNurVerlaufBisAustritt(t *testing.T) {
	db := testutil.NewDB(t)
	creator := testutil.CreateUser(t, db, "standard")
	removed := testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", creator, removed)
	_, routes := newChatServer(t, db)
	srv := testutil.NewServer(t, routes)

	mustExec := func(q string, args ...any) int {
		res, err := db.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return int(id)
	}
	before := mustExec(`INSERT INTO messages (conversation_id, sender_id, body, sent_at) VALUES (?, ?, 'vorher', datetime('now','-2 hours'))`, conv, creator)
	mustExec(`UPDATE conversation_members SET left_at = datetime('now','-1 hour') WHERE conversation_id = ? AND user_id = ?`, conv, removed)
	after := mustExec(`INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'nachher')`, conv, creator)

	tok := testutil.Token(t, removed, "standard", nil)
	res := testutil.Get(t, srv, "/api/chat/conversations/"+itoa(conv)+"/messages", tok)
	var msgs []struct {
		ID int `json:"id"`
	}
	json.NewDecoder(res.Body).Decode(&msgs)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("Verlauf: expected 200, got %d", res.StatusCode)
	}
	if len(msgs) != 1 || msgs[0].ID != before {
		t.Errorf("erwartet nur die Nachricht vor dem Austritt (%d), bekam %+v", before, msgs)
	}

	if res := testutil.Get(t, srv, "/api/chat/messages/"+itoa(after), tok); res.StatusCode != http.StatusForbidden {
		t.Errorf("Nachricht nach Austritt: expected 403, got %d", res.StatusCode)
	}
	if res := testutil.Get(t, srv, "/api/chat/messages/"+itoa(before), tok); res.StatusCode != http.StatusOK {
		t.Errorf("Nachricht vor Austritt: expected 200, got %d", res.StatusCode)
	}
}

// Ein ausgetretener Ersteller darf die Gruppe nicht weiter verwalten.
func TestLeftCreator_VerwaltetNichtMehr(t *testing.T) {
	db := testutil.NewDB(t)
	creator := testutil.CreateUser(t, db, "standard")
	member := testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", creator, member)
	if _, err := db.Exec(`UPDATE conversation_members SET left_at = CURRENT_TIMESTAMP WHERE conversation_id = ? AND user_id = ?`, conv, creator); err != nil {
		t.Fatal(err)
	}
	_, routes := newChatServer(t, db)
	srv := testutil.NewServer(t, routes)

	res := testutil.Do(t, srv, http.MethodDelete, "/api/chat/conversations/"+itoa(conv)+"/members/"+itoa(member), testutil.Token(t, creator, "standard", nil), nil)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("RemoveMember durch ausgetretenen Ersteller: expected 403, got %d", res.StatusCode)
	}
	if memberLeftAt(t, db, conv, member).Valid {
		t.Error("Mitglied darf nicht entfernt worden sein")
	}
}
