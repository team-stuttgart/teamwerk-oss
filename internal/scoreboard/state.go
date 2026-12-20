package scoreboard

import (
	"context"
	"database/sql"
	"time"

	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
)

// Ereignisarten. Stand = nicht zurückgenommene goal + seven_m_goal.
const (
	kindGoal      = "goal"
	kindSevenGoal = "seven_m_goal"
	kindSevenMiss = "seven_m_miss"
	kindYellow    = "yellow"
	kindTwoMin    = "two_min"
	kindRed       = "red"
	kindBlue      = "blue"
	kindTimeout   = "timeout"
	sideHome      = "home"
	sideAway      = "away"
)

var validKinds = map[string]bool{
	kindGoal: true, kindSevenGoal: true, kindSevenMiss: true, kindYellow: true,
	kindTwoMin: true, kindRed: true, kindBlue: true, kindTimeout: true,
}

type periodOut struct {
	ID       int    `json:"id"`
	Position int    `json:"position"`
	Name     string `json:"name"`
	Minutes  *int   `json:"minutes"`
	Home     int    `json:"home"`
	Away     int    `json:"away"`
}

type eventOut struct {
	ID        int    `json:"id"`
	Seq       int    `json:"seq"`
	PeriodID  int    `json:"period_id"`
	ClockSec  int    `json:"clock_sec"`
	Side      string `json:"side"`
	Kind      string `json:"kind"`
	Undone    bool   `json:"undone"`
	CreatedAt string `json:"created_at"`
}

type sideStats struct {
	Goals         int `json:"goals"`
	SevenMGoals   int `json:"seven_m_goals"`
	SevenMMisses  int `json:"seven_m_misses"`
	Yellow        int `json:"yellow"`
	TwoMin        int `json:"two_min"`
	Red           int `json:"red"`
	Blue          int `json:"blue"`
	Timeouts      int `json:"timeouts"`
	Score         int `json:"score"`
	SevenMAttempt int `json:"seven_m_attempts"`
}

type operatorOut struct {
	UserID int    `json:"user_id"`
	Name   string `json:"name"`
	Mine   bool   `json:"mine"`
	Active bool   `json:"active"`
}

// state ist die Antwort aller Lese- und Schreibrouten.
type state struct {
	Exists          bool         `json:"exists"`
	Closed          bool         `json:"closed"`
	CanOperate      bool         `json:"can_operate"`
	CanTakeOver     bool         `json:"can_take_over"`
	GameID          int          `json:"game_id"`
	HomeName        string       `json:"home_name"`
	AwayName        string       `json:"away_name"`
	Periods         []periodOut  `json:"periods"`
	CurrentPeriodID *int         `json:"current_period_id"`
	ClockSec        int          `json:"clock_sec"`
	ClockRunning    bool         `json:"clock_running"`
	ClockStartedAt  *string      `json:"clock_started_at"`
	ServerTime      string       `json:"server_time"`
	Home            sideStats    `json:"home"`
	Away            sideStats    `json:"away"`
	Events          []eventOut   `json:"events"`
	Operator        *operatorOut `json:"operator"`
}

// defaultNames: Heim/Gast aus dem Termin (eigene Mannschaft und Gegner).
func (h *Handler) defaultNames(ctx context.Context, g *gameInfo) (home, away string) {
	var own sql.NullString
	h.db.QueryRowContext(ctx,
		`SELECT `+appdb.TeamLongName("t")+`
		 FROM game_teams gt JOIN teams t ON t.id = gt.team_id
		 WHERE gt.game_id = ? ORDER BY t.id LIMIT 1`, g.ID).Scan(&own) // lidar:ignore nilaway:nil-panic -- bei ok=true aus gate sind g und claims gesetzt
	ownName := own.String
	if ownName == "" {
		ownName = "Heim"
	}
	opp := g.Opponent
	if opp == "" {
		opp = "Gast"
	}
	if g.IsHome {
		return ownName, opp
	}
	return opp, ownName
}

