package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

// Hall is one row of the handball hall export (hallenliste.csv).
type Hall struct {
	Number, Name, Country, Postcode, City, Street, District string
}

var reHallNumber = regexp.MustCompile(`^-?\d+$`)

// ReadHalls reads either hall list format:
//
//   - BWHV list "Hallenliste Gesamt BWHV" (UTF-8, ",", preamble, header
//     "Name,Nummer,Straße,PLZ,Ort,…") — the file TeamWERK imports its venues
//     from, so streets match TeamWERK exactly.
//   - Full handball export hallenliste.csv (ISO-8859-1, ";", header "#Nummer;…").
func ReadHalls(r io.Reader) ([]Hall, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	if bytes.Contains(data, []byte("#Nummer;")) {
		return readHallExport(bytes.NewReader(data))
	}
	return readBWHVList(bytes.NewReader(data))
}

func readBWHVList(r io.Reader) ([]Hall, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	header := false
	var halls []Hall
	for {
		f, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if !header {
			header = len(f) > 0 && strings.TrimPrefix(strings.TrimSpace(f[0]), "\uFEFF") == "Name"
			continue
		}
		if len(f) < 5 || !reHallNumber.MatchString(strings.TrimSpace(f[1])) {
			continue
		}
		halls = append(halls, Hall{Number: strings.TrimSpace(f[1]), Name: f[0], Country: "D",
			Street: f[2], Postcode: f[3], City: f[4], District: "Baden-Württembergischer Handball-Verband"})
	}
	if !header {
		return nil, fmt.Errorf("Kopfzeile \"Name,Nummer,…\" nicht gefunden")
	}
	return halls, nil
}

// readHallExport parses the full export. Remark fields contain unquoted ";"
// and line breaks, so a record is recognised by its leading hall number and
// only the first columns (Nummer … Strasse) plus the district are trusted.
func readHallExport(r io.Reader) ([]Hall, error) {
	sc := bufio.NewScanner(charmap.ISO8859_1.NewDecoder().Reader(r))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var halls []Hall
	for sc.Scan() {
		f := strings.Split(strings.TrimRight(sc.Text(), "\r"), ";")
		if len(f) < 7 || !reHallNumber.MatchString(f[0]) || strings.HasPrefix(f[0], "-") {
			continue // header, continuation of a broken remark, or test hall
		}
		h := Hall{Number: f[0], Name: f[2], Country: f[3], Postcode: f[4], City: f[5], Street: f[6]}
		if len(f) > 9 {
			h.District = f[9]
		}
		halls = append(halls, h)
	}
	return halls, sc.Err()
}

func (h Hall) Address() Address {
	a := Address{Name: strings.TrimSpace(h.Name), Postcode: strings.TrimSpace(h.Postcode), City: strings.TrimSpace(h.City)}
	street := strings.TrimSpace(h.Street)
	if m := reStreetNumber.FindStringSubmatch(street); m != nil {
		a.Street, a.Number = m[1], strings.ReplaceAll(m[2], " ", "")
	} else {
		a.Street = street
	}
	return a
}

var hallColumns = []string{"nummer", "name", "plz", "ort", "strasse", "lat", "lon", "quelle", "genauigkeit",
	"streuung_m", "apple_adresse_abstand_m", "pruefen", "grund"}

