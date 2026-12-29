package chat_test

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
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
		r.Post("/api/chat/e2ee/devices", h.RegisterDevice)
		r.Put("/api/chat/e2ee/devices/{id}/keys", h.UpdateDeviceKeys)
		r.Delete("/api/chat/e2ee/devices/{id}", h.RemoveDevice)
		r.Post("/api/chat/e2ee/bundles", h.DeviceBundles)
		r.Get("/api/chat/e2ee/queue", h.DeviceQueue)
		r.Post("/api/chat/e2ee/queue/ack", h.AckQueue)
		r.Get("/api/chat/e2ee/resends", h.PendingResends)
		r.Put("/api/chat/e2ee/transfers/{transfer}", h.PutTransfer)
		r.Get("/api/chat/e2ee/transfers/{transfer}", h.GetTransfer)
		r.Get("/api/chat/conversations/{id}/devices", h.ConversationDevices)
		r.Post("/api/chat/messages/{id}/resend-request", h.RequestResend)
		r.Post("/api/chat/messages/{id}/envelopes", h.ResendMessage)
		r.Get("/api/chat/messages/{id}/report-recipients", h.ReportRecipients)
		r.Post("/api/chat/messages/{id}/report", h.ReportMessage)
		r.Get("/api/chat/reports", h.ListReports)
		r.Post("/api/chat/reports/{id}/close", h.CloseReport)
		r.Get("/api/chat/search", h.Search)
		r.Get("/api/chat/conversations", h.ListConversations)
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

func deviceBody(preKeys int) map[string]any {
	keys := []any{}
	for i := range preKeys {
		keys = append(keys, map[string]any{"id": i + 1, "key": b64(33)})
	}
	return map[string]any{
		"label": "Firefox auf Linux", "registration": 7, "identity": b64(33), "preKeys": keys,
		"signed": map[string]any{"id": 1, "key": b64(33), "sig": b64(64)},
		"kyber":  map[string]any{"id": 1, "key": b64(1569), "sig": b64(64)},
	}
}

func decodeInto(t *testing.T, res *http.Response, v any) {
	t.Helper()
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		t.Fatalf("Status %d", res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		t.Fatal(err)
	}
}

func newDevice(t *testing.T, srv *httptest.Server, tok string) int {
	t.Helper()
	var out struct {
		ID int `json:"id"`
	}
	decodeInto(t, testutil.Post(t, srv, "/api/chat/e2ee/devices", tok, deviceBody(2)), &out)
	return out.ID
}

// sendTo baut das Feld enc mit je einem Umschlag pro Gerät.
func sendTo(cid string, from int, devices, missing []int) string {
	env := []any{}
	for _, d := range devices {
		env = append(env, map[string]any{"d": d, "k": 3, "b": b64(80)})
	}
	b, _ := json.Marshal(map[string]any{"v": 2, "c": cid, "d": from, "f": b64(32), "devices": devices, "missing": missing, "env": env})
	return string(b)
}

// sendGroup baut eine Gruppennachricht: ein Inhalt für alle, Schlüssel nur an keyTo.
func sendGroup(cid string, from int, devices, missing, keyTo []int) string {
	var m map[string]any
	json.Unmarshal([]byte(sendTo(cid, from, keyTo, missing)), &m)
	m["devices"], m["g"] = devices, b64(100)
	b, _ := json.Marshal(m)
	return string(b)
}

type queued struct {
	ID        int    `json:"id"`
	MessageID int    `json:"messageId"`
	ConvID    int    `json:"conversationId"`
	ReportID  int    `json:"reportId"`
	UserID    int    `json:"userId"`
	DeviceID  int    `json:"deviceId"`
	Kind      int    `json:"kind"`
	Enc       string `json:"enc"`
}

