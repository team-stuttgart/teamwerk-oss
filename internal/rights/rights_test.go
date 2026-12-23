package rights_test

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func TestValid_SchalterKennenKeinLesen(t *testing.T) {
	cases := []struct {
		b    rights.Block
		l    rights.Level
		want bool
	}{
		{rights.Mitglieder, rights.Read, true},
		{rights.Mitglieder, rights.Write, true},
		{rights.SpielplanImport, rights.Read, false},
		{rights.SpielplanImport, rights.Write, true},
		{rights.DiensteVerwaltung, rights.Read, false},
		{rights.TermineStill, rights.Read, false},
		{rights.Block("gibtsnicht"), rights.Write, false},
	}
	for _, c := range cases {
		if got := rights.Valid(c.b, c.l); got != c.want {
			t.Errorf("Valid(%s, %s) = %v, erwartet %v", c.b, c.l, got, c.want)
		}
	}
}

func TestSensitive(t *testing.T) {
	cases := []struct {
		b    rights.Block
		l    rights.Level
		want bool
	}{
		{rights.Finanzen, rights.Read, true},
		{rights.Nutzer, rights.Read, true},
		{rights.Nutzer, rights.Write, true},
		{rights.Mitglieder, rights.Read, false},
		{rights.Mitglieder, rights.Write, true},
		{rights.Kader, rights.Write, false},
	}
	for _, c := range cases {
		if got := rights.Sensitive(c.b, c.l); got != c.want {
			t.Errorf("Sensitive(%s, %s) = %v, erwartet %v", c.b, c.l, got, c.want)
		}
	}
}

func TestCatalog_ZwanzigBloecke(t *testing.T) {
	if n := len(rights.Catalog()); n != 20 {
		t.Fatalf("Katalog hat %d Blöcke, erwartet 20 (Spec funktionsrechte)", n)
	}
}

// TestCatalog_Bereinigt: Stufen und Geltungsbereiche, die nichts freischalten,
// bietet der Katalog nicht an (Change rechte-katalog-bereinigen).
func TestCatalog_Bereinigt(t *testing.T) {
	for _, b := range []rights.Block{rights.Nutzer, rights.Spielberichte} {
		if rights.Valid(b, rights.Read) {
			t.Errorf("%s: Lesestufe darf nicht gültig sein", b)
		}
	}
	if info, _ := rights.Lookup(rights.TermineStill); info.TeamCapable {
		t.Error("termine_still darf nicht mannschaftsfähig sein")
	}
}

// TestCatalog_ChatGruppen: Schalter, nicht mannschaftsfähig, nicht sensibel
// (Change chat-gruppen-block).
func TestCatalog_ChatGruppen(t *testing.T) {
	info, ok := rights.Lookup(rights.ChatGruppen)
	if !ok {
		t.Fatal("chat_gruppen fehlt im Katalog")
	}
	if info.HasRead || info.TeamCapable {
		t.Errorf("chat_gruppen: HasRead=%v TeamCapable=%v, erwartet beides false", info.HasRead, info.TeamCapable)
	}
	if rights.Valid(rights.ChatGruppen, rights.Read) {
		t.Error("chat_gruppen: Lesestufe darf nicht gültig sein")
	}
	if rights.Sensitive(rights.ChatGruppen, rights.Write) {
		t.Error("chat_gruppen darf nicht sensibel sein")
	}
}

