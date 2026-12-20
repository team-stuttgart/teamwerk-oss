package members_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Profil vs. Mitglied: das Profil liest Name/Adresse aus users, der Vorstand
// pflegt members. Was der Vorstand am verknüpften Mitglied ändert, kommt im
// Profil an; was der Nutzer selbst setzt, geht nicht verloren.

type profileView struct {
	FirstName    string
	LastName     string
	Street       string `json:"street"`
	Zip          string `json:"zip"`
	City         string `json:"city"`
	DateOfBirth  string `json:"date_of_birth"`
	MapsProvider string `json:"maps_provider"`
}

func readProfile(t *testing.T, srv *httptest.Server, tok string) profileView {
	t.Helper()
	var p profileView
	res := testutil.Get(t, srv, "/api/profile/me", tok)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/profile/me: %d", res.StatusCode)
	}
	json.NewDecoder(res.Body).Decode(&p) //nolint:errcheck
	res.Body.Close()
	var a struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	res = testutil.Get(t, srv, "/api/profile/account", tok)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/profile/account: %d", res.StatusCode)
	}
	json.NewDecoder(res.Body).Decode(&a) //nolint:errcheck
	res.Body.Close()
	p.FirstName, p.LastName = a.FirstName, a.LastName
	return p
}

func putStatus(t *testing.T, srv *httptest.Server, path, tok string, body any) int {
	t.Helper()
	res := testutil.Do(t, srv, http.MethodPut, path, tok, body)
	res.Body.Close()
	return res.StatusCode
}

func usersCol(t *testing.T, db *sql.DB, userID int, col string) string {
	t.Helper()
	var v sql.NullString
	if err := db.QueryRow(`SELECT `+col+` FROM users WHERE id=?`, userID).Scan(&v); err != nil {
		t.Fatalf("users.%s: %v", col, err)
	}
	return v.String
}

func vorstandUpdate(street string) map[string]any {
	return map[string]any{
		"first_name": "Max", "last_name": "Mustermann",
		"street": street, "zip": "12345", "city": "Musterstadt",
		"date_of_birth": "2008-04-15", "join_date": "2020-01-01", "status": "aktiv",
	}
}

// Vorstand setzt Name und Adresse am Mitglied → Profil zeigt sie, users ist nachgezogen.
func TestProfil_ZeigtVomVorstandGepflegteMitgliedsdaten(t *testing.T) {
	database := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, database, "admin")
	userID := testutil.CreateUser(t, database, "standard")
	memberID := testutil.CreateMember(t, database, userID)
	srv := newMembersServer(t, database)

	if s := putStatus(t, srv, "/api/members/"+strconv.Itoa(memberID),
		testutil.Token(t, adminID, "admin", nil), vorstandUpdate("Musterweg 1")); s != http.StatusNoContent {
		t.Fatalf("PUT /api/members/{id}: %d", s)
	}

	p := readProfile(t, srv, testutil.Token(t, userID, "standard", nil))
	want := profileView{FirstName: "Max", LastName: "Mustermann", Street: "Musterweg 1", Zip: "12345",
		City: "Musterstadt", DateOfBirth: "2008-04-15", MapsProvider: "auto"}
	if p != want {
		t.Errorf("Profil = %+v, erwartet %+v", p, want)
	}
	if got := usersCol(t, database, userID, "street"); got != "Musterweg 1" {
		t.Errorf("users.street = %q, erwartet nachgezogen", got)
	}
}

// Der Vorstand ändert nur die Straße → selbst gepflegter Ort im Profil bleibt.
func TestProfil_VorstandUeberschreibtNurGeaenderteFelder(t *testing.T) {
	database := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, database, "admin")
	userID := testutil.CreateUser(t, database, "standard")
	memberID := testutil.CreateMember(t, database, userID)
	srv := newMembersServer(t, database)
	adminTok := testutil.Token(t, adminID, "admin", nil)

	putStatus(t, srv, "/api/members/"+strconv.Itoa(memberID), adminTok, vorstandUpdate("Musterweg 1"))
	if _, err := database.Exec(`UPDATE users SET city='Nachbarstadt' WHERE id=?`, userID); err != nil {
		t.Fatal(err)
	}
	putStatus(t, srv, "/api/members/"+strconv.Itoa(memberID), adminTok, vorstandUpdate("Musterweg 3"))

	if got := usersCol(t, database, userID, "street"); got != "Musterweg 3" {
		t.Errorf("users.street = %q, erwartet Musterweg 3", got)
	}
	if got := usersCol(t, database, userID, "city"); got != "Nachbarstadt" {
		t.Errorf("users.city = %q, selbst gepflegter Wert überschrieben", got)
	}
}

// Ohne jeden Schreibvorgang: leeres users-Feld fällt auf das Mitglied zurück.
func TestProfil_FallbackAufMitglied(t *testing.T) {
	database := testutil.NewDB(t)
	userID := testutil.CreateUser(t, database, "standard")
	memberID := testutil.CreateMember(t, database, userID)
	if _, err := database.Exec(`UPDATE members SET first_name='Max', last_name='Mustermann', street='Musterweg 1', zip='12345', city='Musterstadt' WHERE id=?`, memberID); err != nil {
		t.Fatal(err)
	}
	srv := newMembersServer(t, database)

	p := readProfile(t, srv, testutil.Token(t, userID, "standard", nil))
	if p.FirstName != "Max" || p.LastName != "Mustermann" || p.Street != "Musterweg 1" || p.City != "Musterstadt" {
		t.Errorf("Fallback greift nicht: %+v", p)
	}
}