func queueOf(t *testing.T, srv *httptest.Server, tok string, device int) []queued {
	t.Helper()
	var out []queued
	decodeInto(t, testutil.Get(t, srv, "/api/chat/e2ee/queue?device="+itoa(device), tok), &out)
	return out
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
	wantStatus(t, testutil.Post(t, prep, path+"/messages", tok, map[string]any{"enc": sendTo("m1", 1, nil, nil)}), 409, "encryption_off")
	wantStatus(t, testutil.Post(t, prep, path+"/messages", tok, map[string]any{"body": "Klartext"}), 201, "")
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

	srv := e2eeServer(t, db, "on")
	tokR, tokD, tokO := testutil.Token(t, reporter, "standard", nil), testutil.Token(t, reported, "standard", nil), testutil.Token(t, officer, "standard", nil)
	dR, dD, dO := newDevice(t, srv, tokR), newDevice(t, srv, tokD), newDevice(t, srv, tokO)
	if _, err := db.Exec(`INSERT INTO chat_franks (message_id, frank) VALUES (?, 'pruefwert')`, id); err != nil {
		t.Fatal(err)
	}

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

	body := func(from, to int) map[string]any {
		return map[string]any{"device": from, "sealed": b64(100), "env": []any{map[string]any{"d": to, "k": 3, "b": b64(80)}}}
	}
	wantStatus(t, testutil.Post(t, srv, msg+"/report", tokR, body(dR, dD)), 400, "validation")
	wantStatus(t, testutil.Post(t, srv, msg+"/report", tokR, body(dO, dO)), 400, "validation") // fremdes Gerät als Absender
	wantStatus(t, testutil.Post(t, srv, msg+"/report", tokR, body(dR, dO)), 201, "")
	wantStatus(t, testutil.Post(t, srv, msg+"/report", tokR, body(dR, dO)), 409, "already_reported")
	if q := queueOf(t, srv, tokO, dO); len(q) != 1 || q[0].ReportID == 0 || q[0].UserID != reporter {
		t.Errorf("Schlüssel der Meldung nicht zugestellt: %+v", q)
	}
	var list []struct {
		Franks []struct {
			MessageID int    `json:"messageId"`
			UserID    int    `json:"userId"`
			Frank     string `json:"frank"`
		} `json:"franks"`
	}
	decodeInto(t, testutil.Get(t, srv, "/api/chat/reports", tokO), &list)
	if len(list) != 1 || len(list[0].Franks) != 1 || list[0].Franks[0].UserID != reported || list[0].Franks[0].Frank != "pruefwert" {
		t.Errorf("Prüfwerte der Meldung: %+v", list)
	}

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
		r.Get("/api/chat/conversations/{id}/devices", h.ConversationDevices)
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
	keys := "/api/chat/conversations/" + itoa(conv) + "/devices"
	if n := strings.Count(read(a, keys), `"name"`); n != 2 {
		t.Errorf("aktives Mitglied sieht %d Mitglieder, erwartet 2", n)
	}
	if n := strings.Count(read(b, keys), `"name"`); n != 0 {
		t.Errorf("ausgetretenes Mitglied sieht %d heutige Mitglieder", n)
	}
}

func TestE2EE_GeraetMeldetSichAnUndAb(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	tokA, tokB := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil)
	const path = "/api/chat/e2ee/devices"
	wantStatus(t, testutil.Post(t, e2eeServer(t, db, ""), path, tokA, deviceBody(1)), 409, "encryption_off")
	srv := e2eeServer(t, db, "on")
	wantStatus(t, testutil.Post(t, srv, path, tokA, map[string]any{"label": "x"}), 400, "validation")
	raw, err := auth.IssueImpersonationToken(testutil.TestJWTSecret, a, "a@test.local", "standard", rights.Grant{}, false, b)
	if err != nil {
		t.Fatal(err)
	}
	wantStatus(t, testutil.Post(t, srv, path, "Bearer "+raw, deviceBody(1)), 403, "impersonated")

	first := newDevice(t, srv, tokA)
	state := func(id int) (state string, devices, preKeys int) {
		var out struct {
			State   string `json:"state"`
			Devices []any  `json:"devices"`
			PreKeys int    `json:"preKeys"`
		}
		decodeInto(t, testutil.Get(t, srv, "/api/chat/e2ee/me?device="+itoa(id), tokA), &out)
		return out.State, len(out.Devices), out.PreKeys
	}
	if s, n, k := state(first); s != "active" || n != 1 || k != 2 {
		t.Errorf("Zustand %q, %d Geräte, %d Vorschlüssel", s, n, k)
	}
	wantStatus(t, testutil.Get(t, srv, "/api/chat/e2ee/queue?device="+itoa(first), "Bearer "+raw), 403, "impersonated")
	wantStatus(t, testutil.Put(t, srv, path+"/"+itoa(first)+"/keys", tokA, map[string]any{"preKeys": []any{map[string]any{"id": 9, "key": b64(33)}}}), 204, "")
	wantStatus(t, testutil.Put(t, srv, path+"/"+itoa(first)+"/keys", tokA, map[string]any{"signed": map[string]any{"id": 2}}), 400, "validation")
	wantStatus(t, testutil.Put(t, srv, path+"/"+itoa(first)+"/keys", tokB, map[string]any{}), 404, "not_found")
	wantStatus(t, testutil.Delete(t, srv, path+"/"+itoa(first), tokB), 404, "not_found")
	if _, _, k := state(first); k != 3 {
		t.Errorf("%d Vorschlüssel nach dem Nachfüllen", k)
	}
	wantStatus(t, testutil.Delete(t, srv, path+"/"+itoa(first), tokA), 204, "")
	if s, n, _ := state(first); s != "removed" || n != 0 {
		t.Errorf("nach dem Abmelden: %q, %d Geräte", s, n)
	}

	// Höchstens zehn Geräte: das am längsten unbenutzte weicht.
	oldest := newDevice(t, srv, tokA)
	for range 10 {
		newDevice(t, srv, tokA)
	}
	if s, n, _ := state(oldest); s != "expired" || n != 10 {
		t.Errorf("ältestes Gerät %q bei %d Geräten", s, n)
	}
}

