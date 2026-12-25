package chat_test

import (
	"crypto/ed25519"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/chat"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func e2eeServer(t *testing.T, db *sql.DB, mode string) *httptest.Server {
	t.Helper()
	cfg := testutil.TestConfig()
	cfg.ChatE2EE = mode
	h := chat.NewHandler(db, hub.NewHub(), cfg)
	return testutil.NewServer(t, func(r chi.Router) {
		r.Get("/api/chat/e2ee/me", h.E2EEMe)
		r.Get("/api/chat/e2ee/pending", h.PendingShares)
		r.Post("/api/chat/e2ee/identity", h.CreateIdentity)
		r.Put("/api/chat/e2ee/backup", h.UpdateBackup)
		r.Get("/api/chat/search", h.Search)
		r.Get("/api/chat/search/encrypted", h.SearchEncrypted)
		r.Get("/api/chat/conversations", h.ListConversations)
		r.Get("/api/chat/conversations/{id}/keys", h.ConversationKeys)
		r.Post("/api/chat/conversations/{id}/epochs", h.CreateEpoch)
		r.Post("/api/chat/conversations/{id}/epochs/{epoch}/shares", h.ShareEpoch)
		r.Get("/api/chat/conversations/{id}/messages", h.ListMessages)
		r.Post("/api/chat/conversations/{id}/messages", h.SendMessage)
		r.Post("/api/chat/conversations/{id}/members", h.AddMember)
		r.Delete("/api/chat/conversations/{id}/members/{uid}", h.RemoveMember)
		r.Post("/api/chat/conversations/{id}/polls", h.CreatePoll)
		r.Put("/api/chat/messages/{id}", h.EditMessage)
		r.Get("/api/chat/messages/{id}", h.GetMessage)
		r.Delete("/api/chat/messages/{id}", h.DeleteMessage)
	})
}

func b64(n int) string { return base64.StdEncoding.EncodeToString(make([]byte, n)) }

func wantStatus(t *testing.T, res *http.Response, want int, code string) {
	t.Helper()
	defer res.Body.Close()
	var body struct {
		Error string `json:"error"`
	}
	json.NewDecoder(res.Body).Decode(&body)
	if res.StatusCode != want || (code != "" && body.Error != code) {
		t.Fatalf("erwartet %d %q, bekam %d %q", want, code, res.StatusCode, body.Error)
	}
}

func identityBody(replace bool) map[string]any {
	return map[string]any{"kemPub": b64(1216), "signPub": b64(32), "selfSig": b64(64), "backup": "geheim", "replace": replace}
}

func newIdentity(t *testing.T, srv *httptest.Server, tok string, replace bool) int {
	t.Helper()
	res := testutil.Post(t, srv, "/api/chat/e2ee/identity", tok, identityBody(replace))
	defer res.Body.Close()
	var out struct {
		KeyID int `json:"keyId"`
	}
	json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != http.StatusCreated || out.KeyID == 0 {
		t.Fatalf("Schlüssel anlegen: %d", res.StatusCode)
	}
	return out.KeyID
}

func envelopeFor(epoch, keyID int) string {
	b, _ := json.Marshal(map[string]any{"v": 1, "e": epoch, "k": keyID, "iv": b64(12), "ct": b64(80), "s": b64(64)})
	return string(b)
}

func wrapFor(uid int, keyID any) map[string]any {
	if keyID == nil {
		return map[string]any{"userId": uid, "keyId": nil}
	}
	return map[string]any{"userId": uid, "keyId": keyID, "wrapped": b64(1180), "sig": b64(64)}
}

