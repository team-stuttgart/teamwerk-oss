package scheduler

import (
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func TestPurgeChatReports_NurAbgeschlosseneNach12Monaten(t *testing.T) {
	db := testutil.NewDB(t)
	a, b := testutil.CreateUser(t, db, "standard"), testutil.CreateUser(t, db, "standard")
	for i, closed := range []any{nil, "2020-01-01 00:00:00", "2999-01-01 00:00:00"} {
		if _, err := db.Exec(`INSERT INTO chat_reports (message_id, reported_user_id, reporter_id, sealed, created_at, closed_at)
			VALUES (?, ?, ?, 'x', '2019-01-01 00:00:00', ?)`, i+1, a, b, closed); err != nil {
			t.Fatal(err)
		}
	}
	New(db, testutil.TestConfig(), nil).purgeChatReports()
	var ids string
	db.QueryRow(`SELECT group_concat(message_id) FROM chat_reports`).Scan(&ids)
	if ids != "1,3" {
		t.Errorf("übrig: %s, erwartet 1,3", ids)
	}
}