func TestE2EE_VorschluesselNurEinmalUndNurImGemeinsamenChat(t *testing.T) {
	db := testutil.NewDB(t)
	a, b, c := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	createGroupConv(t, db, "Team", a, b)
	srv := e2eeServer(t, db, "on")
	tokA, tokB := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil)
	dB := newDevice(t, srv, tokB)
	fetch := func() int {
		var out []struct {
			PreKey *struct {
				ID int `json:"id"`
			} `json:"preKey"`
		}
		decodeInto(t, testutil.Post(t, srv, "/api/chat/e2ee/bundles", tokA, map[string]any{"devices": []int{dB}}), &out)
		if len(out) != 1 {
			t.Fatalf("%d Pakete", len(out))
		}
		if out[0].PreKey == nil {
			return 0
		}
		return out[0].PreKey.ID
	}
	if x, y, z := fetch(), fetch(), fetch(); x != 1 || y != 2 || z != 0 {
		t.Errorf("ausgegebene Vorschlüssel: %d %d %d", x, y, z)
	}
	wantStatus(t, testutil.Post(t, srv, "/api/chat/e2ee/bundles", testutil.Token(t, c, "standard", nil), map[string]any{"devices": []int{dB}}), 403, "forbidden")
	wantStatus(t, testutil.Post(t, srv, "/api/chat/e2ee/bundles", tokA, map[string]any{"devices": []int{}}), 400, "validation")
}

