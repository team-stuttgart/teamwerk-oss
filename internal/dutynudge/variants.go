package dutynudge

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

// Fenster der Varianten in Tagen ab heute (Vereinszeit).
const (
	inviteFrom    = 3
	inviteTo      = 6
	countdownFrom = 2
	countdownTo   = 3
	teamGoalDays  = 21
	// teamGoalMin: ab diesem Anteil vergebener Dienste trägt der Fortschritt
	// („schon 41 von 48“); darunter wäre die Zahl eher entmutigend.
	teamGoalMin = 0.5
	// feedMaxSlots: so viele freie Dienste zeigt eine Karte höchstens.
	feedMaxSlots = 3
)

// openSlot ist ein freier, für Eltern offener Dienst mit Team-Bezug.
type openSlot struct {
	ID             int     `json:"id"`
	GameID         int     `json:"-"`
	Date           string  `json:"date"`
	Time           string  `json:"time"`
	Type           string  `json:"type"`
	Hours          float64 `json:"hours"`
	HasInstruction bool    `json:"has_instruction"`
	EventName      string  `json:"event_name"`
	EventType      string  `json:"event_type"`
	Free           int     `json:"free"`
	Teams          []int   `json:"-"`
}

func (s openSlot) home() bool { return s.GameID > 0 && s.EventType == "heim" }

func (s openSlot) inTeams(teams []int) bool {
	return slices.ContainsFunc(s.Teams, func(t int) bool { return slices.Contains(teams, t) })
}

// openSlotsSQL: freie Plätze, Zielgruppe leer oder mit Eltern, Team-Bezug über
// duty_slots.team_id oder game_teams; Trainingsspiele zählen wie in der
// Dienst-Bilanz nicht. ? = Saison, von, bis.
const openSlotsSQL = `
	SELECT ds.id, COALESCE(ds.game_id, 0), substr(ds.event_date, 1, 10), COALESCE(ds.event_time, ''),
	       dt.name, ds.hours_value, dt.instruction_md <> '', ds.event_name,
	       COALESCE(g.event_type, 'generisch'), ds.slots_total - ds.slots_filled,
	       COALESCE(ds.team_id, 0)
	FROM duty_slots ds
	JOIN duty_types dt ON dt.id = ds.duty_type_id
	LEFT JOIN games g ON g.id = ds.game_id
	WHERE ds.season_id = ? AND substr(ds.event_date, 1, 10) BETWEEN ? AND ?
	  AND ds.slots_filled < ds.slots_total
	  AND (g.id IS NULL OR g.is_training = 0)
	  AND (ds.team_id IS NOT NULL OR ds.game_id IS NOT NULL)
	  AND (
		COALESCE(NULLIF(ds.audiences, ''), NULLIF(dt.audiences, '')) IS NULL
		OR COALESCE(NULLIF(ds.audiences, ''), NULLIF(dt.audiences, '')) = '[]'
		OR EXISTS (SELECT 1 FROM json_each(COALESCE(NULLIF(ds.audiences, ''), dt.audiences)) WHERE value = 'eltern')
	  )
	ORDER BY substr(ds.event_date, 1, 10), COALESCE(ds.event_time, ''), ds.id`

