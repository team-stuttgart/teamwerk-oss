package auth_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestLogin_TokenTraegtEffektiveRechte: Login schreibt die Stufen aus der DB
// (rights.Effective) in den Token, mannschaftsgebunden mit Kader, und
// club_functions bleibt parallel befüllt.
func TestLogin_TokenTraegtEffektiveRechte(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "Saison")
	team := testutil.CreateTeam(t, db, "Team")
	kader := testutil.CreateKader(t, db, team, season)
	userID := testutil.CreateUser(t, db, "standard")
	memberID := testutil.CreateMember(t, db, userID)
	testutil.AddClubFunction(t, db, memberID, "trainer")
	testutil.AddClubFunction(t, db, memberID, "kassierer")
	testutil.AddKaderTrainer(t, db, kader, memberID)
	srv := newAuthServer(t, db)

	res := testutil.Post(t, srv, "/api/auth/login", "",
		map[string]string{"email": emailSuffix(t, db, userID), "password": "test"})
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("login: %d", res.StatusCode)
	}
	var body map[string]string
	json.NewDecoder(res.Body).Decode(&body)
	claims, err := auth.ParseAccessToken(testutil.TestJWTSecret, body["access_token"])
	if err != nil {
		t.Fatal(err)
	}
	if claims.Perm["finanzen"] != "w" || claims.Perm["mitglieder"] != "r" {
		t.Errorf("perm = %v", claims.Perm)
	}
	if claims.TF["trainer"]["kader"] != "w" || !slices.Equal(claims.TK["trainer"], []int{kader}) {
		t.Errorf("tf = %v, tk = %v", claims.TF, claims.TK)
	}
	if !slices.Equal(claims.FK, []string{"kassierer", "trainer"}) || !slices.Equal(claims.Grant().Keys, claims.FK) {
		t.Errorf("fk = %v, Keys = %v", claims.FK, claims.Grant().Keys)
	}
	g := claims.Grant()
	if !g.CanInKader(rights.Kader, rights.Write, kader) || g.Can(rights.Kader, rights.Read) {
		t.Errorf("Grant aus dem Token: %+v", g)
	}
}

// TestToken_Groesse: auch die umfangreichste Persona (Vorstand + Trainer mit
// mehreren Kadern + Kassierer + Medien) bleibt unter 1280 Byte. Der Token
// steht nur im Speicher und im Authorization-Header (Server-Limit 8 KB), nie
// im Cookie; die Grenze bewacht das Wachstum je neuem Rechte-Block. Mit dem
// 19. Block (kinderschutz) lag die Persona bei 1029 Byte, daher die Anhebung
// von 1024 (Entscheidung im Change kinderschutz-nachweise).
func TestToken_Groesse(t *testing.T) {
	g := rights.SeedGrant("standard",
		[]string{"vorstand", "trainer", "kassierer", "medien", "sportliche_leitung"},
		[]int{101, 102, 103, 104, 105})
	tok, err := auth.IssueTestToken(testutil.TestJWTSecret, 4242, "langer.name@beispiel.de", "standard", g, true)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(tok); n >= 1280 {
		t.Errorf("Token %d Byte, Grenze 1280", n)
	}
	if strings.Count(tok, ".") != 2 {
		t.Fatalf("kein JWT: %q", tok)
	}
}

// TestIssueAccessToken_SeedGrant: Tokens ohne DB-Bezug (Tests) bekommen die
// Stufen aus dem Seed zu den Funktionsschlüsseln.
func TestIssueAccessToken_SeedGrant(t *testing.T) {
	tok, err := auth.IssueAccessToken(testutil.TestJWTSecret, 1, "x@test.local", "standard", []string{"vorstand"}, false)
	if err != nil {
		t.Fatal(err)
	}
	c, err := auth.ParseAccessToken(testutil.TestJWTSecret, tok)
	if err != nil {
		t.Fatal(err)
	}
	p := c.Principal()
	if !p.Can(rights.DiensteVerwaltung, rights.Write) || p.Can(rights.Training, rights.Write) || !p.Leadership {
		t.Errorf("vorstand aus Seed: %+v", p.Grant)
	}
}
