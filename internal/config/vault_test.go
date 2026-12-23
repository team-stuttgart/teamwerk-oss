package config_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestEncryptionPubkey_ETag_304 — GET /api/encryption-pubkey liefert ETag +
// public-Cache-Control; ein zweiter Request mit If-None-Match des gelieferten
// ETag wird mit 304 (leerer Body) beantwortet. Nach Keypair-Rotation ändert
// sich der ETag und der volle Body wird wieder ausgeliefert.
func TestEncryptionPubkey_ETag_304(t *testing.T) {
	database := testutil.NewDB(t)
	if _, err := database.Exec(`INSERT INTO clubs (name, group_public_key) VALUES ('Beispielverein', 'PUB1')`); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	h := config.NewHandler(database, hub.NewHub())
	// Route ist im echten Router public (Beitritts-Formular) — ohne Auth-Middleware mounten.
	r := chi.NewRouter()
	r.Get("/api/encryption-pubkey", h.GetGroupPublicKey)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	res, err := http.Get(srv.URL + "/api/encryption-pubkey")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erster Abruf: status %d, want 200", res.StatusCode)
	}
	etag := res.Header.Get("ETag")
	if etag == "" {
		t.Fatalf("kein ETag gesetzt")
	}
	if cc := res.Header.Get("Cache-Control"); !strings.Contains(cc, "public") || !strings.Contains(cc, "max-age=86400") {
		t.Errorf("Cache-Control = %q, want public + max-age=86400", cc)
	}
	var body map[string]any
	json.NewDecoder(res.Body).Decode(&body)
	if body["group_public_key"] != "PUB1" || body["configured"] != true {
		t.Errorf("Body = %v, want group_public_key=PUB1 + configured=true", body)
	}

	// Revalidierung mit If-None-Match → 304, leerer Body.
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/encryption-pubkey", nil)
	req.Header.Set("If-None-Match", etag)
	res2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("revalidierter GET: %v", err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusNotModified {
		t.Fatalf("revalidierter Abruf: status %d, want 304", res2.StatusCode)
	}
	if res2.ContentLength > 0 {
		t.Errorf("304-Body nicht leer (Content-Length %d)", res2.ContentLength)
	}

	// Keypair-Rotation → anderer ETag, voller Body trotz altem If-None-Match.
	if _, err := database.Exec(`UPDATE clubs SET group_public_key='PUB2'`); err != nil {
		t.Fatalf("rotate pubkey: %v", err)
	}
	req3, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/encryption-pubkey", nil)
	req3.Header.Set("If-None-Match", etag)
	res3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatalf("GET nach Rotation: %v", err)
	}
	defer res3.Body.Close()
	if res3.StatusCode != http.StatusOK {
		t.Fatalf("nach Rotation: status %d, want 200", res3.StatusCode)
	}
	if newTag := res3.Header.Get("ETag"); newTag == etag {
		t.Errorf("ETag nach Keypair-Rotation unverändert: %q", newTag)
	}
}

func TestEncryptionConfig_SetGetConflict(t *testing.T) {
	database := testutil.NewDB(t)
	if _, err := database.Exec(`INSERT INTO clubs (name) VALUES ('Beispielverein')`); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	h := config.NewHandler(database, hub.NewHub())
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Get("/api/admin/encryption-config", h.GetEncryptionConfig)
		r.Put("/api/admin/encryption-config", h.SetEncryptionConfig)
	})
	tok := testutil.Token(t, 1, "admin", []string{"vorstand"})

	// Vor Einrichtung: nicht konfiguriert
	res := testutil.Get(t, srv, "/api/admin/encryption-config", tok)
	var got map[string]any
	json.NewDecoder(res.Body).Decode(&got)
	if got["configured"] != false {
		t.Fatalf("vor Einrichtung configured = %v, want false", got["configured"])
	}

	// Einrichtung (Happy-Path): öffentlicher + verschlüsselter privater Schlüssel + Salt + Key-Check
	setup := map[string]any{
		"group_public_key":      "cHViS2V5",
		"group_private_key_enc": "ZW5jUHJpdg==",
		"vorstand_kdf_salt":     "c2FsdA==",
		"vorstand_key_check":    "Y2hlY2s=",
	}
	if res := testutil.Do(t, srv, http.MethodPut, "/api/admin/encryption-config", tok, setup); res.StatusCode != http.StatusNoContent {
		t.Fatalf("Einrichtung: status %d, want 204", res.StatusCode)
	}

	// Danach: konfiguriert, öffentlicher + verschlüsselter privater Schlüssel werden ausgeliefert
	res = testutil.Get(t, srv, "/api/admin/encryption-config", tok)
	got = map[string]any{}
	json.NewDecoder(res.Body).Decode(&got)
	if got["configured"] != true {
		t.Errorf("nach Einrichtung configured = %v, want true", got["configured"])
	}
	if got["group_public_key"] != "cHViS2V5" {
		t.Errorf("group_public_key = %v", got["group_public_key"])
	}
	if got["group_private_key_enc"] != "ZW5jUHJpdg==" {
		t.Errorf("group_private_key_enc = %v", got["group_private_key_enc"])
	}

	// Zweite Einrichtung → 409 (Rotation verwenden)
	if res := testutil.Do(t, srv, http.MethodPut, "/api/admin/encryption-config", tok, setup); res.StatusCode != http.StatusConflict {
		t.Errorf("doppelte Einrichtung: status %d, want 409", res.StatusCode)
	}

	// Leerer Body → 400
	if res := testutil.Do(t, srv, http.MethodPut, "/api/admin/encryption-config", tok, map[string]any{}); res.StatusCode != http.StatusBadRequest {
		t.Errorf("leerer Body: status %d, want 400", res.StatusCode)
	}
}