// loadOpenSlots lädt die freien Dienste eines Zeitraums samt Teams.
func loadOpenSlots(ctx context.Context, db *sql.DB, seasonID int, from, to string) ([]openSlot, error) {
	rows, err := db.QueryContext(ctx, openSlotsSQL, seasonID, from, to)
	if err != nil {
		return nil, fmt.Errorf("dutynudge open slots: %w", err)
	}
	defer rows.Close()
	var out []openSlot
	var gameIDs []int
	for rows.Next() {
		var s openSlot
		var teamID int
		if err := rows.Scan(&s.ID, &s.GameID, &s.Date, &s.Time, &s.Type, &s.Hours, &s.HasInstruction,
			&s.EventName, &s.EventType, &s.Free, &teamID); err != nil {
			return nil, fmt.Errorf("dutynudge open slots scan: %w", err)
		}
		if teamID > 0 {
			s.Teams = []int{teamID}
		} else {
			gameIDs = append(gameIDs, s.GameID)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(gameIDs) == 0 {
		return out, nil
	}
	gameTeams, err := loadGameTeams(ctx, db, seasonID, from, to)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Teams == nil {
			out[i].Teams = gameTeams[out[i].GameID]
		}
	}
	return out, nil
}

func loadGameTeams(ctx context.Context, db *sql.DB, seasonID int, from, to string) (map[int][]int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT gt.game_id, gt.team_id FROM game_teams gt
		JOIN games g ON g.id = gt.game_id
		WHERE g.season_id = ? AND substr(g.date, 1, 10) BETWEEN ? AND ?
		ORDER BY gt.game_id, gt.team_id`, seasonID, from, to)
	if err != nil {
		return nil, fmt.Errorf("dutynudge game teams: %w", err)
	}
	defer rows.Close()
	out := map[int][]int{}
	for rows.Next() {
		var g, t int
		if err := rows.Scan(&g, &t); err != nil {
			return nil, err
		}
		out[g] = append(out[g], t)
	}
	return out, rows.Err()
}

// progress ist der Stand vergebener Dienst-Plätze.
type progress struct {
	Filled int `json:"filled"`
	Total  int `json:"total"`
}

func (p progress) ratio() float64 {
	if p.Total == 0 {
		return 0
	}
	return float64(p.Filled) / float64(p.Total)
}

// teamProgress: vergebene und gesamte Plätze je Team in der Saison (ohne
// Trainingsspiele), Team-Bezug wie openSlotsSQL.
func teamProgress(ctx context.Context, db *sql.DB, seasonID int) (map[int]progress, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT st.team_id, SUM(ds.slots_total), SUM(MIN(ds.slots_filled, ds.slots_total))
		FROM duty_slots ds
		JOIN (
			SELECT id AS slot_id, team_id FROM duty_slots WHERE season_id = ? AND team_id IS NOT NULL
			UNION
			SELECT s.id, gt.team_id FROM duty_slots s JOIN game_teams gt ON gt.game_id = s.game_id
			WHERE s.season_id = ? AND s.team_id IS NULL
		) st ON st.slot_id = ds.id
		LEFT JOIN games g ON g.id = ds.game_id
		WHERE g.id IS NULL OR g.is_training = 0
		GROUP BY st.team_id`, seasonID, seasonID)
	if err != nil {
		return nil, fmt.Errorf("dutynudge team progress: %w", err)
	}
	defer rows.Close()
	out := map[int]progress{}
	for rows.Next() {
		var t int
		var p progress
		if err := rows.Scan(&t, &p.Total, &p.Filled); err != nil {
			return nil, err
		}
		out[t] = p
	}
	return out, rows.Err()
}

