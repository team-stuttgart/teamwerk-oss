package permissions_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/policy"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// personaFixturePath ist die Fixture, aus der die Vitest-Personas
// (web/src/test/renderAsPersona.tsx) Capabilities und Navigation beziehen —
// dieselben Werte wie GET /api/me, statt einer TypeScript-Kopie der Policy.
const personaFixturePath = "../../web/src/test/personaRights.generated.json"

// clubFunctionOptionsFixturePath ist die Antwort von GET
// /api/club-functions/options auf einer frisch migrierten DB (rights.Seed) —
// Default-Mock der Vitest-Tests.
const clubFunctionOptionsFixturePath = "../../web/src/test/clubFunctionOptions.generated.json"

type personaRights struct {
	Capabilities []string `json:"capabilities"`
	NavRoutes    []string `json:"navRoutes"`
}

// TestPersonaFixture_Frontend: die Fixture entspricht Seed und Policy. Bei
// Abweichung neu erzeugen mit
//
//	UPDATE_PERSONA_FIXTURE=1 go test ./internal/permissions/ -run TestPersonaFixture_Frontend
func TestPersonaFixture_Frontend(t *testing.T) {
	out := map[string]personaRights{}
	for _, p := range Personas {
		pr := &policy.Principal{
			UserID: 1, Role: p.Role, IsParent: p.IsParent,
			Grant: rights.SeedGrant(p.Role, p.ClubFunctions, nil),
		}
		routes := []string{}
		for _, n := range policy.NavFor(pr) {
			routes = append(routes, n.Route)
		}
		out[p.ID] = personaRights{Capabilities: policy.Capabilities(pr), NavRoutes: routes}
	}
	checkFixture(t, personaFixturePath, out)

	type option struct {
		Key           string `json:"key"`
		Label         string `json:"label"`
		Scope         string `json:"scope"`
		IsPlayer      bool   `json:"is_player"`
		ExternAllowed bool   `json:"extern_allowed"`
		IsSystem      bool   `json:"is_system"`
		Archived      bool   `json:"archived"`
	}
	opts := []option{}
	for _, f := range rights.Seed {
		opts = append(opts, option{Key: f.Key, Label: f.Label, Scope: f.Scope, IsPlayer: f.Player, ExternAllowed: f.ExternAllowed, IsSystem: f.System})
	}
	checkFixture(t, clubFunctionOptionsFixturePath, opts)
}

// checkFixture vergleicht v (als JSON) mit der Datei oder schreibt sie bei
// UPDATE_PERSONA_FIXTURE=1 neu.
func checkFixture(t *testing.T, rel string, v any) {
	t.Helper()
	want, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	path := filepath.FromSlash(rel)
	if os.Getenv("UPDATE_PERSONA_FIXTURE") == "1" {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Fixture %s fehlt (%v) — mit UPDATE_PERSONA_FIXTURE=1 erzeugen", rel, err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s weicht von Seed/Policy ab — mit UPDATE_PERSONA_FIXTURE=1 neu erzeugen und die Vitest-Folgen prüfen", rel)
	}
}