func TestE2EE_KlartextWirdAbgelehnt(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a, b)
	tok := testutil.Token(t, a, "standard", nil)

	on := e2eeServer(t, db, "on")
	path := "/api/chat/conversations/" + itoa(conv)
	wantStatus(t, testutil.Post(t, on, path+"/messages", tok, map[string]any{"body": "Klartext"}), 400, "encryption_required")
	wantStatus(t, testutil.Post(t, on, path+"/polls", tok, map[string]any{"question": "Wann?", "options": []string{"a", "b"}}), 400, "encryption_required")
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM messages`).Scan(&n)
	if n != 0 {
		t.Errorf("abgelehnter Klartext wurde gespeichert")
	}

	// Vorbereitung: Klartext wie bisher, Umschläge noch nicht.
	prep := e2eeServer(t, db, "prepare")
	wantStatus(t, testutil.Post(t, prep, path+"/messages", tok, map[string]any{"enc": envelopeFor(1, 1)}), 409, "encryption_off")
	wantStatus(t, testutil.Post(t, prep, path+"/messages", tok, map[string]any{"body": "Klartext"}), 201, "")
}

func TestE2EE_IdentitaetNurEinmalUndNurFuerSichSelbst(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	tokA, tokB := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil)

	wantStatus(t, testutil.Post(t, e2eeServer(t, db, ""), "/api/chat/e2ee/identity", tokA, identityBody(false)), 409, "encryption_off")

	srv := e2eeServer(t, db, "on")
	first := newIdentity(t, srv, tokA, false)
	wantStatus(t, testutil.Post(t, srv, "/api/chat/e2ee/identity", tokA, identityBody(false)), 409, "identity_exists")
	if second := newIdentity(t, srv, tokA, true); second == first {
		t.Error("Ersetzen muss einen neuen Schlüssel ergeben")
	}
	var backup string
	db.QueryRow(`SELECT backup FROM chat_identity_keys WHERE id = ?`, first).Scan(&backup)
	if backup != "" {
		t.Error("Sicherung des widerrufenen Schlüssels bleibt liegen")
	}
	wantStatus(t, testutil.Post(t, srv, "/api/chat/e2ee/identity", tokB, map[string]any{"kemPub": "kurz"}), 400, "validation")
}

func TestE2EE_GruppeWechseltSchluesselBeiMitgliederwechsel(t *testing.T) {
	db := testutil.NewDB(t)
	a, b, c := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a, b, c)
	srv := e2eeServer(t, db, "on")
	tokA, tokB, tokC := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil), testutil.Token(t, c, "standard", nil)
	kA, kB := newIdentity(t, srv, tokA, false), newIdentity(t, srv, tokB, false)
	path := "/api/chat/conversations/" + itoa(conv)

	// Ohne Chat-Schlüssel keine Nachricht.
	wantStatus(t, testutil.Post(t, srv, path+"/messages", tokA, map[string]any{"enc": envelopeFor(1, kA)}), 409, "epoch_stale")
	// Ein vergessenes Mitglied (C hat noch keinen Schlüssel) wird abgelehnt.
	wantStatus(t, testutil.Post(t, srv, path+"/epochs", tokA, map[string]any{"epoch": 1, "members": []any{wrapFor(a, kA), wrapFor(b, kB)}}), 409, "epoch_stale")
	members := []any{wrapFor(a, kA), wrapFor(b, kB), wrapFor(c, nil)}
	wantStatus(t, testutil.Post(t, srv, path+"/epochs", tokA, map[string]any{"epoch": 1, "members": members}), 201, "")
	wantStatus(t, testutil.Post(t, srv, path+"/messages", tokA, map[string]any{"enc": envelopeFor(1, kA)}), 201, "")
	// Fremder Absenderschlüssel.
	wantStatus(t, testutil.Post(t, srv, path+"/messages", tokA, map[string]any{"enc": envelopeFor(1, kB)}), 409, "epoch_stale")

	var body, enc string
	db.QueryRow(`SELECT body, enc_body FROM messages WHERE enc_body IS NOT NULL`).Scan(&body, &enc)
	if body != "Verschlüsselte Nachricht" || !strings.Contains(enc, `"ct"`) {
		t.Errorf("gespeichert: body=%q", body)
	}

	// C bekommt den Schlüssel nachgereicht, sobald ein eigener existiert.
	kC := newIdentity(t, srv, tokC, false)
	res := testutil.Get(t, srv, "/api/chat/e2ee/pending", tokB)
	var pending []struct {
		ConversationID int `json:"conversationId"`
		Key            struct {
			KeyID int `json:"keyId"`
		} `json:"key"`
	}
	json.NewDecoder(res.Body).Decode(&pending)
	res.Body.Close()
	if len(pending) != 1 || pending[0].ConversationID != conv || pending[0].Key.KeyID != kC {
		t.Fatalf("ausstehend: %+v", pending)
	}
	wantStatus(t, testutil.Post(t, srv, path+"/epochs/1/shares", tokC, wrapFor(c, kC)), 409, "conflict")
	wantStatus(t, testutil.Post(t, srv, path+"/epochs/1/shares", tokB, wrapFor(c, kC)), 204, "")
	wantStatus(t, testutil.Post(t, srv, path+"/epochs/1/shares", tokB, wrapFor(c, kC)), 409, "conflict")

	// Nach dem Entfernen von C gilt der alte Schlüssel nicht mehr.
	wantStatus(t, testutil.Delete(t, srv, path+"/members/"+itoa(c), tokA), 204, "")
	wantStatus(t, testutil.Post(t, srv, path+"/messages", tokA, map[string]any{"enc": envelopeFor(1, kA)}), 409, "epoch_stale")
	wantStatus(t, testutil.Post(t, srv, path+"/epochs", tokA, map[string]any{"epoch": 2, "members": []any{wrapFor(a, kA), wrapFor(b, kB), wrapFor(c, kC)}}), 409, "epoch_stale")
	wantStatus(t, testutil.Post(t, srv, path+"/epochs", tokC, map[string]any{"epoch": 2}), 403, "forbidden")
	wantStatus(t, testutil.Post(t, srv, path+"/epochs", tokA, map[string]any{"epoch": 2, "members": []any{wrapFor(a, kA), wrapFor(b, kB)}}), 201, "")

	// Auch ein ersetzter Konto-Schlüssel erzwingt eine neue Generation.
	newIdentity(t, srv, tokB, true)
	wantStatus(t, testutil.Post(t, srv, path+"/messages", tokA, map[string]any{"enc": envelopeFor(2, kA)}), 409, "epoch_stale")
}

func TestE2EE_NeuesMitgliedSiehtKeinenAltenVerlauf(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "admin"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a)
	if _, err := db.Exec(`INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'vor dem Beitritt')`, conv, a); err != nil {
		t.Fatal(err)
	}
	srv := e2eeServer(t, db, "on")
	path := "/api/chat/conversations/" + itoa(conv)
	wantStatus(t, testutil.Post(t, srv, path+"/members", testutil.Token(t, a, "admin", nil), map[string]any{"userId": b}), 204, "")

	tokB := testutil.Token(t, b, "standard", nil)
	res := testutil.Get(t, srv, path+"/messages", tokB)
	var msgs []struct {
		Preview string `json:"preview"`
	}
	json.NewDecoder(res.Body).Decode(&msgs)
	res.Body.Close()
	if len(msgs) != 1 || msgs[0].Preview != "wurde hinzugefügt" {
		t.Errorf("neues Mitglied sieht: %+v", msgs)
	}
	res = testutil.Get(t, srv, "/api/chat/search?q=Beitritt", tokB)
	var found struct {
		Total int `json:"total"`
	}
	json.NewDecoder(res.Body).Decode(&found)
	res.Body.Close()
	if found.Total != 0 {
		t.Error("Suche findet Nachrichten vor dem Beitritt")
	}
}

func TestE2EE_BearbeitenLoeschenUmfrage(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a, b)
	srv := e2eeServer(t, db, "on")
	tokA, tokB := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil)
	kA, kB := newIdentity(t, srv, tokA, false), newIdentity(t, srv, tokB, false)
	path := "/api/chat/conversations/" + itoa(conv)
	wantStatus(t, testutil.Post(t, srv, path+"/epochs", tokA, map[string]any{"epoch": 1, "members": []any{wrapFor(a, kA), wrapFor(b, kB)}}), 201, "")
	wantStatus(t, testutil.Post(t, srv, path+"/messages", tokA, map[string]any{"enc": envelopeFor(1, kA)}), 201, "")
	var id int
	db.QueryRow(`SELECT id FROM messages WHERE enc_body IS NOT NULL`).Scan(&id)
	msg := "/api/chat/messages/" + itoa(id)

	wantStatus(t, testutil.Put(t, srv, msg, tokA, map[string]any{"body": "Klartext"}), 400, "encryption_required")
	// Auch nach dem Abschalten wird eine verschlüsselte Nachricht nie Klartext.
	wantStatus(t, testutil.Put(t, e2eeServer(t, db, ""), msg, tokA, map[string]any{"body": "Klartext"}), 400, "encryption_required")
	wantStatus(t, testutil.Put(t, srv, msg, tokA, map[string]any{"enc": envelopeFor(1, kA)}), 204, "")

	wantStatus(t, testutil.Post(t, srv, path+"/polls", tokA, map[string]any{"enc": envelopeFor(1, kA), "optionCount": 1}), 400, "")
	wantStatus(t, testutil.Post(t, srv, path+"/polls", tokA, map[string]any{"enc": envelopeFor(1, kA), "optionCount": 3}), 201, "")
	var labels string
	db.QueryRow(`SELECT group_concat(label) FROM chat_poll_options`).Scan(&labels)
	if labels != "1,2,3" {
		t.Errorf("Optionen: %q", labels)
	}

	wantStatus(t, testutil.Delete(t, srv, msg, tokA), 204, "")
	var enc sql.NullString
	db.QueryRow(`SELECT enc_body FROM messages WHERE id = ?`, id).Scan(&enc)
	if enc.Valid {
		t.Error("Umschlag einer gelöschten Nachricht bleibt gespeichert")
	}

	// Die Schlüssel eines Chats sehen nur Mitglieder.
	c := testutil.CreateUser(t, db, "standard")
	tokC := testutil.Token(t, c, "standard", nil)
	wantStatus(t, testutil.Get(t, srv, path+"/keys", tokC), 403, "forbidden")
	res := testutil.Get(t, srv, "/api/chat/search/encrypted", tokC)
	var hits []any
	json.NewDecoder(res.Body).Decode(&hits)
	res.Body.Close()
	if len(hits) != 0 {
		t.Error("fremde Umschläge in der Suche")
	}
}

func TestE2EE_MeldungNurAnZustaendigeNieAnGemeldete(t *testing.T) {
	db := testutil.NewDB(t)
	reporter, reported, officer := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", reporter, reported)
	res, err := db.Exec(`INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'x')`, conv, reported)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	msg := "/api/chat/messages/" + itoa(int(id))

	cfg := testutil.TestConfig()
	cfg.ChatE2EE = "on"
	h := chat.NewHandler(db, hub.NewHub(), cfg)
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Post("/api/chat/e2ee/identity", h.CreateIdentity)
		r.Get("/api/chat/messages/{id}/report-recipients", h.ReportRecipients)
		r.Post("/api/chat/messages/{id}/report", h.ReportMessage)
		r.Get("/api/chat/reports", h.ListReports)
		r.Post("/api/chat/reports/{id}/close", h.CloseReport)
	})
	tokR, tokD, tokO := testutil.Token(t, reporter, "standard", nil), testutil.Token(t, reported, "standard", nil), testutil.Token(t, officer, "standard", nil)
	newIdentity(t, srv, tokR, false)
	kD, kO := newIdentity(t, srv, tokD, false), newIdentity(t, srv, tokO, false)

	// Gemeldete Person ist selbst im Vorstand: sie zählt nicht als Empfänger.
	makeOfficer := func(uid int) {
		m, err := db.Exec(`INSERT INTO members (first_name, last_name, user_id, join_date) VALUES ('Max', 'Mustermann', ?, '2020-01-01')`, uid)
		if err != nil {
			t.Fatal(err)
		}
		mid, _ := m.LastInsertId()
		if _, err := db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, 'vorstand')`, mid); err != nil {
			t.Fatal(err)
		}
	}
	makeOfficer(reported)
	wantStatus(t, testutil.Get(t, srv, msg+"/report-recipients", tokR), 409, "no_report_recipient")
	makeOfficer(officer)
	wantStatus(t, testutil.Get(t, srv, msg+"/report-recipients", tokR), 200, "")
	wantStatus(t, testutil.Get(t, srv, msg+"/report-recipients", tokO), 404, "not_found") // kein Mitglied
	wantStatus(t, testutil.Get(t, srv, msg+"/report-recipients", tokD), 403, "forbidden") // eigene Nachricht

	body := func(uid, key int) map[string]any {
		return map[string]any{"sealed": b64(100), "recipients": []any{wrapFor(uid, key)}}
	}
	wantStatus(t, testutil.Post(t, srv, msg+"/report", tokR, body(reported, kD)), 400, "validation")
	wantStatus(t, testutil.Post(t, srv, msg+"/report", tokR, body(officer, kO)), 201, "")
	wantStatus(t, testutil.Post(t, srv, msg+"/report", tokR, body(officer, kO)), 409, "already_reported")

	count := func(tok string) int {
		res := testutil.Get(t, srv, "/api/chat/reports", tok)
		defer res.Body.Close()
		var list []any
		json.NewDecoder(res.Body).Decode(&list)
		return len(list)
	}
	if count(tokO) != 1 || count(tokD) != 0 {
		t.Error("Meldung falsch sichtbar")
	}
	// Ein (gemeldeter) Admin in der Ansicht der zuständigen Person sieht nichts.
	raw, err := auth.IssueImpersonationToken(testutil.TestJWTSecret, officer, "o@test.local", "standard", rights.Grant{}, false, reported)
	if err != nil {
		t.Fatal(err)
	}
	wantStatus(t, testutil.Get(t, srv, "/api/chat/reports", "Bearer "+raw), 403, "impersonated")
	wantStatus(t, testutil.Post(t, srv, "/api/chat/reports/1/close", "Bearer "+raw, nil), 403, "impersonated")
	wantStatus(t, testutil.Post(t, srv, "/api/chat/reports/1/close", tokD, nil), 404, "not_found")
	wantStatus(t, testutil.Post(t, srv, "/api/chat/reports/1/close", tokO, nil), 204, "")
}