// Regression: Karten-App wechseln (Tab „Sonstiges") darf Name/Adresse nicht leeren.
func TestProfil_KartenAppWechselBehaeltProfildaten(t *testing.T) {
	database := testutil.NewDB(t)
	userID := testutil.CreateUser(t, database, "standard")
	srv := newMembersServer(t, database)
	tok := testutil.Token(t, userID, "standard", nil)

	if s := putStatus(t, srv, "/api/profile/me", tok, map[string]string{
		"first_name": "Erika", "last_name": "Musterfrau", "street": "Beispielstr. 2",
		"zip": "12346", "city": "Musterstadt", "date_of_birth": "1990-05-12"}); s != http.StatusNoContent {
		t.Fatalf("PUT /api/profile/me (Profil): %d", s)
	}
	if s := putStatus(t, srv, "/api/profile/me", tok, map[string]string{"maps_provider": "apple"}); s != http.StatusNoContent {
		t.Fatalf("PUT /api/profile/me (Karten-App): %d", s)
	}

	p := readProfile(t, srv, tok)
	want := profileView{FirstName: "Erika", LastName: "Musterfrau", Street: "Beispielstr. 2", Zip: "12346",
		City: "Musterstadt", DateOfBirth: "1990-05-12", MapsProvider: "apple"}
	if p != want {
		t.Errorf("Profil = %+v, erwartet %+v", p, want)
	}
}

// Regression andersherum: Profil speichern setzt die Karten-App nicht auf auto zurück.
func TestProfil_SpeichernBehaeltKartenApp(t *testing.T) {
	database := testutil.NewDB(t)
	userID := testutil.CreateUser(t, database, "standard")
	srv := newMembersServer(t, database)
	tok := testutil.Token(t, userID, "standard", nil)

	putStatus(t, srv, "/api/profile/me", tok, map[string]string{"maps_provider": "google"})
	putStatus(t, srv, "/api/profile/me", tok, map[string]string{"first_name": "Erika", "last_name": "Musterfrau"})

	if got := usersCol(t, database, userID, "maps_provider"); got != "google" {
		t.Errorf("maps_provider = %q, erwartet google", got)
	}
}

// Fehlerfall: ungültige Karten-App → 400, Profil unverändert.
func TestProfil_UngueltigeKartenApp400(t *testing.T) {
	database := testutil.NewDB(t)
	userID := testutil.CreateUser(t, database, "standard")
	srv := newMembersServer(t, database)
	tok := testutil.Token(t, userID, "standard", nil)

	putStatus(t, srv, "/api/profile/me", tok, map[string]string{"first_name": "Erika"})
	if s := putStatus(t, srv, "/api/profile/me", tok, map[string]string{"maps_provider": "osm", "first_name": "X"}); s != http.StatusBadRequest {
		t.Fatalf("erwartet 400, bekommen %d", s)
	}
	if got := usersCol(t, database, userID, "first_name"); got != "Erika" {
		t.Errorf("first_name = %q, bei 400 darf nichts geschrieben werden", got)
	}
}

// Angenommener Änderungsantrag („profil") zieht das Nutzerprofil nach.
func TestProfil_AngenommenerAntragZiehtNutzerNach(t *testing.T) {
	database := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, database, "admin")
	userID := testutil.CreateUser(t, database, "standard")
	memberID := testutil.CreateMember(t, database, userID)
	srv := newMembersServer(t, database)

	res := testutil.Do(t, srv, http.MethodPost, "/api/members/"+strconv.Itoa(memberID)+"/change-request",
		testutil.Token(t, userID, "standard", nil),
		map[string]any{"field_name": "profil", "new_value": map[string]string{
			"first_name": "Max", "last_name": "Mustermann", "street": "Antragsweg 5", "zip": "12345", "city": "Musterstadt"}})
	res.Body.Close()
	if res.StatusCode >= 300 {
		t.Fatalf("change-request: %d", res.StatusCode)
	}
	// Der Antrag allein ändert users nicht (er ist noch nicht angenommen).
	database.Exec(`UPDATE users SET street=NULL WHERE id=?`, userID) //nolint:errcheck
	var draftID int
	if err := database.QueryRow(`SELECT id FROM member_change_drafts WHERE member_id=?`, memberID).Scan(&draftID); err != nil {
		t.Fatalf("draft: %v", err)
	}
	res = testutil.Do(t, srv, http.MethodPost,
		"/api/members/"+strconv.Itoa(memberID)+"/change-drafts/"+strconv.Itoa(draftID)+"/accept",
		testutil.Token(t, adminID, "admin", nil), nil)
	res.Body.Close()
	if res.StatusCode >= 300 {
		t.Fatalf("accept: %d", res.StatusCode)
	}
	if got := usersCol(t, database, userID, "street"); got != "Antragsweg 5" {
		t.Errorf("users.street = %q, erwartet Antragsweg 5", got)
	}
}
