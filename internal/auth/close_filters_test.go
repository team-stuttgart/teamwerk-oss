package auth_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// closeAs schließt das Konto über die echte Route (Vorstand mit Block).
func closeAs(t *testing.T, srvURL func(method, path, tok string, body any) int, actorTok string, id int) {
	t.Helper()
	if c := srvURL(http.MethodPost, closeURL(id), actorTok, map[string]string{}); c != http.StatusNoContent {
		t.Fatalf("close %d: %d", id, c)
	}
}

func TestClosedAccounts_ListenUndAuswahl(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	open := testutil.CreateUser(t, db, "standard")
	gone := testutil.CreateUser(t, db, "standard")
	mustExecT(t, db, `UPDATE users SET first_name='Offen', last_name='Konto' WHERE id=?`, open)
	mustExecT(t, db, `UPDATE users SET first_name='Gehend', last_name='Konto' WHERE id=?`, gone)
	srv := newAuthServer(t, db)
	tok := testutil.Token(t, actor, "standard", []string{"vorstand"})
	do := func(method, path, token string, body any) int {
		res := testutil.Do(t, srv, method, path, token, body)
		res.Body.Close()
		return res.StatusCode
	}
	closeAs(t, do, tok, gone)

	ids := func(path string) map[int]bool {
		res := testutil.Get(t, srv, path, tok)
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: %d", path, res.StatusCode)
		}
		out := map[int]bool{}
		var raw json.RawMessage
		json.NewDecoder(res.Body).Decode(&raw)
		var obj struct {
			Items []struct {
				ID       int     `json:"id"`
				ClosedAt *string `json:"closed_at"`
			} `json:"items"`
		}
		if json.Unmarshal(raw, &obj) == nil && obj.Items != nil {
			for _, u := range obj.Items {
				out[u.ID] = u.ClosedAt != nil
			}
			return out
		}
		var arr []struct {
			ID int `json:"id"`
		}
		json.Unmarshal(raw, &arr)
		for _, u := range arr {
			out[u.ID] = false
		}
		return out
	}

	// 3.5: Default offen, closed nur geschlossene, all beide, ungültig 400
	def := ids("/api/users")
	if _, has := def[gone]; has {
		t.Errorf("Default darf kein geschlossenes Konto enthalten: %v", def)
	}
	if _, has := def[open]; !has {
		t.Errorf("Default muss das offene Konto enthalten: %v", def)
	}
	if got := ids("/api/users?status=closed"); len(got) != 1 || !got[gone] {
		t.Errorf("status=closed: %v", got)
	}
	if got := ids("/api/users?status=all"); len(got) < 3 {
		t.Errorf("status=all: %v", got)
	}
	if c := do(http.MethodGet, "/api/users?status=bogus", tok, nil); c != http.StatusBadRequest {
		t.Errorf("ungültiger Filter: erwartet 400, bekommen %d", c)
	}
	// Picker
	if got := ids("/api/users/picker"); got[gone] {
		t.Error("Picker zeigt geschlossenes Konto")
	}
	if _, ok := ids("/api/users/picker")[open]; !ok {
		t.Error("Picker muss offenes Konto zeigen")
	}
	// Chat-Kontaktsuche
	if _, has := ids("/api/chat/users?q=Konto")[gone]; has {
		t.Error("Chat-Kontakte zeigen geschlossenes Konto")
	}
	if _, has := ids("/api/chat/users?q=Konto")[open]; !has {
		t.Error("Chat-Kontakte müssen offenes Konto zeigen")
	}
}

func TestClosedAccounts_DirektnachrichtGesperrt(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	sender := testutil.CreateUser(t, db, "admin") // admin: hasClubWideContact
	gone := testutil.CreateUser(t, db, "standard")
	// bestehende Direktkonversation vor dem Schließen
	conv := mustExecT(t, db, `INSERT INTO conversations (type, created_by) VALUES ('direct', ?)`, sender)
	mustExecT(t, db, `INSERT INTO conversation_members (conversation_id, user_id) VALUES (?, ?), (?, ?)`, conv, sender, conv, gone)
	srv := newAuthServer(t, db)
	do := func(method, path, token string, body any) int {
		res := testutil.Do(t, srv, method, path, token, body)
		res.Body.Close()
		return res.StatusCode
	}
	closeAs(t, do, testutil.Token(t, actor, "standard", []string{"vorstand"}), gone)
	adminTok := testutil.Token(t, sender, "admin", nil)

	if c := do(http.MethodPost, "/api/chat/conversations", adminTok, map[string]any{"type": "direct", "userId": gone}); c != http.StatusConflict {
		t.Errorf("neue Direktkonversation: erwartet 409, bekommen %d", c)
	}
	if c := do(http.MethodPost, "/api/chat/conversations/"+itoa(int(conv))+"/messages", adminTok, map[string]any{"body": "Hallo"}); c != http.StatusConflict {
		t.Errorf("Nachricht in bestehende Direktkonversation: erwartet 409, bekommen %d", c)
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM messages WHERE conversation_id=?`, conv); n != 0 {
		t.Error("es darf keine Nachricht entstanden sein")
	}
}
