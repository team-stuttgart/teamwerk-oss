package auth_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
)

// TestDeleteUser_MitChatVerlauf: ein Nutzer mit eigenen Nachrichten, einer
// Antwort eines anderen darauf, Lesebestätigungen und Mitgliedschaft lässt
// sich löschen. Seine Nachrichten fallen weg, die Antwort des anderen bleibt
// ohne Bezug, die Unterhaltung bleibt bestehen. Vorher scheiterte das am
// Fremdschlüssel messages.sender_id mit 500.
func TestDeleteUser_MitChatVerlauf(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	ownerID := testutil.CreateUser(t, db, "standard")
	targetID := testutil.CreateUser(t, db, "standard")

	mustExec := func(q string, args ...any) int64 {
		t.Helper()
		res, err := db.Exec(q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	conv := mustExec(`INSERT INTO conversations (type, name, created_by) VALUES ('group', 'Team', ?)`, ownerID)
	mustExec(`INSERT INTO conversation_members (conversation_id, user_id) VALUES (?, ?), (?, ?)`, conv, ownerID, conv, targetID)
	own := mustExec(`INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'Hallo')`, conv, targetID)
	mustExec(`INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'Zweite')`, conv, targetID)
	reply := mustExec(`INSERT INTO messages (conversation_id, sender_id, body, reply_to_id) VALUES (?, ?, 'Antwort', ?)`, conv, ownerID, own)
	mustExec(`INSERT INTO message_reads (message_id, user_id) VALUES (?, ?)`, reply, targetID)
	mustExec(`INSERT INTO message_reads (message_id, user_id) VALUES (?, ?)`, own, ownerID)

	srv := newAuthServer(t, db)
	res := testutil.Do(t, srv, http.MethodDelete, "/api/users/"+itoa(targetID),
		testutil.Token(t, adminID, "admin", nil), nil)
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("erwartet 204, bekommen %d", res.StatusCode)
	}

	count := func(q string, args ...any) int {
		var n int
		if err := db.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM users WHERE id = ?`, targetID); n != 0 {
		t.Error("Nutzer existiert noch")
	}
	if n := count(`SELECT COUNT(*) FROM messages WHERE sender_id = ?`, targetID); n != 0 {
		t.Errorf("%d eigene Nachrichten übrig", n)
	}
	var replyTo *int64
	if err := db.QueryRow(`SELECT reply_to_id FROM messages WHERE id = ?`, reply).Scan(&replyTo); err != nil {
		t.Fatalf("Antwort des anderen fehlt: %v", err)
	}
	if replyTo != nil {
		t.Errorf("reply_to_id = %d, erwartet NULL", *replyTo)
	}
	if n := count(`SELECT COUNT(*) FROM conversation_members WHERE conversation_id = ? AND user_id = ?`, conv, ownerID); n != 1 {
		t.Error("Mitgliedschaft des anderen darf nicht verschwinden")
	}
}

// TestDeleteUser_InhalteBlockieren_409: hängen Inhalte am Nutzer, die das
// Löschen bewusst nicht auflöst (hier: eine von ihm angelegte Unterhaltung),
// antwortet die Route mit 409 und nennt sie — und löscht nichts.
func TestDeleteUser_InhalteBlockieren_409(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	targetID := testutil.CreateUser(t, db, "standard")
	testutil.CreateRefreshToken(t, db, targetID)
	if _, err := db.Exec(`INSERT INTO conversations (type, name, created_by) VALUES ('group', 'Eigene', ?)`, targetID); err != nil {
		t.Fatal(err)
	}

	srv := newAuthServer(t, db)
	res := testutil.Do(t, srv, http.MethodDelete, "/api/users/"+itoa(targetID),
		testutil.Token(t, adminID, "admin", nil), nil)
	defer res.Body.Close()
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("erwartet 409, bekommen %d", res.StatusCode)
	}
	var body struct {
		Error   string `json:"error"`
		Content []struct {
			Kind  string `json:"kind"`
			Count int    `json:"count"`
		} `json:"content"`
	}
	json.NewDecoder(res.Body).Decode(&body) //nolint:errcheck
	if body.Error != "user_has_content" || len(body.Content) != 1 || body.Content[0].Kind != "conversations" || body.Content[0].Count != 1 {
		t.Fatalf("Antwort = %+v, erwartet user_has_content mit conversations: 1", body)
	}
	if refreshTokenCount(t, db, targetID) != 1 {
		t.Error("bei 409 darf nichts gelöscht werden (Refresh-Token weg)")
	}
}
