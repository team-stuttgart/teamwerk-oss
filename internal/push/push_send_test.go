package push

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	_ "modernc.org/sqlite"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
)

// newSubDB opens an in-memory SQLite with just the push_subscriptions table.
// The push send path only touches this table by id, so no full migration chain
// (and thus no testutil, which would create an import cycle) is needed here.
func newSubDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE push_subscriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		endpoint TEXT NOT NULL UNIQUE,
		p256dh TEXT NOT NULL,
		auth TEXT NOT NULL
	)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	return db
}

func seedSub(t *testing.T, db *sql.DB, userID int) int {
	t.Helper()
	res, err := db.Exec(
		`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth) VALUES (?, ?, ?, ?)`,
		userID, "https://fcm.googleapis.com/fcm/send/test-1", "p", "a")
	if err != nil {
		t.Fatalf("seedSub: %v", err)
	}
	id, _ := res.LastInsertId()
	return int(id)
}

func subExists(t *testing.T, db *sql.DB, id int) bool {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM push_subscriptions WHERE id = ?`, id).Scan(&n); err != nil {
		t.Fatalf("subExists: %v", err)
	}
	return n == 1
}

// testCfg carries a non-empty VAPID key so the send guard does not short-circuit;
// the actual webpush call is replaced via the sendNotification seam.
func testCfg() *appconfig.Config {
	return &appconfig.Config{
		VAPIDPublicKey:  "test-public",
		VAPIDPrivateKey: "test-private",
		VAPIDEmail:      "mailto:test@test.local",
	}
}

// stubSend replaces the sendNotification seam with one returning the given
// status code and restores the original on cleanup.
func stubSend(t *testing.T, status int) {
	t.Helper()
	orig := sendNotification
	sendNotification = func(_ []byte, _ *webpush.Subscription, _ *webpush.Options) (*http.Response, error) {
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(""))}, nil
	}
	t.Cleanup(func() { sendNotification = orig })
}

// TestSendToUsers_DeletesOnPermanentFailure: 410/404 mean the endpoint is gone
// for good → the subscription is removed.
func TestSendToUsers_DeletesOnPermanentFailure(t *testing.T) {
	for _, status := range []int{http.StatusGone, http.StatusNotFound} {
		db := newSubDB(t)
		subID := seedSub(t, db, 1)
		stubSend(t, status)

		SendToUsers(db, testCfg(), []int{1}, "t", "b", "/x")

		if subExists(t, db, subID) {
			t.Fatalf("status %d: subscription should have been deleted", status)
		}
	}
}

// TestSendToUsers_KeepsOnTransientFailure: 400/401/5xx are transient (VAPID
// signing / payload faults) → the subscription MUST be retained (Regression
// Defekt 2 — früher löschte 400/401 ein gültiges Abo).
func TestSendToUsers_KeepsOnTransientFailure(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError} {
		db := newSubDB(t)
		subID := seedSub(t, db, 1)
		stubSend(t, status)

		SendToUsers(db, testCfg(), []int{1}, "t", "b", "/x")

		if !subExists(t, db, subID) {
			t.Fatalf("status %d: subscription must be kept, not deleted", status)
		}
	}
}

// TestSendToUserWithBadge_DeleteMatrix mirrors the matrix for the badge variant.
func TestSendToUserWithBadge_DeleteMatrix(t *testing.T) {
	cases := []struct {
		status   int
		wantKept bool
	}{
		{http.StatusGone, false},
		{http.StatusNotFound, false},
		{http.StatusBadRequest, true},
		{http.StatusUnauthorized, true},
		{http.StatusInternalServerError, true},
	}
	for _, c := range cases {
		db := newSubDB(t)
		subID := seedSub(t, db, 1)
		stubSend(t, c.status)

		SendToUserWithBadge(db, testCfg(), 1, "t", "b", "/x", 5)

		if got := subExists(t, db, subID); got != c.wantKept {
			t.Fatalf("status %d: kept=%v, want %v", c.status, got, c.wantKept)
		}
	}
}

func TestValidEndpoint(t *testing.T) {
	ok := []string{
		"https://fcm.googleapis.com/fcm/send/abc",
		"https://updates.push.services.mozilla.com/wpush/v2/abc",
		"https://web.push.apple.com/abc",
		"https://wns2-par02p.notify.windows.com/w/?token=abc",
	}
	bad := []string{
		"http://fcm.googleapis.com/fcm/send/abc",
		"https://127.0.0.1:8080/api/members",
		"https://169.254.169.254/latest/meta-data",
		"https://fcm.googleapis.com.evil.example/x",
		"https://evilfcm.googleapis.com.example/x",
		"https://fcm.googleapis.com:8443/x",
		"https://user:pw@fcm.googleapis.com/x",
		"",
	}
	for _, u := range ok {
		if !ValidEndpoint(u) {
			t.Errorf("ValidEndpoint(%q) = false, want true", u)
		}
	}
	for _, u := range bad {
		if ValidEndpoint(u) {
			t.Errorf("ValidEndpoint(%q) = true, want false", u)
		}
	}
}

// TestSendToUsers_ParallelBegrenztUndVollstaendig: viele Subscriptions gehen
// alle raus, aber nie mehr als sendParallel gleichzeitig; das Aufräumen bei
// 410 greift für jede einzelne.
func TestSendToUsers_ParallelBegrenztUndVollstaendig(t *testing.T) {
	db := newSubDB(t)
	// :memory: gilt je Verbindung — die parallelen Aufräum-Deletes müssen
	// dieselbe Verbindung nutzen.
	db.SetMaxOpenConns(1)
	const n = 30
	users := make([]int, n)
	for i := range n {
		users[i] = i + 1
		if _, err := db.Exec(
			`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth) VALUES (?, ?, 'p', 'a')`,
			i+1, fmt.Sprintf("https://fcm.googleapis.com/fcm/send/test-%d", i)); err != nil {
			t.Fatal(err)
		}
	}

	var active, peak, calls atomic.Int64
	orig := sendNotification
	sendNotification = func(_ []byte, _ *webpush.Subscription, _ *webpush.Options) (*http.Response, error) {
		cur := active.Add(1)
		for p := peak.Load(); cur > p && !peak.CompareAndSwap(p, cur); p = peak.Load() {
		}
		time.Sleep(5 * time.Millisecond)
		active.Add(-1)
		calls.Add(1)
		return &http.Response{StatusCode: http.StatusGone, Body: io.NopCloser(strings.NewReader(""))}, nil
	}
	t.Cleanup(func() { sendNotification = orig })

	SendToUsers(db, testCfg(), users, "t", "b", "/x")

	if calls.Load() != n {
		t.Fatalf("%d von %d Subscriptions angefragt", calls.Load(), n)
	}
	if p := peak.Load(); p > sendParallel || p < 2 {
		t.Fatalf("gleichzeitig maximal %d, erwartet 2..%d", p, sendParallel)
	}
	var left int
	db.QueryRow(`SELECT COUNT(*) FROM push_subscriptions`).Scan(&left)
	if left != 0 {
		t.Fatalf("%d Subscriptions nach 410 übrig", left)
	}
}
