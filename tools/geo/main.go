// geo resolves a German address to coordinates and prints Apple Maps / Google
// Maps navigation links that use those coordinates instead of the address.
//
// Apple Maps falls back to a same-named street in a neighbouring town when it
// does not know a house number (e.g. "Lindenstr. 7, 54321 Musterbach" ends
// up in Drittbach). Links with coordinates bypass Apple's geocoder entirely.
//
// usage:
//
//	geo [-open] "Stadion Bachtal, Lindenstr. 7, 54321 Musterbach" ...
//	geo < addresses.txt          one address per line
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	openApple := flag.Bool("open", false, "open the Apple Maps link of the (last) result")
	compare := flag.Bool("compare", false, "compare Nominatim-only approaches (TeamWERK) against geo's target")
	hallen := flag.String("hallen", "", "hall export (hallenliste.csv) to resolve in batch")
	outPath := flag.String("out", "hallen-koordinaten.csv", "output CSV for -hallen (appends, resumes)")
	district := flag.String("bezirk", "", "only halls whose district contains this text")
	limit := flag.Int("limit", 0, "-hallen: process at most n halls")
	fresh := flag.Bool("neu", false, "-hallen: start over (keeps the previous -out file as .bak) instead of resuming")
	review := flag.String("pruefen", "", "list rows marked pruefen=ja in a -hallen result CSV")
	helper := flag.String("apple-helper", defaultHelper(), "path to the apple_geocode binary")
	flag.Parse()

	if *review != "" {
		if err := PrintReview(os.Stdout, *review); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *hallen != "" {
		r := Resolver{Apple: AppleHelper{Path: *helper}, GoogleKey: os.Getenv("GOOGLE_MAPS_API_KEY"), centers: map[string][2]float64{}}
		if err := RunHalls(r, *hallen, *outPath, *district, *limit, *fresh); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	addrs := flag.Args()
	if len(addrs) == 0 {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			if l := strings.TrimSpace(sc.Text()); l != "" && !strings.HasPrefix(l, "#") {
				addrs = append(addrs, l)
			}
		}
	}
	if len(addrs) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	r := Resolver{
		Apple:     AppleHelper{Path: *helper},
		GoogleKey: os.Getenv("GOOGLE_MAPS_API_KEY"),
		centers:   map[string][2]float64{},
	}
	var last *Result
	stats := compareStats{}
	for i, a := range addrs {
		if i > 0 {
			fmt.Println(strings.Repeat("─", 78))
		}
		res, err := r.Resolve(a)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", a, err)
			continue
		}
		last = res
		if !*compare {
			res.Print(os.Stdout)
			continue
		}
		aps, err := NominatimApproaches(res.Input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", a, err)
			continue
		}
		res.PrintCompare(os.Stdout, aps)
		stats.add(res, aps)
	}
	if *compare {
		stats.print(os.Stdout)
	}
	if *openApple && last != nil && last.Target != nil {
		_ = exec.Command("open", last.Target.AppleLink()).Run()
	}
}

// defaultHelper looks for bin/apple_geocode next to the executable, then in ./bin.
func defaultHelper() string {
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "apple_geocode")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join("bin", "apple_geocode")
}
