package audit

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// List beantwortet GET /api/admin/audit-log (nur System-Rolle admin, im
// Admin-Tier des Routers): Einträge absteigend nach Zeit, gefiltert und
// paginiert als {items, total}. Datumsfilter gelten in Berliner Zeit.
func (l *Log) List(w http.ResponseWriter, r *http.Request) {
	f, ok := parseFilter(r)
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	if !l.Enabled() {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": []Entry{}, "total": 0})
		return
	}
	// Die Einsicht ist selbst ein Eintrag; vorher schreiben, damit die Liste
	// konsistent mit dem Protokoll ist, das sie zeigt.
	l.Flush()
	items, total, err := l.Query(r.Context(), f)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	l.fillNames(r, items)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func parseFilter(r *http.Request) (Filter, bool) {
	q := r.URL.Query()
	var f Filter
	f.Limit, f.Offset = httpx.Paging(r, 50, 200)
	if v := q.Get("user_id"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return f, false
		}
		f.UserID = n
	}
	if v := q.Get("method"); v != "" {
		switch v {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			f.Method = v
		default:
			return f, false
		}
	}
	if v := q.Get("status"); v != "" {
		switch v {
		case "2xx", "3xx", "4xx", "5xx":
			base := int(v[0]-'0') * 100
			f.StatusMin, f.StatusMax = base, base+99
		default:
			return f, false
		}
	}
	f.RouteSubstr = strings.TrimSpace(q.Get("route"))
	f.RequestID = strings.TrimSpace(q.Get("request_id"))
	if v := q.Get("from"); v != "" {
		d, err := time.ParseInLocation("2006-01-02", v, timez.Berlin())
		if err != nil {
			return f, false
		}
		f.From = d.UTC().Format(tsLayout)
	}
	if v := q.Get("to"); v != "" {
		d, err := time.ParseInLocation("2006-01-02", v, timez.Berlin())
		if err != nil {
			return f, false
		}
		f.Before = d.AddDate(0, 0, 1).UTC().Format(tsLayout)
	}
	return f, true
}

// fillNames lädt die Anzeigenamen der vorkommenden Nutzer aus der Haupt-DB
// nach (andere Datei, kein JOIN). Gelöschte Nutzer bleiben ohne Namen.
func (l *Log) fillNames(r *http.Request, items []Entry) {
	if l.mainDB == nil || len(items) == 0 {
		return
	}
	ids := map[int]bool{}
	for _, e := range items {
		if e.UserID != nil {
			ids[*e.UserID] = true
		}
		if e.ImpersonatedBy != nil {
			ids[*e.ImpersonatedBy] = true
		}
	}
	if len(ids) == 0 {
		return
	}
	args := make([]any, 0, len(ids))
	marks := make([]string, 0, len(ids))
	for id := range ids {
		args = append(args, id)
		marks = append(marks, "?")
	}
	rows, err := l.mainDB.QueryContext(r.Context(),
		`SELECT id, TRIM(first_name || ' ' || last_name) FROM users WHERE id IN (`+strings.Join(marks, ",")+`)`, args...)
	if err != nil {
		return
	}
	defer rows.Close()
	names := map[int]string{}
	for rows.Next() {
		var id int
		var name string
		if rows.Scan(&id, &name) == nil {
			names[id] = name
		}
	}
	for i := range items {
		if items[i].UserID != nil {
			items[i].UserName = names[*items[i].UserID]
		}
		if items[i].ImpersonatedBy != nil {
			items[i].ImpersonatorName = names[*items[i].ImpersonatedBy]
		}
	}
}