func TestCombine(t *testing.T) {
	verein := func(key string, lv map[rights.Block]rights.Level) rights.FunctionRow {
		return rights.FunctionRow{Key: key, Scope: "verein", Levels: lv}
	}
	t.Run("Maximum über zwei Funktionen", func(t *testing.T) {
		g := rights.Combine(false, []rights.FunctionRow{
			verein("a", map[rights.Block]rights.Level{rights.Kader: rights.Read}),
			verein("b", map[rights.Block]rights.Level{rights.Kader: rights.Write}),
		}, nil)
		if !g.Can(rights.Kader, rights.Write) {
			t.Error("kader: write erwartet")
		}
	})
	t.Run("unbekannter Block verworfen", func(t *testing.T) {
		g := rights.Combine(false, []rights.FunctionRow{
			verein("a", map[rights.Block]rights.Level{"geheim": rights.Write}),
		}, nil)
		if g.Can("geheim", rights.Read) || len(g.Club) != 0 {
			t.Errorf("unbekannter Block verleiht Recht: %+v", g.Club)
		}
	})
	t.Run("Lesestufe auf Schalter verworfen", func(t *testing.T) {
		g := rights.Combine(false, []rights.FunctionRow{
			verein("a", map[rights.Block]rights.Level{rights.SpielplanImport: rights.Read}),
		}, nil)
		if g.CanAny(rights.SpielplanImport, rights.Read) {
			t.Error("Read auf Schalter-Block darf nichts verleihen")
		}
	})
	t.Run("mannschaftsgebunden nur mannschaftsfähig und nur eigener Kader", func(t *testing.T) {
		g := rights.Combine(false, []rights.FunctionRow{{
			Key: "trainer", Scope: "mannschaft",
			Levels: map[rights.Block]rights.Level{rights.Spielbetrieb: rights.Write, rights.Finanzen: rights.Write},
		}}, map[string][]int{"trainer": {7, 7, 3}})
		if g.Can(rights.Spielbetrieb, rights.Read) {
			t.Error("mannschaftsgebunden darf nicht vereinsweit gelten")
		}
		if !g.CanAny(rights.Spielbetrieb, rights.Write) || !g.CanInKader(rights.Spielbetrieb, rights.Write, 7) {
			t.Error("eigener Kader: spielbetrieb write erwartet")
		}
		if g.CanInKader(rights.Spielbetrieb, rights.Read, 8) {
			t.Error("fremder Kader darf nichts verleihen")
		}
		if g.CanAny(rights.Finanzen, rights.Read) {
			t.Error("finanzen ist nicht mannschaftsfähig")
		}
		if !slices.Equal(g.TeamKader(), []int{3, 7}) {
			t.Errorf("TeamKader = %v, erwartet [3 7]", g.TeamKader())
		}
	})
	t.Run("Kader ohne Mannschaftsfunktion bleiben leer", func(t *testing.T) {
		g := rights.Combine(false, []rights.FunctionRow{verein("v", nil)}, map[string][]int{"v": {1}})
		if len(g.TeamKader()) != 0 {
			t.Errorf("TeamKader = %v", g.TeamKader())
		}
	})
	t.Run("Stufen je Kader aus den dort zugeordneten Funktionen", func(t *testing.T) {
		g := rights.Combine(false, []rights.FunctionRow{
			{Key: "trainer", Scope: "mannschaft", Levels: map[rights.Block]rights.Level{rights.Training: rights.Write}},
			{Key: "teammanager", Scope: "mannschaft", Levels: map[rights.Block]rights.Level{rights.Training: rights.Read}},
		}, map[string][]int{"trainer": {1}, "teammanager": {2}})
		if !g.CanInKader(rights.Training, rights.Write, 1) {
			t.Error("Kader 1 (Trainer): training write erwartet")
		}
		if g.CanInKader(rights.Training, rights.Write, 2) || !g.CanInKader(rights.Training, rights.Read, 2) {
			t.Error("Kader 2 (Teammanager): nur training read erwartet")
		}
		if !g.CanAny(rights.Training, rights.Write) {
			t.Error("CanAny: Maximum über alle Mannschaftsfunktionen")
		}
	})
	t.Run("admin überall write", func(t *testing.T) {
		g := rights.Combine(true, nil, nil)
		for _, i := range rights.Catalog() {
			if !g.Can(i.Block, rights.Write) {
				t.Errorf("admin ohne write auf %s", i.Block)
			}
		}
	})
	t.Run("None ist nie erfüllt", func(t *testing.T) {
		g := rights.Combine(false, nil, nil)
		if g.Can(rights.Kader, rights.None) || g.CanAny(rights.Kader, rights.None) {
			t.Error("Prüfung auf None muss false sein, sonst wäre ein vergessener Level ein Freibrief")
		}
	})
}

// seedPersona legt einen Nutzer mit Mitglied und Funktionen an.
func seedPersona(t *testing.T, db *sql.DB, role string, fns ...string) (userID, memberID int) {
	t.Helper()
	userID = testutil.CreateUser(t, db, role)
	memberID = testutil.CreateMember(t, db, userID)
	for _, f := range fns {
		testutil.AddClubFunction(t, db, memberID, f)
	}
	return
}

