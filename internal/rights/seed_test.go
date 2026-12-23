package rights_test

import (
	"maps"
	"reflect"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestSeed_EntsprichtMigrationen: rights.Seed (für Tokens ohne DB) und die nach
// allen Migrationen (078 ff.) vorhandenen Zeilen sind deckungsgleich — Funktionen,
// Eigenschaften und Stufen.
func TestSeed_EntsprichtMigrationen(t *testing.T) {
	db := testutil.NewDB(t)
	rows, err := db.Query(`SELECT id, key, label, scope, extern_allowed, leadership_group,
		chat_visible_default, is_player, is_system FROM club_functions ORDER BY sort_order`)
	if err != nil {
		t.Fatal(err)
	}
	type dbFn struct {
		id int
		s  rights.SeedFunction
	}
	var got []dbFn
	for rows.Next() {
		var f dbFn
		if err := rows.Scan(&f.id, &f.s.Key, &f.s.Label, &f.s.Scope, &f.s.ExternAllowed, &f.s.Leadership,
			&f.s.ChatVisibleDefault, &f.s.Player, &f.s.System); err != nil {
			t.Fatal(err)
		}
		got = append(got, f)
	}
	rows.Close()
	if len(got) != len(rights.Seed) {
		t.Fatalf("DB hat %d Funktionen, rights.Seed %d", len(got), len(rights.Seed))
	}
	for i, want := range rights.Seed {
		g := got[i]
		levels := map[rights.Block]rights.Level{}
		prow, err := db.Query(`SELECT block, level FROM club_function_permissions WHERE function_id = ?`, g.id)
		if err != nil {
			t.Fatal(err)
		}
		for prow.Next() {
			var b, l string
			prow.Scan(&b, &l)
			levels[rights.Block(b)] = rights.ParseLevel(l)
		}
		prow.Close()
		g.s.Levels = levels
		wantLevels := want.Levels
		if wantLevels == nil {
			wantLevels = map[rights.Block]rights.Level{}
		}
		if !maps.Equal(g.s.Levels, wantLevels) {
			t.Errorf("%s: Stufen DB %v, Seed %v", want.Key, g.s.Levels, wantLevels)
		}
		g.s.Levels, want.Levels = nil, nil
		if !reflect.DeepEqual(g.s, want) {
			t.Errorf("Funktion %d: DB %+v, Seed %+v", i, g.s, want)
		}
		for b := range wantLevels {
			if !rights.Known(b) {
				t.Errorf("%s: Seed nennt unbekannten Block %s", want.Key, b)
			}
		}
	}
}