// Wer neu dazukommt, sieht auch in der Chatliste nichts von vorher; wer
// ausgetreten ist, erfährt nicht mehr, wer heute dabei ist.
func TestE2EE_ListeUndSchluesselVerratenNichtsVonAusserhalb(t *testing.T) {
	db := testutil.NewDB(t)
	a, b, c := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a, b, c)
	if _, err := db.Exec(`INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'alter Klartext')`, conv, a); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE conversation_members SET history_after_id = (SELECT MAX(id) FROM messages) WHERE user_id = ?`, c); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE conversation_members SET left_at = CURRENT_TIMESTAMP WHERE user_id = ?`, b); err != nil {
		t.Fatal(err)
	}
	cfg := testutil.TestConfig()
	cfg.ChatE2EE = "on"
	h := chat.NewHandler(db, hub.NewHub(), cfg)
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Get("/api/chat/conversations", h.ListConversations)
		r.Get("/api/chat/conversations/{id}/keys", h.ConversationKeys)
	})
	read := func(uid int, path string) string {
		res := testutil.Get(t, srv, path, testutil.Token(t, uid, "standard", nil))
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		return string(raw)
	}
	if !strings.Contains(read(a, "/api/chat/conversations"), "alter Klartext") {
		t.Error("Gegenprobe: altes Mitglied sieht die Vorschau nicht")
	}
	if strings.Contains(read(c, "/api/chat/conversations"), "alter Klartext") {
		t.Error("neues Mitglied sieht den Verlauf in der Vorschau")
	}
	keys := "/api/chat/conversations/" + itoa(conv) + "/keys"
	if n := strings.Count(read(a, keys), `"name"`); n != 2 {
		t.Errorf("aktives Mitglied sieht %d Mitglieder, erwartet 2", n)
	}
	if n := strings.Count(read(b, keys), `"name"`); n != 0 {
		t.Errorf("ausgetretenes Mitglied sieht %d heutige Mitglieder", n)
	}
}