// RunHalls resolves every hall and appends one CSV row per hall to outPath.
// Halls already present in outPath are skipped, so an interrupted run resumes
// (see loadDone). fresh=true starts over: an existing outPath is kept as
// <outPath>.<zeit>.bak and a new file is written.
func RunHalls(r Resolver, inPath, outPath, district string, limit int, fresh bool) error {
	in, err := os.Open(inPath)
	if err != nil {
		return err
	}
	halls, err := ReadHalls(in)
	in.Close()
	if err != nil {
		return err
	}

	if fresh {
		if _, err := os.Stat(outPath); err == nil {
			bak := outPath + "." + time.Now().Format("20060102-150405") + ".bak"
			if err := os.Rename(outPath, bak); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "Neustart: bisherige Ergebnisse gesichert als %s\n", bak)
		}
	}
	done, err := loadDone(outPath)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(outPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	w := csv.NewWriter(out)
	if len(done) == 0 {
		if info, err := out.Stat(); err == nil && info.Size() == 0 {
			w.Write(hallColumns)
		}
	}

	var todo []Hall
	for _, h := range halls {
		if h.Country == "D" && !done[h.Number] && strings.Contains(h.District, district) {
			todo = append(todo, h)
		}
	}
	if limit > 0 && len(todo) > limit {
		todo = todo[:limit]
	}
	fmt.Fprintf(os.Stderr, "%d Hallen gelesen, %d erledigt, %d offen\n", len(halls), len(done), len(todo))
	if len(done) > 0 {
		fmt.Fprintf(os.Stderr, "Setze fort in %s (von vorn: -neu bzw. NEU=1)\n", outPath)
	}

	start := time.Now()
	for i, h := range todo {
		res, err := resolveWithRetry(r, h.Address())
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s %s: %v\n", h.Number, h.Name, err)
			continue
		}
		w.Write(hallRow(h, res))
		w.Flush()
		if (i+1)%25 == 0 {
			el := time.Since(start)
			fmt.Fprintf(os.Stderr, "%d/%d · noch ca. %s\n", i+1, len(todo),
				(el / time.Duration(i+1) * time.Duration(len(todo)-i-1)).Round(time.Minute))
		}
	}
	return w.Error()
}

// loadDone liest die Hallennummern, die in outPath schon fertig stehen.
//
// Fortsetzen soll nie still von vorn beginnen oder die Datei beschädigen:
//   - nur vollständige Zeilen zählen; eine beim Abbruch abgeschnittene letzte
//     Zeile (ohne Zeilenende oder mit falscher Spaltenzahl) wird entfernt,
//   - Zeilen mit vorübergehendem Fehler („Apple-Fehler“) werden entfernt und
//     beim nächsten Lauf neu ermittelt.
//
// Wird etwas entfernt, schreibt loadDone die Datei ohne diese Zeilen neu
// (über eine temporäre Datei, damit ein Abbruch hier nichts verliert).
func loadDone(outPath string) (map[string]bool, error) {
	done := map[string]bool{}
	data, err := os.ReadFile(outPath)
	if os.IsNotExist(err) {
		return done, nil
	}
	if err != nil {
		return nil, err
	}
	var kept []string
	changed := false
	lines := strings.SplitAfter(string(data), "\n")
	for i, line := range lines {
		if line == "" {
			continue
		}
		if !strings.HasSuffix(line, "\n") { // letzte Zeile ohne Zeilenende: abgeschnitten
			changed = true
			continue
		}
		if i == 0 && strings.HasPrefix(line, hallColumns[0]+",") {
			kept = append(kept, line)
			continue
		}
		rec, err := csv.NewReader(strings.NewReader(line)).Read()
		if err != nil || len(rec) != len(hallColumns) {
			changed = true
			continue
		}
		if strings.Contains(rec[len(rec)-1], "Apple-Fehler") || done[rec[0]] {
			changed = true
			continue
		}
		done[rec[0]] = true
		kept = append(kept, line)
	}
	if changed {
		tmp := outPath + ".tmp"
		if err := os.WriteFile(tmp, []byte(strings.Join(kept, "")), 0o644); err != nil {
			return nil, err
		}
		if err := os.Rename(tmp, outPath); err != nil {
			return nil, err
		}
		fmt.Fprintf(os.Stderr, "%s bereinigt: %d unvollständige oder neu zu ermittelnde Zeilen entfernt\n",
			outPath, len(lines)-len(kept)-countEmpty(lines))
	}
	return done, nil
}

func countEmpty(lines []string) int {
	n := 0
	for _, l := range lines {
		if l == "" {
			n++
		}
	}
	return n
}

// resolveWithRetry backs off when Apple throttles (network / GEO errors).
func resolveWithRetry(r Resolver, a Address) (*Result, error) {
	var res *Result
	var err error
	for attempt, wait := 0, 30*time.Second; attempt < 4; attempt, wait = attempt+1, wait*2 {
		res, err = r.ResolveAddress(a)
		if err == nil && !throttled(res.Errors) {
			return res, nil
		}
		fmt.Fprintf(os.Stderr, "  %s: gedrosselt oder Fehler, warte %s\n", a.Label(), wait)
		time.Sleep(wait)
	}
	if err != nil {
		return nil, err
	}
	return res, nil // keep what we have; row gets flagged for review
}

