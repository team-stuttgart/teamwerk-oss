package gamestats

import (
	"strings"
	"testing"
)

// Namen aus echten Staffeln: links die Tabelle des Verbands, rechts der Spielplan.
var teamNameStaffeln = map[string][2]string{
	"A-RL": {
		"HB Ludwigsburg|HRR Meißenheim/Nonnenweier/Ottenheim|HSG Konstanz|Jugendhandball-Akademie Neuhausen-Ostfildern 2|Rhein-Neckar Löwen 2|SG Pforzheim/Eutingen 2|Saase3 Leutershausen Handball|TSV Heiningen 1892|TSV Rot-Malsch|Team Stuttgart",
		"HB Ludwigsburg|HRR M/N/O|HSG Konstanz|JANO Filder 2|R-N Löwen 2|S3L Handball|SG PF/Eutingen 2|TSV Heiningen|TSV Rot-Malsch|Team Stuttgart",
	},
	"A-BOL": {
		"HC Oppenweiler/Backnang|HC Winnenden|HSC Schmiden/Oeffingen 2004|HSG Bargau/Bettringen|HandballTeam Heckengäu|Hbi Weilimdorf/Feuerbach|SG Remstal|SG Schorndorf 1846|Team Stuttgart 2",
		"HC Winnenden|HCOB Opp/BK|HSC Schm/Oeff|HSG Barg/Bettr|HT Heckengäu|Hbi Weil/Feuer|SG Remstal|SG Schorndorf|Team Stuttgart 2",
	},
	"C-OL": {
		"Bregenz Handball|Frisch Auf Göppingen 2|HSG Winzingen-Wißgoldingen-Donzdorf|JH Söflingen & Lehr|SG Untere Fils|TSG Schnaitheim|TSV 1899 Blaustein|TSV Deizisau|TSV Heiningen 1892|Team Stuttgart",
		"Bregenz Handb.|FA Göppingen 2|HSG WinzWiDonz|JH Söfl & Lehr|SG Untere Fils|TSG Schnaith.|TSV Blaustein|TSV Deizisau|TSV Heiningen|Team Stuttgart",
	},
	"B-RL": {
		"HG Oftersheim/Schwetzingen|HSG Konstanz|HSG Willstätt/Hanauerland|Jugendhandball-Akademie Neuhausen-Ostfildern 2|Rhein-Neckar Löwen 2|Saase3 Leutershausen Handball|TSB Schwäbisch Gmünd|TSV Alemannia Freiburg-Zähringen|TSV Deizisau|Team Stuttgart",
		"HG Ofter/Schw|HSG Konstanz|JANO Filder 2|R-N Löwen 2|S3L Handball|TSB Schw.Gmünd|TSV Deizisau|TSV Frbg-Zäh.|Team Stuttgart|Willst/Hanau",
	},
	"C-OL-2": {
		"HC Wernau|HC Winnenden|HSG Bargau/Bettringen|HSG Cannstatt/Münster/Max-Eyth-See|HSG Winzingen-Wißgoldingen-Donzdorf|Handball Team Staufen|SG Heidenheim-Steinheim|SG Untere Fils|Team Stuttgart|VfL Waiblingen Handball",
		"HC Wernau|HC Winnenden|HSG Barg/Bettr|HSG Ca-Mü-Max|HSG WinzWiDonz|HT Staufen|JSG HDH-Stein|SG Untere Fils|Team Stuttgart|VfL Waiblingen",
	},
	"B-OL-3": {
		"HSG Fridingen/Mühlheim|HSG Rietheim-Weilheim|Handball Stuttgart Waldau|SG H2Ku Herrenberg|SG Weinstadt|Spvgg Mössingen|TV Spaichingen|Team Stuttgart 2|TuS Steißlingen|VfL Pfullingen",
		"H2Ku Herrenb.|HS Waldau|HSG Frid/Mühl|HSG Riet-Weil|SG Weinstadt|Spvgg Mössing.|TV Spaichingen|Team Stuttgart 2|TuS Steißling.|VfL Pfullingen",
	},
	"D-BOL": {
		"HC Winnenden|HSC Schmiden/Oeffingen 2004|HSG Bargau/Bettringen|SG Weinstadt|TSB Schwäbisch Gmünd|TSV Alfdorf/Lorch/Waldhausen|TV Bittenfeld 1898|Team Stuttgart",
		"HC Winnenden|HSC Schm/Oeff|HSG Barg/Bettr|SG Weinstadt|TSB Schw.Gmünd|TSV ALLOWA|TV Bittenfeld|Team Stuttgart",
	},
	"B-BOL-1": {
		"HSG Cannstatt/Münster/Max-Eyth-See|HandballTeam Heckengäu|SV Fellbach|SV Hohenacker-Neustadt|TSF Ditzingen|TV Aldingen|Team Stuttgart",
		"HSG Ca-Mü-Max|HT Heckengäu|SV Fellbach|SV Hohen-Neu|TSF Ditzingen|TV Aldingen|Team Stuttgart",
	},
	"C-BOL": {
		"HSC Schmiden/Oeffingen 2004|HSG Bargau/Bettringen|HandballTeam Heckengäu|SG Remstal|SG Weinstadt|SV Leonberg/Eltingen|TV Bittenfeld 1898 2|Team Stuttgart 2",
		"HSC Schm/Oeff|HSG Barg/Bettr|HT Heckengäu|SG Remstal|SG Weinstadt|SV Leonb/Elt|TV Bittenfeld 2|Team Stuttgart 2",
	},
}