func TestEncryptionConfig_Forbidden(t *testing.T) {
	database := testutil.NewDB(t)
	database.Exec(`INSERT INTO clubs (name) VALUES ('Beispielverein')`)
	h := config.NewHandler(database, hub.NewHub())
	// Mit Auth-Tier wie im Router gemountet.
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireClubPermission(rights.Finanzen, rights.Write))
			r.Put("/api/admin/encryption-config", h.SetEncryptionConfig)
		})
	})
	spieler := testutil.Token(t, 2, "standard", []string{"spieler"})
	setup := map[string]any{
		"group_public_key":      "cHViS2V5",
		"group_private_key_enc": "ZW5jUHJpdg==",
		"vorstand_kdf_salt":     "c2FsdA==",
		"vorstand_key_check":    "Y2hlY2s=",
	}
	if res := testutil.Do(t, srv, http.MethodPut, "/api/admin/encryption-config", spieler, setup); res.StatusCode != http.StatusForbidden {
		t.Errorf("Spieler: status %d, want 403", res.StatusCode)
	}
}

// Passphrase-Rotation (Normalfall, O(1)): nur privater Schlüssel + Salt + Key-Check werden
// ersetzt; öffentlicher Schlüssel und DEKs bleiben unangetastet.
func TestRotateEncryption_Passphrase(t *testing.T) {
	database := testutil.NewDB(t)
	if _, err := database.Exec(
		`INSERT INTO clubs (name, group_public_key, group_private_key_enc, vorstand_kdf_salt, vorstand_key_check)
		 VALUES ('Beispielverein', 'PUB', 'oldPrivEnc', 'b2xkU2FsdA==', 'b2xkQ2hlY2s=')`,
	); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	m1 := testutil.CreateMember(t, database, 0)
	if _, err := database.Exec(
		`INSERT INTO member_sensitive (member_id, ciphertext, dek_enc_vorstand) VALUES (?, 'CT', 'wrap1')`, m1,
	); err != nil {
		t.Fatalf("seed member_sensitive: %v", err)
	}
	h := config.NewHandler(database, hub.NewHub())
	h.SetVaultHooks(func(*http.Request) bool { return true }, nil)
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Put("/api/admin/rotate-encryption", h.RotateEncryption)
	})
	tok := testutil.Token(t, 1, "admin", []string{"kassierer"})

	body := map[string]any{
		"group_private_key_enc": "newPrivEnc",
		"vorstand_kdf_salt":     "bmV3U2FsdA==",
		"vorstand_key_check":    "bmV3Q2hlY2s=",
	}
	if res := testutil.Do(t, srv, http.MethodPut, "/api/admin/rotate-encryption", tok, body); res.StatusCode != http.StatusNoContent {
		t.Fatalf("Passphrase-Rotation: status %d, want 204", res.StatusCode)
	}

	var pub, priv, salt, check, wrap string
	database.QueryRow(`SELECT group_public_key, group_private_key_enc, vorstand_kdf_salt, vorstand_key_check FROM clubs LIMIT 1`).
		Scan(&pub, &priv, &salt, &check)
	database.QueryRow(`SELECT dek_enc_vorstand FROM member_sensitive WHERE member_id=?`, m1).Scan(&wrap)
	if priv != "newPrivEnc" || salt != "bmV3U2FsdA==" || check != "bmV3Q2hlY2s=" {
		t.Errorf("privater Schlüssel/Salt/Check nicht rotiert: priv=%q salt=%q check=%q", priv, salt, check)
	}
	if pub != "PUB" {
		t.Errorf("öffentlicher Schlüssel verändert: %q (Passphrase-Rotation darf ihn nicht anfassen)", pub)
	}
	if wrap != "wrap1" {
		t.Errorf("DEK verändert: %q (Passphrase-Rotation darf DEKs nicht anfassen)", wrap)
	}
}

