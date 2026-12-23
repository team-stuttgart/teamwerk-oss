package development

import (
	"context"
	"database/sql"
	"errors"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// access ist das Ergebnis einer Objektprüfung: none → 404 (Existenz nicht
// erratbar), read → nur lesen (Mutation 403), write → alles.
type access int

const (
	accessNone access = iota
	accessRead
	accessWrite
)

func levelAccess(can func(rights.Level) bool) access {
	switch {
	case can(rights.Write):
		return accessWrite
	case can(rights.Read):
		return accessRead
	}
	return accessNone
}

// kaderInfo ist der für Prüfungen nötige Teil eines Kaders.
type kaderInfo struct {
	ID       int
	Kind     string
	Name     string
	SeasonID int
}

// loadKader liefert den Kader; found=false, wenn es ihn nicht gibt.
func (h *Handler) loadKader(ctx context.Context, id int) (kaderInfo, bool, error) {
	k := kaderInfo{ID: id}
	err := h.db.QueryRowContext(ctx, `SELECT k.kind, COALESCE(`+kaderNameSQL("k")+`, ''), k.season_id
		FROM kader k WHERE k.id = ?`, id).Scan(&k.Kind, &k.Name, &k.SeasonID)
	if errors.Is(err, sql.ErrNoRows) {
		return k, false, nil
	}
	return k, err == nil, err
}

// kaderAccess: Stufe des Aufrufers für diesen Kader (vereinsweit oder über
// eine Mannschaftsfunktion im Kader).
func kaderAccess(claims *auth.Claims, kaderID int) access {
	if claims == nil {
		return accessNone
	}
	return levelAccess(func(l rights.Level) bool {
		return claims.CanInKader(rights.Spielerentwicklung, l, kaderID)
	})
}

// activeKaderOf liefert die Mannschaftskader der aktiven Saison, denen das
// Mitglied im Stamm- oder erweiterten Kader angehört.
func (h *Handler) activeKaderOf(ctx context.Context, memberID int) ([]int, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT k.id FROM kader k
		JOIN seasons s ON s.id = k.season_id AND s.is_active = 1
		WHERE k.kind = 'team' AND (
			EXISTS (SELECT 1 FROM kader_members km WHERE km.kader_id = k.id AND km.member_id = ?)
			OR EXISTS (SELECT 1 FROM kader_extended_members kem WHERE kem.kader_id = k.id AND kem.member_id = ?))`,
		memberID, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// memberAccess: Stufe des Aufrufers für ein Mitglied — vereinsweit oder über
// einen Kader der AKTIVEN Saison, dem das Mitglied angehört (wie das
// Trainingstagebuch: ein Kaderwechsel entzieht den Zugriff ohne Nachpflege).
// Ein unbekanntes Mitglied ergibt accessNone.
func (h *Handler) memberAccess(ctx context.Context, claims *auth.Claims, memberID int) (access, error) {
	if claims == nil {
		return accessNone, nil
	}
	var exists bool
	if err := h.db.QueryRowContext(ctx, `SELECT COUNT(*) > 0 FROM members WHERE id = ?`, memberID).Scan(&exists); err != nil {
		return accessNone, err
	}
	if !exists {
		return accessNone, nil
	}
	club := levelAccess(func(l rights.Level) bool { return claims.Can(rights.Spielerentwicklung, l) })
	if club == accessWrite || !claims.CanAny(rights.Spielerentwicklung, rights.Read) {
		return club, nil
	}
	kader, err := h.activeKaderOf(ctx, memberID)
	if err != nil {
		return accessNone, err
	}
	best := club
	for _, k := range kader {
		if a := kaderAccess(claims, k); a > best {
			best = a
		}
	}
	return best, nil
}

// inKader prüft, ob das Mitglied zum Stamm- oder erweiterten Kader gehört.
func (h *Handler) inKader(ctx context.Context, kaderID, memberID int) (bool, error) {
	var ok bool
	err := h.db.QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM kader_members WHERE kader_id = ? AND member_id = ?)
		OR EXISTS (SELECT 1 FROM kader_extended_members WHERE kader_id = ? AND member_id = ?)`,
		kaderID, memberID, kaderID, memberID).Scan(&ok)
	return ok, err
}
