package clubfunctions_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// TestOptions_Spieler200: jeder Eingeloggte bekommt die Funktionen mit Label
// und Eigenschaften, auch archivierte (gekennzeichnet), ohne Rechte-Blöcke.
func TestOptions_Spieler200(t *testing.T) {
	db := testutil.NewDB(t)
	db.Exec(`INSERT INTO club_functions (key, label, scope, archived_at) VALUES ('alt', 'Alte Funktion', 'verein', CURRENT_TIMESTAMP)`)
	srv := prodserver.New(t, db)
	uid := testutil.CreateUser(t, db, "standard")

	res := testutil.Get(t, srv, "/api/club-functions/options", testutil.Token(t, uid, "standard", []string{"spieler"}))
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var raw []map[string]any
	json.NewDecoder(res.Body).Decode(&raw)
	byKey := map[string]map[string]any{}
	for _, o := range raw {
		byKey[o["key"].(string)] = o
		if _, has := o["permissions"]; has {
			t.Errorf("%v: Options darf keine Rechte-Blöcke liefern", o["key"])
		}
	}
	if o := byKey["spieler"]; o == nil || o["is_player"] != true || o["label"] != "Spieler" {
		t.Errorf("spieler: %v", o)
	}
	if o := byKey["trainer"]; o == nil || o["extern_allowed"] != true || o["scope"] != "mannschaft" {
		t.Errorf("trainer: %v", o)
	}
	if o := byKey["alt"]; o == nil || o["archived"] != true {
		t.Errorf("archivierte Funktion fehlt oder ist nicht gekennzeichnet: %v", o)
	}
	if len(raw) != 8 {
		t.Errorf("%d Funktionen, erwartet 8 (7 Seed + 1 archiviert)", len(raw))
	}
}

// TestOptions_OhneLogin401: ohne Token gibt es nichts.
func TestOptions_OhneLogin401(t *testing.T) {
	db := testutil.NewDB(t)
	srv := prodserver.New(t, db)
	res := testutil.Get(t, srv, "/api/club-functions/options", "")
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", res.StatusCode)
	}
}