// Paare, die ein Mensch sofort erkennt, die Wörter aber kaum teilen.
var teamNameErwartet = map[string]string{
	"HRR Meißenheim/Nonnenweier/Ottenheim":           "HRR M/N/O",
	"Jugendhandball-Akademie Neuhausen-Ostfildern 2": "JANO Filder 2",
	"Saase3 Leutershausen Handball":                  "S3L Handball",
	"HC Oppenweiler/Backnang":                        "HCOB Opp/BK",
	"TSV Alfdorf/Lorch/Waldhausen":                   "TSV ALLOWA",
	"Frisch Auf Göppingen 2":                         "FA Göppingen 2",
	"HandballTeam Heckengäu":                         "HT Heckengäu",
	"TV Bittenfeld 1898 2":                           "TV Bittenfeld 2",
	"TV Bittenfeld 1898":                             "TV Bittenfeld",
	"HSG Cannstatt/Münster/Max-Eyth-See":             "HSG Ca-Mü-Max",
	"HSG Winzingen-Wißgoldingen-Donzdorf":            "HSG WinzWiDonz",
	"Handball Stuttgart Waldau":                      "HS Waldau",
	"TSV Alemannia Freiburg-Zähringen":               "TSV Frbg-Zäh.",
	"SG H2Ku Herrenberg":                             "H2Ku Herrenb.",
}

func TestResolveTeams_EchteStaffeln(t *testing.T) {
	for name, st := range teamNameStaffeln {
		table, games := strings.Split(st[0], "|"), strings.Split(st[1], "|")
		got := ResolveTeams(table, games)
		used := map[string]string{}
		for _, n := range table {
			c, ok := got[n]
			if !ok {
				t.Errorf("%s: %q ohne Zuordnung", name, n)
				continue
			}
			if prev, dup := used[c]; dup {
				t.Errorf("%s: %q und %q auf dieselbe Mannschaft %q", name, prev, n, c)
			}
			used[c] = n
			if want, ok := teamNameErwartet[n]; ok && c != want {
				t.Errorf("%s: %q → %q, erwartet %q", name, n, c, want)
			}
		}
	}
}

func TestResolveTeams_NummerTrenntMannschaften(t *testing.T) {
	got := ResolveTeams([]string{"Team Stuttgart 2"}, []string{"Team Stuttgart", "Team Stuttgart 2"})
	if got["Team Stuttgart 2"] != "Team Stuttgart 2" {
		t.Fatalf("got %v", got)
	}
	got = ResolveTeams([]string{"Team Stuttgart"}, []string{"Team Stuttgart 2"})
	if _, ok := got["Team Stuttgart"]; ok {
		t.Fatalf("Mannschaft 1 darf nicht auf Mannschaft 2 fallen: %v", got)
	}
}

func TestResolveTeams_UnbekannterNameOhneTreffer(t *testing.T) {
	got := ResolveTeams([]string{"Völlig Anderer Verein"}, []string{"HSG Konstanz", "Team Stuttgart"})
	if len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}
