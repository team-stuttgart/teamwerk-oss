package videos

import "testing"

func TestH264CodecString(t *testing.T) {
	cases := []struct {
		name    string
		profile string
		level   int
		want    string
		wantErr bool
	}{
		{"BaselineL30", "Baseline", 30, "avc1.42001E", false},
		{"ConstrainedBaselineL31", "Constrained Baseline", 31, "avc1.42001F", false},
		{"MainL40", "Main", 40, "avc1.4D0028", false},
		{"HighL40", "High", 40, "avc1.640028", false},
		{"HighL41", "High", 41, "avc1.640029", false},
		{"High10L40", "High 10", 40, "avc1.6E0028", false},
		{"UnknownProfile", "Fantasy", 40, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := h264CodecString(tc.profile, tc.level)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("h264CodecString(%q, %d) = %q, want %q", tc.profile, tc.level, got, tc.want)
			}
		})
	}
}

func TestParseAudioProfile(t *testing.T) {
	cases := []struct {
		name      string
		out       string
		want      string
		wantAudio bool
		wantErr   bool
	}{
		{"einfach", "codec_name=aac\nprofile=LC\n", "LC", true, false},
		// Regression: ffprobe gibt bei MPEG-TS-Segmenten den Stream doppelt aus.
		// Vor dem Fix scheiterte der komplette Transcode an "unknown AAC profile \"LC\\nLC\"".
		{"doppelte Zeile", "codec_name=aac\nprofile=LC\ncodec_name=aac\nprofile=LC\n", "LC", true, false},
		{"HE-AAC doppelt", "codec_name=aac\nprofile=HE-AAC\ncodec_name=aac\nprofile=HE-AAC", "HE-AAC", true, false},
		{"mit Leerraum", "  codec_name=aac \n  profile=LC  \n", "LC", true, false},
		// Regression: am iPhone vor dem Upload entfernte Tonspur. ffprobe liefert
		// für -select_streams a:0 nichts; der Upload scheiterte mit
		// „ffprobe returned empty audio profile“.
		{"keine Tonspur", "", "", false, false},
		{"keine Tonspur, Leerzeilen", "\n\n", "", false, false},
		{"Tonspur ohne Profil", "codec_name=aac\nprofile=\n", "", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, hasAudio, err := parseAudioProfile(tc.out)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want || hasAudio != tc.wantAudio {
				t.Fatalf("parseAudioProfile(%q) = (%q, %v), want (%q, %v)", tc.out, got, hasAudio, tc.want, tc.wantAudio)
			}
		})
	}
}

func TestBuildCodecsString(t *testing.T) {
	cases := []struct {
		name     string
		vCodec   string
		vProfile string
		vLevel   int
		aProfile string
		hasAudio bool
		want     string
	}{
		{"H.264 mit Ton", codecH264, "High", 40, "LC", true, "avc1.640028,mp4a.40.2"},
		{"H.264 ohne Ton", codecH264, "High", 40, "", false, "avc1.640028"},
		{"HEVC mit Ton", codecHEVC, "Main", 123, "HE-AAC", true, "hvc1.1.6.L123.B0,mp4a.40.5"},
		{"HEVC ohne Ton", codecHEVC, "Main", 123, "", false, "hvc1.1.6.L123.B0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildCodecsString(tc.vCodec, tc.vProfile, tc.vLevel, tc.aProfile, tc.hasAudio)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("buildCodecsString = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseVideoProfileLevel(t *testing.T) {
	cases := []struct {
		name        string
		out         string
		wantProfile string
		wantLevel   int
		wantErr     bool
	}{
		{"einfach", "profile=High\nlevel=40", "High", 40, false},
		// Regression: doppelte ffprobe-Ausgabe bei MPEG-TS-Segmenten.
		{"doppelt", "profile=High 10\nlevel=31\nprofile=High 10\nlevel=31", "High 10", 31, false},
		{"unvollständig", "profile=High", "", 0, true},
		{"kein Level", "profile=High\nlevel=0", "", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, l, err := parseVideoProfileLevel(tc.out)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got profile=%q level=%d", p, l)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if p != tc.wantProfile || l != tc.wantLevel {
				t.Fatalf("parseVideoProfileLevel(%q) = (%q, %d), want (%q, %d)", tc.out, p, l, tc.wantProfile, tc.wantLevel)
			}
		})
	}
}

func TestAACCodecString(t *testing.T) {
	cases := []struct {
		name    string
		profile string
		want    string
		wantErr bool
	}{
		{"LC", "LC", "mp4a.40.2", false},
		{"HEAAC", "HE-AAC", "mp4a.40.5", false},
		{"HEAACv2", "HE-AACv2", "mp4a.40.29", false},
		{"lowercaseLC", "lc", "mp4a.40.2", false},
		{"UnknownProfile", "SomethingElse", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := aacCodecString(tc.profile)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("aacCodecString(%q) = %q, want %q", tc.profile, got, tc.want)
			}
		})
	}
}
