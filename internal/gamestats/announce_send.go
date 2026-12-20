package gamestats

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// Kategorien der Ergebnis-Meldung (notification_preferences, user_events).
const (
	CategoryOwn  = "ergebnisse_eigene"
	CategoryClub = "ergebnisse_verein"
)

// EventResults ist das SSE-Ereignis, nach dem offene Sitzungen ihre
// offenen Ergebnis-Meldungen neu abfragen (nur aus dem Server-Prozess; der
// Cron-Abruf hat keinen Hub).
const EventResults = "game-results"

// announceMaxAgeSQL begrenzt, wie lange eine nie versandte Meldung noch
// rausgeht. Fiel der Versand aus (Absturz zwischen Erkennen und Versenden),
// holt der nächste Lauf ihn nach — aber kein Push zu einem Spiel von gestern
// Mittag, wenn der Server einen Tag lang stand.
const announceMaxAgeSQL = "-6 hours"

// SendFunc ist die Signatur von notify.Send. Der Versand wird hereingereicht,
// damit der Cron-Job synchron senden kann (ein Hintergrund-Versand stürbe mit
// dem Prozess) und Tests ein Double einsetzen.
type SendFunc func(db *sql.DB, cfg *appconfig.Config, userIDs []int, category, title, body, url string, opts ...notify.Option)

// Announcement ist eine Ergebnis- oder Platzierungs-Meldung samt den Daten,
// die Push, Event-Log und Modal brauchen.
type Announcement struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"` // "result" | "placement"
	Team    string `json:"team"`
	TeamIDs []int  `json:"-"`
	GameID  int    `json:"-"`
	// URL ist das Sprungziel für die eigene Mannschaft (Termin-Detail); ClubURL
	// das für alle übrigen (Staffel): den Termin sehen nur Kader, Eltern und
	// Spielbetrieb (auth.UserCanSeeGame), die Staffel der ganze Verein.
	URL         string `json:"url"`
	ClubURL     string `json:"-"`
	Date        string `json:"date,omitempty"`
	Time        string `json:"time,omitempty"`
	Opponent    string `json:"opponent,omitempty"`
	IsHome      bool   `json:"isHome"`
	GoalsFor    *int   `json:"goalsFor,omitempty"`
	GoalsAgnst  *int   `json:"goalsAgainst,omitempty"`
	HTFor       *int   `json:"htFor,omitempty"`
	HTAgainst   *int   `json:"htAgainst,omitempty"`
	Place       int    `json:"place,omitempty"`
	StaffelName string `json:"staffel,omitempty"`
	PointsPlus  *int   `json:"pointsPlus,omitempty"`
	PointsMinus *int   `json:"pointsMinus,omitempty"`
	Created     string `json:"createdAt"`
}

// Outcome liefert "win" | "draw" | "loss" aus Sicht der eigenen Mannschaft.
func (a Announcement) Outcome() string {
	if a.GoalsFor == nil || a.GoalsAgnst == nil {
		return ""
	}
	switch {
	case *a.GoalsFor > *a.GoalsAgnst:
		return "win"
	case *a.GoalsFor < *a.GoalsAgnst:
		return "loss"
	}
	return "draw"
}

var outcomeWord = map[string]string{"win": "Sieg", "draw": "Unentschieden", "loss": "Niederlage"}

var placeWord = map[int]string{1: "Meister", 2: "Vizemeister", 3: "Platz 3"}

// Title und Body sind die Texte für Push und Event-Log.
func (a Announcement) Title() string {
	if a.Kind == "placement" {
		if w, ok := placeWord[a.Place]; ok {
			return w + "! " + a.Team
		}
		// ab Platz 4 kein Jubel, nur der Stand am Saisonende
		return fmt.Sprintf("Platz %d: %s", a.Place, a.Team)
	}
	return fmt.Sprintf("%s: %s", a.Team, a.score())
}