// Keypair-Rotation (Schlüssel-Leak, O(n)): neuer öffentlicher Schlüssel + neu gewrappte DEKs.
func TestRotateEncryption_Keypair(t *testing.T) {
	database := testutil.NewDB(t)
	if _, err := database.Exec(
		`INSERT INTO clubs (name, group_public_key, group_private_key_enc, vorstand_kdf_salt, vorstand_key_check)
		 VALUES ('Beispielverein', 'oldPUB', 'oldPrivEnc', 'b2xkU2FsdA==', 'b2xkQ2hlY2s=')`,
	); err != nil {
		t.Fatalf("seed club: %v", err)
	}
	m1 := testutil.CreateMember(t, database, 0)
	database.Exec(`INSERT INTO member_sensitive (member_id, ciphertext, dek_enc_vorstand) VALUES (?, 'CT', 'oldWrap')`, m1)
	h := config.NewHandler(database, hub.NewHub())
	h.SetVaultHooks(func(*http.Request) bool { return true }, nil)
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Put("/api/admin/rotate-encryption", h.RotateEncryption)
	})
	tok := testutil.Token(t, 1, "admin", []string{"kassierer"})

	h.SetVaultHooks(func(*http.Request) bool { return true }, nil)
	body := map[string]any{
		"group_public_key":      "newPUB",
		"group_private_key_enc": "newPrivEnc",
		"vorstand_kdf_salt":     "bmV3U2FsdA==",
		"vorstand_key_check":    "bmV3Q2hlY2s=",
		"wraps":                 []map[string]any{{"member_id": m1, "dek_enc_vorstand": "newWrap"}},
	}
	if res := testutil.Do(t, srv, http.MethodPut, "/api/admin/rotate-encryption", tok, body); res.StatusCode != http.StatusNoContent {
		t.Fatalf("Keypair-Rotation: status %d, want 204", res.StatusCode)
	}
	var pub, wrap string
	database.QueryRow(`SELECT group_public_key FROM clubs LIMIT 1`).Scan(&pub)
	database.QueryRow(`SELECT dek_enc_vorstand FROM member_sensitive WHERE member_id=?`, m1).Scan(&wrap)
	if pub != "newPUB" || wrap != "newWrap" {
		t.Errorf("Keypair-Rotation unvollständig: pub=%q wrap=%q", pub, wrap)
	}
}

// Jede Rotation legt den Vorgängerstand ab: der Server kann die Passphrase
// nicht prüfen, eine Rotation durch jemanden ohne Passphrase muss umkehrbar sein.
func TestRotateEncryption_SchreibtHistorie(t *testing.T) {
	database := testutil.NewDB(t)
	database.Exec(`INSERT INTO clubs (name, group_public_key, group_private_key_enc, vorstand_kdf_salt, vorstand_key_check)
		 VALUES ('Beispielverein', 'PUB', 'oldPrivEnc', 'b2xkU2FsdA==', 'b2xkQ2hlY2s=')`)
	h := config.NewHandler(database, hub.NewHub())
	h.SetVaultHooks(func(*http.Request) bool { return true }, nil)
	srv := testutil.NewServer(t, func(r chi.Router) { r.Put("/api/admin/rotate-encryption", h.RotateEncryption) })
	tok := testutil.Token(t, 1, "admin", []string{"kassierer"})

	res := testutil.Do(t, srv, http.MethodPut, "/api/admin/rotate-encryption", tok, map[string]any{
		"group_private_key_enc": "newPrivEnc", "vorstand_kdf_salt": "bmV3U2FsdA==", "vorstand_key_check": "bmV3Q2hlY2s=",
	})
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d, want 204", res.StatusCode)
	}
	var priv, salt string
	if err := database.QueryRow(`SELECT group_private_key_enc, vorstand_kdf_salt FROM vault_history ORDER BY id DESC LIMIT 1`).Scan(&priv, &salt); err != nil {
		t.Fatalf("Historie fehlt: %v", err)
	}
	if priv != "oldPrivEnc" || salt != "b2xkU2FsdA==" {
		t.Errorf("Historie hält nicht den Vorgängerstand: priv=%q salt=%q", priv, salt)
	}
}

