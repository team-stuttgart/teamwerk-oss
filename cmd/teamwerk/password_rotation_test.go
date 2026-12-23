package main

import (
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/db"
)

// TestCLI_PasswordRotationCancel: der Notausgang entfernt genau die jüngste
// manuelle Rotation.
func TestCLI_PasswordRotationCancel(t *testing.T) {
	path := dbPathForTest(t)
	database, err := db.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for _, c := range []string{"alt", "neu"} {
		if _, err := database.Exec(`INSERT INTO password_rotations (comment, mode, due_at)
			VALUES (?, 'lock', CURRENT_TIMESTAMP)`, c); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	database.Close()

	if err := passwordRotationCmd([]string{"cancel", "--db", path}); err != nil {
		t.Fatalf("cancel: %v", err)
	}

	database, _ = db.Open(path)
	defer database.Close()
	var comments []string
	rows, _ := database.Query(`SELECT comment FROM password_rotations`)
	for rows.Next() {
		var c string
		rows.Scan(&c) //nolint:errcheck
		comments = append(comments, c)
	}
	rows.Close()
	if len(comments) != 1 || comments[0] != "alt" {
		t.Errorf("verbleibend %v, erwartet [alt]", comments)
	}
}

func TestCLI_PasswordRotation_Usage(t *testing.T) {
	if err := passwordRotationCmd(nil); err == nil {
		t.Error("ohne Unterbefehl erwartet Fehler")
	}
}