func TestEffective_Seed(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := context.Background()
	season := testutil.CreateSeason(t, db, "Saison")
	team := testutil.CreateTeam(t, db, "Team")
	kader := testutil.CreateKader(t, db, team, season)

	vorstand, _ := seedPersona(t, db, "standard", "vorstand")
	trainer, trainerMember := seedPersona(t, db, "standard", "trainer")
	testutil.AddKaderTrainer(t, db, kader, trainerMember)
	spieler, _ := seedPersona(t, db, "standard", "spieler")
	admin := testutil.CreateUser(t, db, "admin")
	parent := testutil.CreateUser(t, db, "standard")

	g, err := rights.Effective(ctx, db, vorstand)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Can(rights.Mitglieder, rights.Write) || g.Can(rights.Training, rights.Write) || !g.Can(rights.Training, rights.Read) {
		t.Errorf("vorstand: %+v", g.Club)
	}
	if !g.Leadership || g.Player {
		t.Errorf("vorstand Eigenschaften: leadership=%v player=%v", g.Leadership, g.Player)
	}

	g, err = rights.Effective(ctx, db, trainer)
	if err != nil {
		t.Fatal(err)
	}
	if g.Can(rights.Kader, rights.Read) || !g.CanInKader(rights.Kader, rights.Write, kader) || g.CanInKader(rights.Kader, rights.Read, kader+1) {
		t.Errorf("trainer: club=%v team=%v kader=%v", g.Club, g.Team, g.TeamKader())
	}

	g, _ = rights.Effective(ctx, db, spieler)
	if !g.Player || len(g.Club)+len(g.Team) != 0 {
		t.Errorf("spieler: %+v", g)
	}

	g, _ = rights.Effective(ctx, db, admin)
	if !g.Admin || !g.Can(rights.Finanzen, rights.Write) {
		t.Errorf("admin: %+v", g)
	}

	// Elternteil ohne Mitglied: keine Funktionen, keine Rechte (E5).
	g, _ = rights.Effective(ctx, db, parent)
	if len(g.Keys) != 0 || len(g.Club) != 0 {
		t.Errorf("elternteil: %+v", g)
	}

	// Archivierte Funktion verleiht nichts mehr.
	if _, err := db.Exec(`UPDATE club_functions SET archived_at = CURRENT_TIMESTAMP WHERE key = 'vorstand'`); err != nil {
		t.Fatal(err)
	}
	g, _ = rights.Effective(ctx, db, vorstand)
	if g.Can(rights.Mitglieder, rights.Read) || g.HasKey("vorstand") {
		t.Errorf("archivierter vorstand verleiht noch: %+v", g)
	}
}

func TestUsersWith(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := context.Background()
	medien, _ := seedPersona(t, db, "standard", "medien")
	vorstand, _ := seedPersona(t, db, "standard", "vorstand")
	trainer, _ := seedPersona(t, db, "standard", "trainer")
	sl, _ := seedPersona(t, db, "standard", "sportliche_leitung")
	seedPersona(t, db, "standard", "kassierer")
	testutil.CreateUser(t, db, "admin")

	got, err := rights.UsersWith(ctx, db, rights.Spielberichte, rights.Write, rights.AnyScope)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{medien, vorstand}; !slices.Equal(got, want) {
		t.Errorf("Freigeber = %v, erwartet %v", got, want)
	}

	got, _ = rights.UsersWith(ctx, db, rights.Dienste, rights.Write, rights.ClubScope)
	if want := []int{vorstand, sl}; !slices.Equal(got, want) {
		t.Errorf("dienste vereinsweit = %v, erwartet %v", got, want)
	}
	got, _ = rights.UsersWith(ctx, db, rights.Training, rights.Read, rights.AnyScope)
	if want := []int{vorstand, trainer, sl}; !slices.Equal(got, want) {
		t.Errorf("training lesen = %v, erwartet %v", got, want)
	}

	// Neue Funktion „Presse“ mit spielberichte: write wird Freigeber.
	res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('presse', 'Presse', 'verein')`)
	if err != nil {
		t.Fatal(err)
	}
	fid, _ := res.LastInsertId()
	db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, 'spielberichte', 'write')`, fid)
	presse, _ := seedPersona(t, db, "standard", "presse")
	got, _ = rights.UsersWith(ctx, db, rights.Spielberichte, rights.Write, rights.AnyScope)
	if !slices.Contains(got, presse) {
		t.Errorf("Presse fehlt in den Freigebern: %v", got)
	}
}