func (a Announcement) Body() string {
	if a.Kind == "placement" {
		body := "Abschlusstabelle " + a.StaffelName
		if a.PointsPlus != nil && a.PointsMinus != nil {
			body += fmt.Sprintf(" · %d:%d Punkte", *a.PointsPlus, *a.PointsMinus)
		}
		return body
	}
	where := "Auswärts"
	if a.IsHome {
		where = "Heim"
	}
	body := fmt.Sprintf("%s gegen %s (%s)", outcomeWord[a.Outcome()], a.Opponent, where)
	if a.HTFor != nil && a.HTAgainst != nil {
		body += fmt.Sprintf(" · Halbzeit %d:%d", *a.HTFor, *a.HTAgainst)
	}
	return body
}

func (a Announcement) score() string {
	if a.GoalsFor == nil || a.GoalsAgnst == nil {
		return ""
	}
	return fmt.Sprintf("%d:%d", *a.GoalsFor, *a.GoalsAgnst)
}

// LoadAnnouncements lädt Meldungen mit den gegebenen IDs. Endstand und Gegner
// kommen live aus bwhv_games — eine spätere Korrektur zeigt das Modal mit an.
func LoadAnnouncements(ctx context.Context, db *sql.DB, ids []int64) ([]Announcement, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := db.QueryContext(ctx, `
		SELECT ra.id, ra.kind, ra.created_at,
		       COALESCE(ra.game_id, 0), COALESCE(ra.team_id, 0), COALESCE(ra.team_name, ''), COALESCE(ra.place, 0),
		       COALESCE(ra.staffel_id, bg.staffel_id, 0),
		       COALESCE(bg.home_team, ''), COALESCE(bg.guest_team, ''),
		       bg.home_goals, bg.guest_goals, bg.home_goals_ht, bg.guest_goals_ht,
		       COALESCE(bg.date, ''), COALESCE(bg.time, ''), COALESCE(g.is_home, 1)
		  FROM result_announcements ra
		  LEFT JOIN bwhv_games bg ON bg.id = ra.bwhv_game_id
		  LEFT JOIN games g ON g.id = ra.game_id
		 WHERE ra.id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+`)
		 ORDER BY ra.id`, args...)
	if err != nil {
		return nil, err
	}
	type raw struct {
		a                       Announcement
		gameID, teamID, staffel int
		teamName, home, guest   string
		hg, gg, hht, ght        *int
	}
	var list []raw
	for rows.Next() {
		var r raw
		var isHome int
		if err := rows.Scan(&r.a.ID, &r.a.Kind, &r.a.Created, &r.gameID, &r.teamID, &r.teamName, &r.a.Place,
			&r.staffel, &r.home, &r.guest, &r.hg, &r.gg, &r.hht, &r.ght, &r.a.Date, &r.a.Time, &isHome); err != nil {
			rows.Close()
			return nil, err
		}
		r.a.IsHome = isHome == 1
		r.a.Date = dateOnly(r.a.Date)
		list = append(list, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Je Meldung best effort: eine Zeile, deren Staffel oder Tabelle sich nicht
	// lesen lässt, fällt heraus und wird protokolliert, statt den ganzen Lauf
	// (Versand) bzw. jede Modal-Abfrage scheitern zu lassen.
	out := make([]Announcement, 0, len(list))
	for _, r := range list {
		a := r.a
		staffelURL := "/staffeln?staffel=" + strconv.Itoa(r.staffel)
		a.ClubURL = staffelURL
		if a.Kind == "placement" {
			a.TeamIDs = []int{r.teamID}
			a.URL = staffelURL
			if err := placementDetails(ctx, db, &a, r.staffel, r.teamName); err != nil {
				slog.Error("gamestats: Platzierung nicht lesbar", "announcement", a.ID, "error", err)
				continue
			}
		} else {
			a.GameID = r.gameID
			a.URL = "/termine/spiel/" + strconv.Itoa(r.gameID)
			a.TeamIDs = gameTeamIDs(ctx, db, r.gameID)
			if len(a.TeamIDs) > 1 {
				// Zwei eigene Mannschaften in EINEM Termin (Vereinsderby): games.is_home
				// sagt nicht, welche Seite welche ist — die Perspektive wäre geraten.
				slog.Warn("gamestats: Ergebnis mit mehreren eigenen Mannschaften übergangen", "game_id", r.gameID)
				continue
			}
			if a.IsHome {
				a.Opponent, a.GoalsFor, a.GoalsAgnst, a.HTFor, a.HTAgainst = r.guest, r.hg, r.gg, r.hht, r.ght
			} else {
				a.Opponent, a.GoalsFor, a.GoalsAgnst, a.HTFor, a.HTAgainst = r.home, r.gg, r.hg, r.ght, r.hht
			}
		}
		a.Team = teamLongName(ctx, db, a.TeamIDs)
		out = append(out, a)
	}
	return out, nil
}

func gameTeamIDs(ctx context.Context, db *sql.DB, gameID int) []int {
	rows, err := db.QueryContext(ctx, `SELECT team_id FROM game_teams WHERE game_id = ? ORDER BY team_id`, gameID)
	if err != nil {
		slog.Error("gamestats: Mannschaften des Spiels nicht lesbar", "game_id", gameID, "error", err)
		return nil
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// teamLongName ist der Anzeigename (Langform) der ersten Mannschaft —
// teams.name ist ein Identitätsschlüssel und kein Anzeigewert (Gotcha
// „Teamname: Anzeige vs. Identität").
func teamLongName(ctx context.Context, db *sql.DB, teamIDs []int) string {
	if len(teamIDs) == 0 {
		return ""
	}
	var name string
	if err := db.QueryRowContext(ctx,
		`SELECT `+appdb.TeamLongName("t")+` FROM teams t WHERE t.id = ?`, teamIDs[0]).Scan(&name); err != nil {
		return ""
	}
	return name
}

func placementDetails(ctx context.Context, db *sql.DB, a *Announcement, staffelID int, teamName string) error {
	var name string
	if err := db.QueryRowContext(ctx, `SELECT name FROM bwhv_staffeln WHERE id = ?`, staffelID).Scan(&name); err != nil {
		return err
	}
	a.StaffelName = name
	table, err := NewStore(db).StaffelTable(ctx, staffelID)
	if err != nil {
		return err
	}
	for _, r := range table {
		if r.TeamName == teamName {
			pp, pm := r.PointsPlus, r.PointsMinus
			a.PointsPlus, a.PointsMinus = &pp, &pm
			break
		}
	}
	return nil
}

// SendAnnouncements versendet alle noch nicht versandten Meldungen.
//
// Jede Meldung wird vor dem Versand per bedingtem UPDATE beansprucht
// (notified_at IS NULL): Cron-Lauf und manueller Abruf können sich
// überschneiden, und genau einer von beiden versendet. Meldungen älter als
// announceMaxAgeSQL werden ohne Versand abgehakt.
//
// Zielgruppen: „Meine Mannschaft" (notify.TeamAudience, einzeln je Meldung)
// und „Alle Mannschaften" (notify.ClubAudience). Für Letztere werden mehrere
// Ergebnisse eines Laufs je Nutzer zu einer Meldung gebündelt; Platzierungen
// gehen immer einzeln raus. Nie Mail.
func SendAnnouncements(ctx context.Context, db *sql.DB, cfg *appconfig.Config, send SendFunc) (int, error) {
	if _, err := db.ExecContext(ctx, `
		UPDATE result_announcements SET notified_at = CURRENT_TIMESTAMP
		 WHERE notified_at IS NULL AND created_at < datetime('now', ?)`, announceMaxAgeSQL); err != nil {
		return 0, err
	}
	rows, err := db.QueryContext(ctx, `SELECT id FROM result_announcements WHERE notified_at IS NULL ORDER BY id`)
	if err != nil {
		return 0, err
	}
	var candidates []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		candidates = append(candidates, id)
	}
	rows.Close()
	if len(candidates) == 0 {
		return 0, nil
	}

	// Erst laden, dann beanspruchen: scheitert das Laden, bleibt alles offen und
	// der nächste Lauf versucht es erneut, statt die Meldungen still abzuhaken.
	loaded, err := LoadAnnouncements(ctx, db, candidates)
	if err != nil {
		return 0, err
	}
	var anns []Announcement
	for _, a := range loaded {
		res, err := db.ExecContext(ctx,
			`UPDATE result_announcements SET notified_at = CURRENT_TIMESTAMP WHERE id = ? AND notified_at IS NULL`, a.ID)
		if err != nil {
			// Bereits beanspruchte Meldungen trotzdem versenden; diese bleibt offen.
			slog.Error("gamestats: Meldung nicht beanspruchbar", "announcement", a.ID, "error", err)
			continue
		}
		if n, _ := res.RowsAffected(); n == 1 {
			anns = append(anns, a)
		}
	}
	if len(anns) == 0 {
		return 0, nil
	}

	// Platzierungen zuerst: sie sind das größere Ereignis.
	sort.SliceStable(anns, func(i, j int) bool { return anns[i].Kind == "placement" && anns[j].Kind != "placement" })

	// Die Vereins-Zielgruppe einmal je Lauf lesen und je Meldung nur die eigene
	// Mannschaft abziehen, statt alle Konten je Meldung neu zu scannen.
	allClub := notify.ClubAudience(db, nil)
	clubResults := map[int][]Announcement{}
	for _, a := range anns {
		own := notify.TeamAudience(db, a.TeamIDs...)
		send(db, cfg, own, CategoryOwn, a.Title(), a.Body(), a.URL, notify.NoEmail())
		club := without(allClub, own)
		if a.Kind == "placement" {
			send(db, cfg, club, CategoryClub, a.Title(), a.Body(), a.ClubURL, notify.NoEmail())
			continue
		}
		for _, uid := range club {
			clubResults[uid] = append(clubResults[uid], a)
		}
		slog.Info("bwhv: Ergebnis gemeldet", "announcement", a.ID, "game_date", a.Date,
			"minuten_nach_anwurf", minutesSinceKickoff(a))
	}
	sendBundled(db, cfg, send, clubResults)
	return len(anns), nil
}

// sendBundled verschickt die Ergebnisse fremder Mannschaften: ein Ergebnis
// einzeln, mehrere als eine Sammelmeldung. Nutzer mit derselben Menge an
// Ergebnissen teilen sich einen Aufruf.
func sendBundled(db *sql.DB, cfg *appconfig.Config, send SendFunc, perUser map[int][]Announcement) {
	groups := map[string][]int{}
	content := map[string][]Announcement{}
	for uid, list := range perUser {
		ids := make([]string, len(list))
		for i, a := range list {
			ids[i] = strconv.FormatInt(a.ID, 10)
		}
		key := strings.Join(ids, ",")
		groups[key] = append(groups[key], uid)
		content[key] = list
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		users := groups[k]
		sort.Ints(users)
		list := content[k]
		if len(list) == 1 {
			a := list[0]
			send(db, cfg, users, CategoryClub, a.Title(), a.Body(), a.ClubURL, notify.NoEmail())
			continue
		}
		lines := make([]string, len(list))
		for i, a := range list {
			lines[i] = fmt.Sprintf("%s – %s %s", a.Team, a.Opponent, a.score())
		}
		send(db, cfg, users, CategoryClub, fmt.Sprintf("%d neue Ergebnisse", len(list)),
			strings.Join(lines, " · "), "/", notify.NoEmail())
	}
}

func without(ids, drop []int) []int {
	skip := make(map[int]bool, len(drop))
	for _, id := range drop {
		skip[id] = true
	}
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if !skip[id] {
			out = append(out, id)
		}
	}
	return out
}

// minutesSinceKickoff misst, wie lange der Endstand nach dem Anwurf kam —
// Grundlage für die Prüfung, ob die Schnittstelle Endstände vor dem
// Spielbericht liefert (design.md D3).
func minutesSinceKickoff(a Announcement) int {
	if a.Date == "" || a.Time == "" {
		return -1
	}
	return int(clock().Sub(timez.ParseDT(a.Date, a.Time, timez.Berlin())).Minutes())
}