func TestE2EE_NachrichtErreichtGenauDieAktuellenGeraete(t *testing.T) {
	db := testutil.NewDB(t)
	a, b, c := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a, b, c)
	srv := e2eeServer(t, db, "on")
	tokA, tokB, tokC := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil), testutil.Token(t, c, "standard", nil)
	a1, a2, b1 := newDevice(t, srv, tokA), newDevice(t, srv, tokA), newDevice(t, srv, tokB)
	path := "/api/chat/conversations/" + itoa(conv) + "/messages"
	post := func(enc string, status int, code string) {
		t.Helper()
		wantStatus(t, testutil.Post(t, srv, path, tokA, map[string]any{"enc": enc}), status, code)
	}
	all := []int{a2, b1}
	post(sendGroup("m1", a1, []int{b1}, []int{c}, nil), 409, "devices_stale") // eigenes Zweitgerät vergessen
	post(sendGroup("m1", a1, all, nil, nil), 409, "devices_stale")            // C ohne Gerät verschwiegen
	post(sendGroup("m1", b1, all, []int{c}, nil), 409, "devices_stale")       // fremdes Absendergerät
	post(sendGroup("m1", a1, all, []int{c}, []int{a1}), 400, "validation")    // Umschlag an unerwartetes Gerät
	partial := strings.Replace(sendGroup("m1", a1, all, []int{c}, []int{b1}), `"g":`, `"x":`, 1)
	post(partial, 400, "validation") // ohne Gruppeninhalt fehlt der Umschlag für a2
	post(sendGroup("m1", a1, all, []int{c}, all), 201, "")

	q := queueOf(t, srv, tokB, b1)
	if len(q) != 2 || q[0].Kind != 3 || q[1].Kind != 7 || q[1].DeviceID != a1 || !strings.Contains(q[1].Enc, `"g"`) || strings.Contains(q[1].Enc, `"env"`) {
		t.Fatalf("Warteschlange B: %+v", q)
	}
	wantStatus(t, testutil.Get(t, srv, "/api/chat/e2ee/queue?device="+itoa(b1), tokA), 404, "not_found")
	wantStatus(t, testutil.Post(t, srv, "/api/chat/e2ee/queue/ack", tokA, map[string]any{"device": b1, "upTo": 999}), 404, "not_found")
	wantStatus(t, testutil.Post(t, srv, "/api/chat/e2ee/queue/ack", tokB, map[string]any{"device": b1, "upTo": q[0].ID}), 204, "")
	if q := queueOf(t, srv, tokB, b1); len(q) != 1 {
		t.Errorf("nach der Quittung noch %d Umschläge", len(q))
	}

	// C öffnet die App erst jetzt: A soll nachreichen, nur einmal und nur an C.
	var resends []struct {
		MessageID int `json:"messageId"`
		UserID    int `json:"userId"`
	}
	pending := func() int {
		resends = nil
		decodeInto(t, testutil.Get(t, srv, "/api/chat/e2ee/resends?device="+itoa(a1), tokA), &resends)
		return len(resends)
	}
	if pending() != 0 {
		t.Error("Nachreichen verlangt, obwohl C noch kein Gerät hat")
	}
	c1 := newDevice(t, srv, tokC)
	if pending() != 1 || resends[0].UserID != c {
		t.Fatalf("Nachreichen: %+v", resends)
	}
	msg := "/api/chat/messages/" + itoa(resends[0].MessageID)
	again := func(user, dev int) map[string]any {
		return map[string]any{"device": a1, "userId": user, "deviceId": 0, "env": []any{map[string]any{"d": dev, "k": 3, "b": b64(80)}}}
	}
	wantStatus(t, testutil.Post(t, srv, msg+"/envelopes", tokB, again(c, c1)), 404, "not_found")
	wantStatus(t, testutil.Post(t, srv, msg+"/envelopes", tokA, again(c, b1)), 409, "devices_stale")
	wantStatus(t, testutil.Post(t, srv, msg+"/envelopes", tokA, again(c, c1)), 204, "")
	wantStatus(t, testutil.Post(t, srv, msg+"/envelopes", tokA, again(c, c1)), 409, "conflict")
	if q := queueOf(t, srv, tokC, c1); len(q) != 1 || q[0].Kind != 3 {
		t.Errorf("Warteschlange C: %+v", q)
	}
	// B kann nicht lesen und bittet um Wiederholung.
	wantStatus(t, testutil.Post(t, srv, msg+"/resend-request", tokB, map[string]any{"device": c1}), 404, "not_found")
	wantStatus(t, testutil.Post(t, srv, msg+"/resend-request", tokB, map[string]any{"device": b1}), 202, "")
	if pending() != 1 || resends[0].UserID != b {
		t.Errorf("Wiederholung: %+v", resends)
	}

	// Abgemeldet heißt: ab sofort kein Empfänger mehr.
	wantStatus(t, testutil.Delete(t, srv, "/api/chat/e2ee/devices/"+itoa(b1), tokB), 204, "")
	post(sendGroup("m2", a1, []int{a2, b1, c1}, nil, nil), 409, "devices_stale")
	post(sendGroup("m2", a1, []int{a2, c1}, []int{b}, nil), 201, "")
}

// Wer später in die Gruppe kommt, bekommt auch über das Nachreichen nichts von
// vorher; wer entfernt wurde, nichts mehr.
func TestE2EE_NachreichenAchtetAufDenVerlauf(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a, b)
	srv := e2eeServer(t, db, "on")
	tokA, tokB := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil)
	a1 := newDevice(t, srv, tokA)
	wantStatus(t, testutil.Post(t, srv, "/api/chat/conversations/"+itoa(conv)+"/messages", tokA, map[string]any{"enc": sendTo("m", a1, nil, []int{b})}), 201, "")
	b1 := newDevice(t, srv, tokB)
	var id int
	db.QueryRow(`SELECT id FROM messages WHERE enc_body IS NOT NULL`).Scan(&id)
	body := map[string]any{"device": a1, "userId": b, "deviceId": 0, "env": []any{map[string]any{"d": b1, "k": 3, "b": b64(80)}}}
	path := "/api/chat/messages/" + itoa(id) + "/envelopes"
	db.Exec(`UPDATE conversation_members SET history_after_id = ? WHERE user_id = ?`, id, b)
	wantStatus(t, testutil.Post(t, srv, path, tokA, body), 409, "devices_stale")
	db.Exec(`UPDATE conversation_members SET history_after_id = 0, left_at = CURRENT_TIMESTAMP WHERE user_id = ?`, b)
	wantStatus(t, testutil.Post(t, srv, path, tokA, body), 409, "devices_stale")
}