// TestEffective_KaderJeFunktion: Effective liest die Kader je Mannschafts-
// funktion aus kader_staff — Trainer (training: write) in Kader A,
// Teammanager (training: read) in Kader B ergibt für B nur lesen.
func TestEffective_KaderJeFunktion(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := context.Background()
	season := testutil.CreateSeason(t, db, "Saison")
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "B"), season)
	res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('teammanager', 'Teammanager', 'mannschaft')`)
	if err != nil {
		t.Fatal(err)
	}
	fid, _ := res.LastInsertId()
	db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, 'training', 'read')`, fid)

	uid, mid := seedPersona(t, db, "standard", "trainer", "teammanager")
	db.Exec(`INSERT INTO kader_staff (kader_id, member_id, function_key) VALUES (?, ?, 'trainer'), (?, ?, 'teammanager')`,
		kaderA, mid, kaderB, mid)

	g, err := rights.Effective(ctx, db, uid)
	if err != nil {
		t.Fatal(err)
	}
	if !g.CanInKader(rights.Training, rights.Write, kaderA) {
		t.Error("Kader A: training write erwartet")
	}
	if g.CanInKader(rights.Training, rights.Write, kaderB) || !g.CanInKader(rights.Training, rights.Read, kaderB) {
		t.Errorf("Kader B: nur training read erwartet, Kader = %v", g.Kader)
	}
	if !slices.Equal(g.TeamKader(), []int{kaderA, kaderB}) {
		t.Errorf("TeamKader = %v", g.TeamKader())
	}
}

// TestCatalog_Kinderschutz: Lesestufe vorhanden, nicht mannschaftsfähig,
// sensibel schon ab Lesen (Change kinderschutz-nachweise).
func TestCatalog_Kinderschutz(t *testing.T) {
	info, ok := rights.Lookup(rights.Kinderschutz)
	if !ok {
		t.Fatal("kinderschutz fehlt im Katalog")
	}
	if !info.HasRead || info.TeamCapable {
		t.Errorf("kinderschutz: HasRead=%v TeamCapable=%v, erwartet true/false", info.HasRead, info.TeamCapable)
	}
	if !rights.Valid(rights.Kinderschutz, rights.Read) {
		t.Error("kinderschutz: Lesestufe muss gültig sein")
	}
	if !rights.Sensitive(rights.Kinderschutz, rights.Read) {
		t.Error("kinderschutz muss ab Lesen sensibel sein")
	}
}

// TestCatalog_Spielerentwicklung: Lesestufe vorhanden, mannschaftsfähig,
// sensibel schon ab Lesen (Change spielerentwicklung).
func TestCatalog_Spielerentwicklung(t *testing.T) {
	info, ok := rights.Lookup(rights.Spielerentwicklung)
	if !ok {
		t.Fatal("spielerentwicklung fehlt im Katalog")
	}
	if !info.HasRead || !info.TeamCapable {
		t.Errorf("spielerentwicklung: HasRead=%v TeamCapable=%v, erwartet true/true", info.HasRead, info.TeamCapable)
	}
	if !rights.Sensitive(rights.Spielerentwicklung, rights.Read) {
		t.Error("spielerentwicklung muss ab Lesen sensibel sein")
	}
	g := rights.Combine(false, []rights.FunctionRow{{Key: "co", Scope: "mannschaft",
		Levels: map[rights.Block]rights.Level{rights.Spielerentwicklung: rights.Write}}}, map[string][]int{"co": {7}})
	if g.Can(rights.Spielerentwicklung, rights.Read) {
		t.Error("Mannschaftsfunktion darf kein vereinsweites Recht verleihen")
	}
	if !g.CanInKader(rights.Spielerentwicklung, rights.Write, 7) || g.CanInKader(rights.Spielerentwicklung, rights.Read, 8) {
		t.Error("Mannschaftsfunktion muss genau im zugeordneten Kader gelten")
	}
}

// Eine mannschaftsgebundene Funktion mit kinderschutz verleiht nichts.
func TestCombine_KinderschutzNichtAusMannschaftsfunktion(t *testing.T) {
	g := rights.Combine(false, []rights.FunctionRow{{Key: "co", Scope: "mannschaft",
		Levels: map[rights.Block]rights.Level{rights.Kinderschutz: rights.Write}}}, map[string][]int{"co": {7}})
	if g.Can(rights.Kinderschutz, rights.Read) || g.CanAny(rights.Kinderschutz, rights.Read) {
		t.Error("Mannschaftsfunktion darf kein kinderschutz-Recht verleihen")
	}
}