// Ein neuer Wiederherstellungscode braucht den Konto-Schlüssel, nicht nur die
// Sitzung, und lässt den Schlüssel selbst unverändert.
func TestE2EE_NeuerWiederherstellungscode(t *testing.T) {
	db := testutil.NewDB(t)
	a := testutil.CreateUser(t, db, "standard")
	tok := testutil.Token(t, a, "standard", nil)
	srv := e2eeServer(t, db, "on")
	const path = "/api/chat/e2ee/backup"
	pub, priv, _ := ed25519.GenerateKey(nil)
	sign := func(keyID int, backup string) map[string]any {
		msg := fmt.Sprintf("teamwerk-chat/v1/backup-update|%d|%d|%s", a, keyID, backup)
		return map[string]any{"backup": backup, "sig": base64.StdEncoding.EncodeToString(ed25519.Sign(priv, []byte(msg)))}
	}
	wantStatus(t, testutil.Put(t, srv, path, tok, sign(1, b64(60))), 404, "not_found")

	id := identityBody(false)
	id["signPub"] = base64.StdEncoding.EncodeToString(pub)
	wantStatus(t, testutil.Post(t, srv, "/api/chat/e2ee/identity", tok, id), 201, "")
	var keyID int
	var before string
	db.QueryRow(`SELECT id, backup FROM chat_identity_keys WHERE user_id = ?`, a).Scan(&keyID, &before)

	forged := sign(keyID, b64(60))
	forged["sig"] = b64(64)
	wantStatus(t, testutil.Put(t, srv, path, tok, forged), 403, "forbidden")
	wantStatus(t, testutil.Put(t, srv, path, tok, sign(keyID+1, b64(60))), 403, "forbidden")
	wantStatus(t, testutil.Put(t, srv, path, tok, map[string]any{"backup": ""}), 400, "validation")
	raw, err := auth.IssueImpersonationToken(testutil.TestJWTSecret, a, "a@test.local", "standard", rights.Grant{}, false, 99)
	if err != nil {
		t.Fatal(err)
	}
	wantStatus(t, testutil.Put(t, srv, path, "Bearer "+raw, sign(keyID, b64(60))), 403, "impersonated")
	var backup string
	db.QueryRow(`SELECT backup FROM chat_identity_keys WHERE id = ?`, keyID).Scan(&backup)
	if backup != before {
		t.Fatal("abgelehnte Anfrage hat die Sicherung geändert")
	}

	wantStatus(t, testutil.Put(t, srv, path, tok, sign(keyID, b64(60))), 204, "")
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM chat_identity_keys WHERE user_id = ? AND id = ? AND backup = ? AND revoked_at IS NULL`, a, keyID, b64(60)).Scan(&n)
	if n != 1 {
		t.Error("Sicherung nicht ersetzt oder Schlüssel verändert")
	}
}
