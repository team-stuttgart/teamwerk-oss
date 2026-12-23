package calendar_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// veventBlock schneidet das VEVENT mit der gegebenen UID aus dem entfalteten Feed.
func veventBlock(t *testing.T, body, uid string) string {
	t.Helper()
	i := strings.Index(body, "UID:"+uid)
	if i < 0 {
		t.Fatalf("UID %s fehlt im Feed:\n%s", uid, body)
	}
	start := strings.LastIndex(body[:i], "BEGIN:VEVENT")
	end := strings.Index(body[i:], "END:VEVENT")
	return body[start : i+end]
}

func sequenceOf(t *testing.T, block string) int {
	t.Helper()
	m := regexp.MustCompile(`(?m)^SEQUENCE:(\d+)\r?$`).FindStringSubmatch(block)
	if m == nil {
		t.Fatalf("SEQUENCE fehlt:\n%s", block)
	}
	var n int
	fmt.Sscan(m[1], &n)
	return n
}

// Wird eine Spielerin des erweiterten Kaders nachträglich aufgestellt, muss der
// Termin für Kalender-Apps als neue Fassung erkennbar sein: SEQUENCE steigt.
// Ohne Änderung bleibt der Body Byte für Byte gleich.
func TestFeed_NachtraeglichAufgestellt_ErhoehtSequence(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "mB1")
	userID := testutil.CreateUser(t, db, "standard")
	memberID := testutil.CreateMember(t, db, userID)
	kaderID := testutil.CreateKader(t, db, teamID, seasonID)
	if _, err := db.Exec(`INSERT INTO kader_extended_members (kader_id, member_id) VALUES (?, ?)`, kaderID, memberID); err != nil {
		t.Fatalf("erw. Kader: %v", err)
	}
	gameID := testutil.CreateGame(t, db, seasonID, teamID, "2026-11-15")
	other := testutil.CreateMember(t, db, 0)
	if _, err := db.Exec(`INSERT INTO game_lineup (game_id, member_id) VALUES (?, ?)`, gameID, other); err != nil {
		t.Fatalf("Aufstellung: %v", err)
	}

	srv := prodserver.New(t, db)
	tok := postToken(t, srv, testutil.Token(t, userID, "standard", nil), allTogglesOn())
	feed := func() string {
		res := testutil.Get(t, srv, "/api/calendar/feed/"+tok["token"].(string), "")
		defer res.Body.Close()
		return unfoldICS(readBody(t, res.Body))
	}
	uid := fmt.Sprintf("game-%d@teamwerk", gameID)

	before := feed()
	if again := feed(); again != before {
		t.Errorf("unveränderte Daten: zweiter Abruf weicht ab")
	}
	if !strings.Contains(before, "REFRESH-INTERVAL;VALUE=DURATION:PT1H") || !strings.Contains(before, "X-PUBLISHED-TTL:PT1H") {
		t.Errorf("Abrufintervall fehlt:\n%s", before)
	}
	b := veventBlock(t, before, uid)
	if !strings.Contains(b, "nicht aufgestellt") || !strings.Contains(b, "LAST-MODIFIED:") {
		t.Errorf("vorher: erwartet 'nicht aufgestellt' und LAST-MODIFIED:\n%s", b)
	}

	if _, err := db.Exec(`INSERT INTO game_lineup (game_id, member_id) VALUES (?, ?)`, gameID, memberID); err != nil {
		t.Fatalf("nominieren: %v", err)
	}
	a := veventBlock(t, feed(), uid)
	if strings.Contains(a, "nicht aufgestellt") || !strings.Contains(a, "aufgestellt") {
		t.Errorf("nachher: erwartet 'aufgestellt':\n%s", a)
	}
	if sb, sa := sequenceOf(t, b), sequenceOf(t, a); sa <= sb {
		t.Errorf("SEQUENCE %d → %d, muss steigen", sb, sa)
	}
}