// throttled meldet, ob ein Apple-Fehler einen neuen Versuch lohnt. „Nichts
// gefunden" gehört nicht dazu: kCLErrorDomain 8 (Adresse ohne Treffer) und
// MKErrorDomain 4 (Suche ohne Treffer, placemarkNotFound). Alles andere von
// Apple – Drosselung (MKErrorDomain 3), Netzwerk, Zeitüberschreitung – schon.
func throttled(errs []string) bool {
	for _, e := range errs {
		if !strings.HasPrefix(e, "Apple") {
			continue
		}
		if strings.Contains(e, "error 8.") || strings.Contains(e, "MKErrorDomain error 4.") {
			continue
		}
		return true
	}
	return false
}

// Schwellen der Prüfmarkierung (Meter).
const (
	confirmRadius = 100 // eine zweite Quelle so nah am Ziel bestätigt es
	appleNaiveMax = 300 // so weit darf Apple Maps mit der Adresse daneben liegen
)

// confirmed: liegt ein anderer Treffer im richtigen Ort (andere Abfrage als das
// Ziel) höchstens confirmRadius vom Ziel entfernt? Ohne weiteren Treffer im
// Ort gibt es nichts, das widerspricht – dann gilt das Ziel ebenfalls.
func confirmed(res *Result, t *Candidate) bool {
	others := 0
	for _, c := range res.Candidates {
		if c.Prec == WrongPlace || c.Source == t.Source {
			continue
		}
		others++
		if distance(c.Place, t.Place) <= confirmRadius {
			return true
		}
	}
	return others == 0
}

func hallRow(h Hall, res *Result) []string {
	row := []string{h.Number, h.Name, h.Postcode, h.City, h.Street}
	t := res.Target
	if t == nil {
		return append(row, "", "", "", "", "", "", "ja", "kein Treffer im Ort")
	}
	// Spread: largest distance from the target to any other in-town hit.
	spread := 0.0
	for _, c := range res.Candidates {
		if c.Prec != WrongPlace {
			spread = max(spread, distance(c.Place, t.Place))
		}
	}
	naive := ""
	if res.AppleNaive != nil {
		naive = fmt.Sprintf("%.0f", distance(res.AppleNaive.Place, t.Place))
	}
	var why []string
	if t.Prec == StreetOnly {
		why = append(why, "nur Straße")
	}
	// Bestätigt ist das Ziel, wenn eine andere Abfrage im richtigen Ort in der
	// Nähe landet. Ein einzelner Ausreißer (Nachbargebäude mit ähnlichem Namen)
	// macht die Halle dann nicht mehr verdächtig; die Streuung bleibt als
	// Information in der Spalte.
	if !confirmed(res, t) {
		why = append(why, "Quellen weichen ab")
	}
	if naive != "" && distance(res.AppleNaive.Place, t.Place) > appleNaiveMax {
		why = append(why, "Apple-Adresse weicht ab")
	}
	if len(res.Errors) > 0 && throttled(res.Errors) {
		why = append(why, "Apple-Fehler")
	}
	check := "nein"
	if len(why) > 0 {
		check = "ja"
	}
	return append(row, fmt.Sprintf("%.6f", t.Place.Lat), fmt.Sprintf("%.6f", t.Place.Lon), t.Source,
		strings.TrimLeft(t.Prec.String(), "✓~✗ "), fmt.Sprintf("%.0f", spread), naive, check, strings.Join(why, ", "))
}

// PrintReview lists the rows of a -hallen result marked pruefen=ja.
func PrintReview(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("%s ist leer", path)
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[h] = i
	}
	var review [][]string
	for _, r := range rows[1:] {
		if r[col["pruefen"]] == "ja" {
			review = append(review, r)
		}
	}
	fmt.Fprintf(w, "%d Hallen, %d zum Prüfen:\n", len(rows)-1, len(review))
	for _, r := range review {
		fmt.Fprintf(w, "  %6s  %-40.40s  %s %-20.20s  %s\n", r[col["nummer"]], r[col["name"]], r[col["plz"]], r[col["ort"]], r[col["grund"]])
	}
	return nil
}