// buildState liest den Zustand der Tafel. Ohne Tafel liefert es exists=false
// mit den Namen aus dem Termin, damit die Oberfläche das Einrichten vorbelegen kann.
func (h *Handler) buildState(ctx context.Context, g *gameInfo, userID int, canOp bool) (*state, error) {
	now := h.now().UTC()
	st := &state{
		// lidar:ignore nilaway:nil-panic -- bei ok=true aus gate sind g und claims gesetzt
		GameID: g.ID, CanOperate: canOp, Closed: closedAt(g.Date, now),
		ServerTime: now.Format(time.RFC3339), Periods: []periodOut{}, Events: []eventOut{},
	}
	var current sql.NullInt64
	var started, seen sql.NullString
	var opUser sql.NullInt64
	var opName sql.NullString // ohne Namen bleibt es leer: die E-Mail-Adresse geht nie an Mitleser
	err := h.db.QueryRowContext(ctx, `
		SELECT s.home_name, s.away_name, s.current_period_id, s.clock_sec, s.clock_started_at,
		       s.operator_user_id, s.operator_seen_at,
		       NULLIF(TRIM(u.first_name || ' ' || u.last_name), '')
		FROM game_scoreboards s LEFT JOIN users u ON u.id = s.operator_user_id
		WHERE s.game_id = ?`, g.ID).
		Scan(&st.HomeName, &st.AwayName, &current, &st.ClockSec, &started, &opUser, &seen, &opName)
	if err == sql.ErrNoRows {
		st.HomeName, st.AwayName = h.defaultNames(ctx, g)
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	st.Exists = true
	if current.Valid {
		v := int(current.Int64)
		st.CurrentPeriodID = &v
	}
	if t, ok := parseDBTime(started); ok {
		st.ClockRunning = true
		s := t.Format(time.RFC3339)
		st.ClockStartedAt = &s
	}
	if opUser.Valid {
		name := opName.String
		if name == "" {
			name = "Zeitnehmer"
		}
		op := &operatorOut{UserID: int(opUser.Int64), Name: name, Mine: int(opUser.Int64) == userID}
		if t, ok := parseDBTime(seen); ok && now.Sub(t) < operatorTTL {
			op.Active = true
		}
		st.Operator = op
		st.CanTakeOver = canOp && !st.Closed && !op.Mine && op.Active
	}

	prows, err := h.db.QueryContext(ctx,
		`SELECT id, position, name, minutes FROM scoreboard_periods WHERE game_id = ? ORDER BY position`, g.ID)
	if err != nil {
		return nil, err
	}
	defer prows.Close()
	idx := map[int]int{}
	for prows.Next() {
		var p periodOut
		var mins sql.NullInt64
		if err := prows.Scan(&p.ID, &p.Position, &p.Name, &mins); err != nil {
			return nil, err
		}
		if mins.Valid {
			v := int(mins.Int64)
			p.Minutes = &v
		}
		idx[p.ID] = len(st.Periods)
		st.Periods = append(st.Periods, p)
	}
	if err := prows.Err(); err != nil {
		return nil, err
	}

	erows, err := h.db.QueryContext(ctx, `
		SELECT id, seq, period_id, clock_sec, side, kind, undone, created_at
		FROM scoreboard_events WHERE game_id = ? ORDER BY seq`, g.ID)
	if err != nil {
		return nil, err
	}
	defer erows.Close()
	for erows.Next() {
		var e eventOut
		var undone int
		if err := erows.Scan(&e.ID, &e.Seq, &e.PeriodID, &e.ClockSec, &e.Side, &e.Kind, &undone, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.Undone = undone == 1
		st.Events = append(st.Events, e)
		if e.Undone {
			continue
		}
		side := &st.Home
		if e.Side == sideAway {
			side = &st.Away
		}
		switch e.Kind {
		case kindGoal:
			side.Goals++
			side.Score++
		case kindSevenGoal:
			side.SevenMGoals++
			side.SevenMAttempt++
			side.Score++
		case kindSevenMiss:
			side.SevenMMisses++
			side.SevenMAttempt++
		case kindYellow:
			side.Yellow++
		case kindTwoMin:
			side.TwoMin++
		case kindRed:
			side.Red++
		case kindBlue:
			side.Blue++
		case kindTimeout:
			side.Timeouts++
		}
		if i, ok := idx[e.PeriodID]; ok && (e.Kind == kindGoal || e.Kind == kindSevenGoal) {
			if e.Side == sideAway {
				st.Periods[i].Away++
			} else {
				st.Periods[i].Home++
			}
		}
	}
	return st, erows.Err()
}