// dayProgress: vergebene und gesamte Plätze aller Heimspiel-Dienste eines Tages.
func dayProgress(ctx context.Context, db *sql.DB, seasonID int, day string) (progress, error) {
	var p progress
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(ds.slots_total), 0), COALESCE(SUM(MIN(ds.slots_filled, ds.slots_total)), 0)
		FROM duty_slots ds JOIN games g ON g.id = ds.game_id
		WHERE ds.season_id = ? AND substr(ds.event_date, 1, 10) = ?
		  AND g.event_type = 'heim' AND g.is_training = 0`, seasonID, day).Scan(&p.Total, &p.Filled)
	return p, err
}

// plan ist die gewählte Einladung eines Kontos vor dem Speichern.
type plan struct {
	Kind     string
	TeamID   int
	GameID   int
	SlotID   int
	Day      string
	DedupKey string
	// Für den Push-Text.
	Slot     openSlot
	Progress progress
}

// runData sind die einmal je Lauf geladenen Daten.
type runData struct {
	today    time.Time
	slots    []openSlot
	progress map[int]progress
	days     map[string]progress
}

func day(t time.Time, offset int) string { return t.AddDate(0, 0, offset).Format("2006-01-02") }

// candidates liefert die anwendbaren Varianten eines Kontos in der Reihenfolge
// von Kinds, eingeschränkt auf die aktivierten.
func (d *runData) candidates(t target, enabled []string) []plan {
	var out []plan
	for _, kind := range Kinds {
		if !slices.Contains(enabled, kind) {
			continue
		}
		var p *plan
		switch kind {
		case KindEinladung:
			p = d.invite(t)
		case KindCountdown:
			p = d.countdown(t)
		case KindTeamziel:
			p = d.teamGoal(t)
		}
		if p != nil {
			out = append(out, *p)
		}
	}
	return out
}

// invite: frühestes Heimspiel eines Teams in 3–6 Tagen mit freiem Dienst;
// gewählt wird der Dienst mit Anleitung, dann der kürzeste, dann der früheste.
func (d *runData) invite(t target) *plan {
	from, to := day(d.today, inviteFrom), day(d.today, inviteTo)
	fits := func(s openSlot) bool {
		return s.home() && s.Date >= from && s.Date <= to && s.inTeams(t.Teams)
	}
	// Nur das früheste Spiel (Slots sind nach Datum und Zeit sortiert).
	first := slices.IndexFunc(d.slots, fits)
	if first < 0 {
		return nil
	}
	var best *openSlot
	for i := range d.slots {
		s := d.slots[i]
		if !fits(s) || s.GameID != d.slots[first].GameID {
			continue
		}
		if best == nil || betterInvite(s, *best) {
			best = &d.slots[i]
		}
	}
	if best == nil {
		return nil
	}
	return &plan{
		Kind: KindEinladung, TeamID: firstShared(best.Teams, t.Teams), GameID: best.GameID, SlotID: best.ID,
		Day: best.Date, DedupKey: fmt.Sprintf("%s:game:%d", KindEinladung, best.GameID), Slot: *best,
	}
}

func betterInvite(a, b openSlot) bool {
	return cmp.Or(
		-cmp.Compare(boolInt(a.HasInstruction), boolInt(b.HasInstruction)),
		cmp.Compare(a.Hours, b.Hours),
		cmp.Compare(a.Time, b.Time),
		cmp.Compare(a.ID, b.ID),
	) < 0
}

// countdown: Spieltag in 2–3 Tagen mit Heimspiel und freiem Dienst eines Teams.
func (d *runData) countdown(t target) *plan {
	from, to := day(d.today, countdownFrom), day(d.today, countdownTo)
	for _, s := range d.slots {
		if !s.home() || s.Date < from || s.Date > to || !s.inTeams(t.Teams) {
			continue
		}
		return &plan{
			Kind: KindCountdown, TeamID: firstShared(s.Teams, t.Teams), Day: s.Date,
			DedupKey: fmt.Sprintf("%s:%s", KindCountdown, s.Date), Slot: s, Progress: d.days[s.Date],
		}
	}
	return nil
}

// teamGoal: das Team mit dem höchsten Anteil vergebener Dienste (≥ 50 %), das
// in den nächsten 21 Tagen einen freien Dienst hat.
func (d *runData) teamGoal(t target) *plan {
	to := day(d.today, teamGoalDays)
	var best *plan
	for _, tid := range t.Teams {
		p := d.progress[tid]
		if p.Total == 0 || p.ratio() < teamGoalMin {
			continue
		}
		idx := slices.IndexFunc(d.slots, func(s openSlot) bool { return s.Date <= to && slices.Contains(s.Teams, tid) })
		if idx < 0 {
			continue
		}
		if best == nil || p.ratio() > best.Progress.ratio() {
			year, week := d.today.ISOWeek()
			best = &plan{
				Kind: KindTeamziel, TeamID: tid, Progress: p, Slot: d.slots[idx],
				DedupKey: fmt.Sprintf("%s:%d:%d-W%02d", KindTeamziel, tid, year, week),
			}
		}
	}
	return best
}

// pick wählt die Variante: gezielt die erste, zufällig gleichverteilt.
// randIntN ist eine Variable, damit Tests den Zufall festlegen.
var randIntN = rand.IntN

func pick(cands []plan, mode string) *plan {
	if len(cands) == 0 {
		return nil
	}
	if mode == ModeRandom {
		return &cands[randIntN(len(cands))]
	}
	return &cands[0]
}

func firstShared(slotTeams, userTeams []int) int {
	for _, t := range userTeams {
		if slices.Contains(slotTeams, t) {
			return t
		}
	}
	return 0
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