// Eine Keypair-Rotation, die nicht alle DEKs neu verpackt, ließe die übrigen am
// alten Schlüssel hängen — 409, nichts geschrieben.
func TestRotateEncryption_KeypairUnvollstaendig_409(t *testing.T) {
	database := testutil.NewDB(t)
	database.Exec(`INSERT INTO clubs (name, group_public_key, group_private_key_enc, vorstand_kdf_salt, vorstand_key_check)
		 VALUES ('Beispielverein', 'oldPUB', 'oldPrivEnc', 'b2xkU2FsdA==', 'b2xkQ2hlY2s=')`)
	m1 := testutil.CreateMember(t, database, 0)
	m2 := testutil.CreateMember(t, database, 0)
	database.Exec(`INSERT INTO member_sensitive (member_id, ciphertext, dek_enc_vorstand) VALUES (?, 'CT', 'w1'), (?, 'CT', 'w2')`, m1, m2)
	h := config.NewHandler(database, hub.NewHub())
	h.SetVaultHooks(func(*http.Request) bool { return true }, nil)
	srv := testutil.NewServer(t, func(r chi.Router) { r.Put("/api/admin/rotate-encryption", h.RotateEncryption) })
	tok := testutil.Token(t, 1, "admin", []string{"kassierer"})

	for name, wraps := range map[string][]map[string]any{
		"leer":      {},
		"teilweise": {{"member_id": m1, "dek_enc_vorstand": "n1"}},
		"doppelt":   {{"member_id": m1, "dek_enc_vorstand": "n1"}, {"member_id": m1, "dek_enc_vorstand": "n1"}},
	} {
		res := testutil.Do(t, srv, http.MethodPut, "/api/admin/rotate-encryption", tok, map[string]any{
			"group_public_key": "attackerPUB", "group_private_key_enc": "x", "vorstand_kdf_salt": "eA==", "vorstand_key_check": "eA==",
			"wraps": wraps,
		})
		if res.StatusCode != http.StatusConflict {
			t.Errorf("%s: status %d, want 409", name, res.StatusCode)
		}
	}
	var pub string
	database.QueryRow(`SELECT group_public_key FROM clubs LIMIT 1`).Scan(&pub)
	if pub != "oldPUB" {
		t.Errorf("öffentlicher Schlüssel trotz Ablehnung ersetzt: %q", pub)
	}
}

// Rotation (Passphrase und Keypair) nur für admin; jede Rotation wird gemeldet.
func TestRotateEncryption_NurAdmin_UndMeldung(t *testing.T) {
	database := testutil.NewDB(t)
	database.Exec(`INSERT INTO clubs (name, group_public_key, group_private_key_enc, vorstand_kdf_salt, vorstand_key_check)
		 VALUES ('Beispielverein', 'oldPUB', 'oldPrivEnc', 'b2xkU2FsdA==', 'b2xkQ2hlY2s=')`)
	h := config.NewHandler(database, hub.NewHub())
	admin := false
	var reported []bool
	h.SetVaultHooks(func(*http.Request) bool { return admin }, func(_ context.Context, keypair bool) { reported = append(reported, keypair) })
	srv := testutil.NewServer(t, func(r chi.Router) { r.Put("/api/admin/rotate-encryption", h.RotateEncryption) })
	tok := testutil.Token(t, 2, "standard", []string{"kassierer"})
	passphrase := map[string]any{"group_private_key_enc": "newPrivEnc", "vorstand_kdf_salt": "bmV3U2FsdA==", "vorstand_key_check": "bmV3Q2hlY2s="}

	for name, body := range map[string]map[string]any{
		"Passphrase": passphrase,
		"Keypair": {"group_public_key": "attackerPUB", "group_private_key_enc": "x", "vorstand_kdf_salt": "eA==", "vorstand_key_check": "eA==",
			"wraps": []map[string]any{}},
	} {
		res := testutil.Do(t, srv, http.MethodPut, "/api/admin/rotate-encryption", tok, body)
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%s-Rotation als Kassierer: status %d, want 403", name, res.StatusCode)
		}
	}
	var priv string
	database.QueryRow(`SELECT group_private_key_enc FROM clubs LIMIT 1`).Scan(&priv)
	if priv != "oldPrivEnc" || len(reported) != 0 {
		t.Fatalf("abgewiesene Rotation darf nichts ändern und nichts melden: priv=%q gemeldet=%v", priv, reported)
	}

	admin = true
	res := testutil.Do(t, srv, http.MethodPut, "/api/admin/rotate-encryption", tok, passphrase)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("Passphrase-Rotation als admin: status %d, want 204", res.StatusCode)
	}
	if len(reported) != 1 || reported[0] {
		t.Errorf("Rotation muss genau einmal (keypair=false) gemeldet werden, gemeldet: %v", reported)
	}
}
