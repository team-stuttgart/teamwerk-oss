package members

import (
	"context"
	"database/sql"
	"log/slog"
)

// memberContact ist der Teil eines Mitglieds, den auch das Nutzerprofil
// (users) führt: Name, Adresse, Geburtsdatum.
type memberContact struct {
	userID      sql.NullInt64
	firstName   string
	lastName    string
	street      string
	zip         string
	city        string
	dateOfBirth string
}

func (h *Handler) readMemberContact(ctx context.Context, memberID int) (memberContact, error) {
	var c memberContact
	err := h.db.QueryRowContext(ctx,
		`SELECT user_id, first_name, last_name, COALESCE(street,''), COALESCE(zip,''), COALESCE(city,''),
		        substr(COALESCE(date_of_birth,''), 1, 10)
		 FROM members WHERE id=?`, memberID,
	).Scan(&c.userID, &c.firstName, &c.lastName, &c.street, &c.zip, &c.city, &c.dateOfBirth)
	return c, err
}

// syncUserContact überträgt die Felder, die sich am Mitglied gegenüber before
// geändert haben, in den verknüpften Nutzer. Nur geänderte Felder: was der
// Nutzer selbst im Profil gesetzt hat, bleibt stehen, solange der Vorstand
// dasselbe Feld nicht anfasst. Gehören einem Nutzer mehrere Mitglieder, ist
// kein Datensatz maßgeblich — dann wird nichts übertragen. Ein geschlossenes
// Konto bleibt unberührt: beim pseudonymisierten hängt das Mitglied noch am
// Konto, und ein Sync schriebe den echten Namen zurück (Change
// nutzerkonto-schliessen).
func (h *Handler) syncUserContact(ctx context.Context, memberID int, before memberContact) {
	after, err := h.readMemberContact(ctx, memberID)
	if err != nil || !after.userID.Valid {
		return
	}
	var linked int
	if err := h.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM members WHERE user_id=?`, after.userID.Int64).Scan(&linked); err != nil || linked != 1 {
		return
	}
	// Wurde das Mitglied erst jetzt verknüpft, gilt jedes Feld als geändert.
	if before.userID != after.userID {
		before = memberContact{}
	}
	sets := []string{}
	args := []any{}
	if after.firstName != before.firstName {
		sets, args = append(sets, "first_name=?"), append(args, after.firstName)
	}
	if after.lastName != before.lastName {
		sets, args = append(sets, "last_name=?"), append(args, after.lastName)
	}
	for _, f := range []struct {
		col           string
		before, after string
	}{
		{"street", before.street, after.street},
		{"zip", before.zip, after.zip},
		{"city", before.city, after.city},
		{"date_of_birth", before.dateOfBirth, after.dateOfBirth},
	} {
		if f.after != f.before {
			sets, args = append(sets, f.col+"=?"), append(args, nullableString(f.after))
		}
	}
	if len(sets) == 0 {
		return
	}
	args = append(args, after.userID.Int64)
	q := `UPDATE users SET updated_at=CURRENT_TIMESTAMP`
	for _, s := range sets {
		q += ", " + s
	}
	if _, err := h.db.ExecContext(ctx, q+` WHERE id=? AND closed_at IS NULL`, args...); err != nil {
		slog.Error("members: Nutzerprofil nicht nachgezogen", "member_id", memberID, "err", err)
	}
}
