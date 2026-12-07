package rights

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Querier ist die Teilmenge von *sql.DB/*sql.Tx, die rights braucht.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Grant sind die effektiven Rechte eines Nutzers.
type Grant struct {
	// Admin: System-Rolle admin, besteht jede Prüfung.
	Admin bool
	// Club: Stufen aus vereinsweiten Funktionen.
	Club map[Block]Level
	// TeamFunctions: Stufen je mannschaftsgebundener Funktion (nur
	// mannschaftsfähige Blöcke). Quelle von Team und Kader.
	TeamFunctions map[string]map[Block]Level
	// KaderFunctions: je Kader (aktive und später beginnende Saisons) die
	// mannschaftsgebundenen Funktionen, in denen der Nutzer dort zugeordnet ist
	// (kader_staff). Quelle von Kader.
	KaderFunctions map[int][]string
	// Team: Maximum über alle mannschaftsgebundenen Funktionen — für Tier-Gates
	// (CanAny); das Objekt prüft der Handler.
	Team map[Block]Level
	// Kader: Stufen je Kader aus den dort zugeordneten Funktionen. Trainer (S) in
	// Kader A und Teammanager (L) in Kader B ergibt für B nur L.
	Kader map[int]map[Block]Level
	// Keys: Schlüssel der nicht archivierten Funktionen, sortiert.
	Keys []string
	// Player: eine Funktion mit Eigenschaft „zählt als Spieler“.
	Player bool
	// Leadership: eine Funktion mit Eigenschaft „Leitungsgruppe“.
	Leadership bool
}

// Can meldet eine vereinsweite Stufe von mindestens l.
func (g Grant) Can(b Block, l Level) bool {
	if g.Admin {
		return true
	}
	return l > None && g.Club[b] >= l
}

// CanAny meldet die Stufe vereinsweit oder für irgendeine Mannschaft. Für
// Tier-Gates; das Objekt prüft der Handler.
func (g Grant) CanAny(b Block, l Level) bool {
	return g.Can(b, l) || (l > None && g.Team[b] >= l)
}

// CanInKader meldet die Stufe vereinsweit oder mannschaftsgebunden für kaderID.
func (g Grant) CanInKader(b Block, l Level, kaderID int) bool {
	return g.Can(b, l) || (l > None && g.Kader[kaderID][b] >= l)
}

// KaderCan meldet die Stufe allein aus mannschaftsgebundenen Funktionen, die
// der Nutzer trägt und für kaderID zugeordnet hat — ohne vereinsweite Rechte.
// Für Regeln, die bewusst nur den Stab des Kaders meinen (Absagegründe, Δ10).
func (g Grant) KaderCan(b Block, l Level, kaderID int) bool {
	return l > None && g.Kader[kaderID][b] >= l
}

// TeamKader liefert die Kader mit mindestens einer mannschaftsgebundenen
// Funktion, sortiert.
func (g Grant) TeamKader() []int {
	ids := make([]int, 0, len(g.KaderFunctions))
	for k := range g.KaderFunctions {
		ids = append(ids, k)
	}
	sort.Ints(ids)
	return ids
}

// TeamCan meldet die Stufe aus einer mannschaftsgebundenen Funktion — ohne
// vereinsweite Stufen und ohne Admin. Für Regeln, die bewusst an der
// Mannschaftsfunktion hängen (Absagegründe sieht der Trainer, nicht die
// sportliche Leitung; Spec rsvp-reason-visibility).
func (g Grant) TeamCan(b Block, l Level) bool {
	return l > None && g.Team[b] >= l
}

// HasKey meldet, ob der Nutzer die Funktion mit dem Schlüssel trägt.
func (g Grant) HasKey(key string) bool {
	return slices.Contains(g.Keys, key)
}

// AdminGrant liefert die Rechte der System-Rolle admin: jeder Block Write,
// vereinsweit.
func AdminGrant() Grant {
	g := emptyGrant()
	g.Admin = true
	for _, i := range catalog {
		g.Club[i.Block] = Write
	}
	return g
}

func emptyGrant() Grant {
	return Grant{Club: map[Block]Level{}, Team: map[Block]Level{}, Kader: map[int]map[Block]Level{},
		TeamFunctions: map[string]map[Block]Level{}, KaderFunctions: map[int][]string{}}
}

// FunctionRow ist eine Funktion samt Stufen, wie sie Effective und die
// Verwaltungs-Vorschau auswerten.
type FunctionRow struct {
	Key        string
	Scope      string // "verein" | "mannschaft"
	Player     bool
	Leadership bool
	Levels     map[Block]Level
}

// Combine bildet aus den Funktionen eines Nutzers die effektiven Stufen: das
// Maximum je Block, getrennt nach Geltungsbereich, und je Kader das Maximum
// der dort zugeordneten Mannschaftsfunktionen (kaderByFunction: Funktions-
// schlüssel → Kader). Unbekannte Blöcke und mannschaftsgebundene Grants auf
// nicht mannschaftsfähige Blöcke fallen weg. Rein, ohne DB — die Vorschau
// rechnet damit vor/nach einer Änderung.
func Combine(admin bool, fns []FunctionRow, kaderByFunction map[string][]int) Grant {
	g := emptyGrant()
	if admin {
		g = AdminGrant()
	}
	for _, f := range fns {
		g.Keys = append(g.Keys, f.Key)
		g.Player = g.Player || f.Player
		g.Leadership = g.Leadership || f.Leadership
		team := f.Scope == "mannschaft"
		levels := map[Block]Level{}
		for b, l := range f.Levels {
			info, ok := byBlock[b]
			if !ok || !Valid(b, l) || l == None {
				continue
			}
			if team {
				if !info.TeamCapable {
					continue
				}
				levels[b] = l
			} else if !admin {
				g.Club[b] = max(g.Club[b], l)
			}
		}
		if team {
			g.TeamFunctions[f.Key] = levels
			for _, k := range kaderByFunction[f.Key] {
				if !slices.Contains(g.KaderFunctions[k], f.Key) {
					g.KaderFunctions[k] = append(g.KaderFunctions[k], f.Key)
				}
			}
		}
	}
	sort.Strings(g.Keys)
	g.Keys = slices.Compact(g.Keys)
	g.derive()
	return g
}

// derive berechnet Team und Kader aus TeamFunctions und KaderFunctions.
func (g *Grant) derive() {
	g.Team = map[Block]Level{}
	for _, levels := range g.TeamFunctions {
		for b, l := range levels {
			g.Team[b] = max(g.Team[b], l)
		}
	}
	g.Kader = map[int]map[Block]Level{}
	for k, keys := range g.KaderFunctions {
		sort.Strings(keys)
		m := map[Block]Level{}
		for _, key := range keys {
			for b, l := range g.TeamFunctions[key] {
				m[b] = max(m[b], l)
			}
		}
		g.Kader[k] = m
	}
}

// FromParts baut einen Grant aus seinen gespeicherten Teilen (Token) und
// berechnet Team und Kader neu.
func FromParts(admin bool, club map[Block]Level, teamFunctions map[string]map[Block]Level,
	kaderFunctions map[int][]string, keys []string, player, leadership bool) Grant {
	g := emptyGrant()
	if admin {
		g = AdminGrant()
	} else if club != nil {
		g.Club = club
	}
	if teamFunctions != nil {
		g.TeamFunctions = teamFunctions
	}
	if kaderFunctions != nil {
		g.KaderFunctions = kaderFunctions
	}
	g.Keys, g.Player, g.Leadership = keys, player, leadership
	g.derive()
	return g
}

// Effective liest die effektiven Rechte eines Nutzers aus der DB: System-Rolle,
// nicht archivierte Funktionen aller mit ihm verknüpften Mitglieder und die
// Kader seiner mannschaftsgebundenen Funktionen. Ein unbekannter Nutzer
// bekommt einen leeren Grant.
func Effective(ctx context.Context, q Querier, userID int) (Grant, error) {
	var role string
	err := q.QueryRowContext(ctx, `SELECT role FROM users WHERE id = ?`, userID).Scan(&role)
	if err == sql.ErrNoRows {
		return Combine(false, nil, nil), nil
	}
	if err != nil {
		return Grant{}, fmt.Errorf("rights: role: %w", err)
	}
	return EffectiveAs(ctx, q, userID, role == "admin")
}

// EffectiveAs liest die Rechte wie Effective, nimmt die Admin-Eigenschaft aber
// vom Aufrufer statt aus users.role: Login und Refresh setzen sie nur bei
// angenommener Admin-Rolle (Change admin-rolle-auf-zeit), sonst rechnet das
// Konto mit seinen Vereinsfunktionen wie jedes andere.
func EffectiveAs(ctx context.Context, q Querier, userID int, admin bool) (Grant, error) {
	fns, err := userFunctions(ctx, q, userID)
	if err != nil {
		return Grant{}, err
	}
	var kader map[string][]int
	for _, f := range fns {
		if f.Scope == "mannschaft" {
			if kader, err = teamKader(ctx, q, userID); err != nil {
				return Grant{}, err
			}
			break
		}
	}
	return Combine(admin, fns, kader), nil
}

// UserFunctions liest die nicht archivierten Funktionen eines Nutzers samt
// Stufen — Eingang von Combine, z. B. für eine Vorschau mit geänderter Funktion.
func UserFunctions(ctx context.Context, q Querier, userID int) ([]FunctionRow, error) {
	return userFunctions(ctx, q, userID)
}

// UserTeamKader liest je mannschaftsgebundener Funktion die Kader eines
// Nutzers (wie Effective).
func UserTeamKader(ctx context.Context, q Querier, userID int) (map[string][]int, error) {
	return teamKader(ctx, q, userID)
}

// userFunctions liest die nicht archivierten Funktionen samt Stufen.
func userFunctions(ctx context.Context, q Querier, userID int) ([]FunctionRow, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT cf.key, cf.scope, cf.is_player, cf.leadership_group,
		       COALESCE(p.block, ''), COALESCE(p.level, '')
		FROM members m
		JOIN member_club_functions mcf ON mcf.member_id = m.id
		JOIN club_functions cf ON cf.key = mcf.function AND cf.archived_at IS NULL
		LEFT JOIN club_function_permissions p ON p.function_id = cf.id
		WHERE m.user_id = ?
		ORDER BY cf.key`, userID)
	if err != nil {
		return nil, fmt.Errorf("rights: functions: %w", err)
	}
	defer rows.Close()
	byKey := map[string]*FunctionRow{}
	var order []string
	for rows.Next() {
		var key, scope, block, level string
		var player, leadership bool
		if err := rows.Scan(&key, &scope, &player, &leadership, &block, &level); err != nil {
			return nil, fmt.Errorf("rights: scan: %w", err)
		}
		f, ok := byKey[key]
		if !ok {
			f = &FunctionRow{Key: key, Scope: scope, Player: player, Leadership: leadership, Levels: map[Block]Level{}}
			byKey[key] = f
			order = append(order, key)
		}
		if block != "" {
			f.Levels[Block(block)] = max(f.Levels[Block(block)], ParseLevel(level))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rights: rows: %w", err)
	}
	out := make([]FunctionRow, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out, nil
}

// teamKader liest je Funktion die Kader der aktiven und später beginnenden
// Saisons (die Kaderplanung der nächsten Saison läuft vor ihrer Aktivierung),
// denen der Nutzer über kader_staff zugeordnet ist.
func teamKader(ctx context.Context, q Querier, userID int) (map[string][]int, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT DISTINCT ks.function_key, ks.kader_id
		FROM kader_staff ks
		JOIN members m ON m.id = ks.member_id
		JOIN kader k ON k.id = ks.kader_id
		JOIN seasons s ON s.id = k.season_id
		WHERE m.user_id = ?
		  AND (s.is_active = 1 OR substr(s.start_date, 1, 10) >
		       (SELECT substr(start_date, 1, 10) FROM seasons WHERE is_active = 1))
		ORDER BY ks.function_key, ks.kader_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("rights: team kader: %w", err)
	}
	defer rows.Close()
	out := map[string][]int{}
	for rows.Next() {
		var key string
		var id int
		if err := rows.Scan(&key, &id); err != nil {
			return nil, fmt.Errorf("rights: scan kader: %w", err)
		}
		out[key] = append(out[key], id)
	}
	return out, rows.Err()
}

// Scope schränkt UsersWith auf den Geltungsbereich ein.
type Scope int

const (
	// AnyScope: vereinsweite und (bei mannschaftsfähigen Blöcken)
	// mannschaftsgebundene Funktionen.
	AnyScope Scope = iota
	// ClubScope: nur vereinsweite Funktionen.
	ClubScope
)

// UsersWith liefert die IDs aller Nutzer, die über eine nicht archivierte
// Funktion mindestens die Stufe l am Block b tragen. Die System-Rolle admin
// zählt nicht von selbst dazu: das sind Empfängermengen fachlicher Meldungen,
// nicht Zugriffsprüfungen.
func UsersWith(ctx context.Context, q Querier, b Block, l Level, scope Scope) ([]int, error) {
	info, ok := byBlock[b]
	if !ok || l == None {
		return nil, nil
	}
	levels := []any{"write"}
	if l == Read {
		levels = append(levels, "read")
	}
	scopes := []string{"'verein'"}
	if scope == AnyScope && info.TeamCapable {
		scopes = append(scopes, "'mannschaft'")
	}
	args := append([]any{string(b)}, levels...)
	rows, err := q.QueryContext(ctx, `
		SELECT DISTINCT m.user_id
		FROM members m
		JOIN member_club_functions mcf ON mcf.member_id = m.id
		JOIN club_functions cf ON cf.key = mcf.function AND cf.archived_at IS NULL
		JOIN club_function_permissions p ON p.function_id = cf.id
		WHERE m.user_id IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM users cu WHERE cu.id = m.user_id AND cu.closed_at IS NOT NULL)
		  AND p.block = ? AND p.level IN (?`+strings.Repeat(",?", len(levels)-1)+`)
		  AND cf.scope IN (`+strings.Join(scopes, ",")+`)
		ORDER BY m.user_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("rights: users with %s: %w", b, err)
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("rights: scan user: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