func TestE2EE_BearbeitenLoeschenUmfrage(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	conv := createGroupConv(t, db, "Team", a, b)
	srv := e2eeServer(t, db, "on")
	tokA, tokB := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil)
	a1, b1 := newDevice(t, srv, tokA), newDevice(t, srv, tokB)
	path := "/api/chat/conversations/" + itoa(conv)
	enc := func(cid string) string { return sendTo(cid, a1, []int{b1}, nil) }
	wantStatus(t, testutil.Post(t, srv, path+"/messages", tokA, map[string]any{"enc": enc("m")}), 201, "")
	var id int
	db.QueryRow(`SELECT id FROM messages WHERE enc_body IS NOT NULL`).Scan(&id)
	msg := "/api/chat/messages/" + itoa(id)

	wantStatus(t, testutil.Put(t, srv, msg, tokA, map[string]any{"body": "Klartext"}), 400, "encryption_required")
	// Auch nach dem Abschalten wird eine verschlüsselte Nachricht nie Klartext.
	wantStatus(t, testutil.Put(t, e2eeServer(t, db, ""), msg, tokA, map[string]any{"body": "Klartext"}), 400, "encryption_required")
	wantStatus(t, testutil.Put(t, srv, msg, tokA, map[string]any{"enc": sendTo("m", a1, nil, nil)}), 409, "devices_stale")
	wantStatus(t, testutil.Put(t, srv, msg, tokA, map[string]any{"enc": enc("m")}), 204, "")

	wantStatus(t, testutil.Post(t, srv, path+"/polls", tokA, map[string]any{"enc": enc("p"), "optionCount": 1}), 400, "")
	wantStatus(t, testutil.Post(t, srv, path+"/polls", tokA, map[string]any{"enc": enc("p"), "optionCount": 3}), 201, "")
	var labels string
	db.QueryRow(`SELECT group_concat(label) FROM chat_poll_options`).Scan(&labels)
	if labels != "1,2,3" {
		t.Errorf("Optionen: %q", labels)
	}
	if q := queueOf(t, srv, tokB, b1); len(q) != 3 {
		t.Errorf("%d Umschläge für Senden, Bearbeiten und Umfrage", len(q))
	}

	wantStatus(t, testutil.Delete(t, srv, msg, tokA), 204, "")
	q := queueOf(t, srv, tokB, b1)
	if last := q[len(q)-1]; last.Kind != 0 || last.MessageID != id {
		t.Errorf("Löschung nicht zugestellt: %+v", last)
	}
	if i := slices.IndexFunc(q, func(x queued) bool { return x.MessageID == id }); i < 0 || q[i].Enc != "" {
		t.Error("gelöschte Nachricht ist in der Warteschlange noch lesbar")
	}
	// Die Geräte eines Chats sehen nur Mitglieder.
	c := testutil.CreateUser(t, db, "standard")
	wantStatus(t, testutil.Get(t, srv, path+"/devices", testutil.Token(t, c, "standard", nil)), 403, "forbidden")
}

func TestE2EE_VerlaufNurZwischenEigenenGeraeten(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	srv := e2eeServer(t, db, "on")
	tokA, tokB := testutil.Token(t, a, "standard", nil), testutil.Token(t, b, "standard", nil)
	a1, a2, b1 := newDevice(t, srv, tokA), newDevice(t, srv, tokA), newDevice(t, srv, tokB)
	at := func(dev int) string {
		return "/api/chat/e2ee/transfers/" + strings.Repeat("ab", 32) + "?device=" + itoa(dev)
	}
	wantStatus(t, testutil.Put(t, srv, "/api/chat/e2ee/transfers/kurz?device="+itoa(a1), tokA, "x"), 400, "invalid_id")
	wantStatus(t, testutil.Put(t, srv, at(a1), tokB, "x"), 404, "not_found")
	wantStatus(t, testutil.Put(t, srv, at(a1), tokA, "geheim"), 204, "")
	wantStatus(t, testutil.Get(t, srv, at(b1), tokB), 404, "not_found")
	wantStatus(t, testutil.Get(t, srv, at(a1), tokA), 404, "not_found") // eigener Upload
	res := testutil.Get(t, srv, at(a2), tokA)
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(raw), "geheim") {
		t.Errorf("abgeholt: %d %q", res.StatusCode, raw)
	}
	wantStatus(t, testutil.Get(t, srv, at(a2), tokA), 404, "not_found") // Abholen löscht
}
