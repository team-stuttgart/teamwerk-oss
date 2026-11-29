package videos

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Codec-String-Ableitung für die HLS-`CODECS`-Attribute im master.m3u8.
//
// Warum überhaupt dynamisch: die Video-Seite wäre bei fixen ffmpeg-Args stabil
// (typisch `avc1.640028` = H.264 High L4.0), aber die Audio-Seite ist es nicht.
// Bei `-c:a copy` reicht ffmpeg den Quell-Codec durch — HE-AAC (`mp4a.40.5`)
// oder LC (`mp4a.40.2`) je nach Aufnahmegerät. Ein hartcodierter String läge
// dann falsch und tvOS zeigt Ton ohne Bild (siehe design.md, video-tv-streaming).
//
// Format: `avc1.PPCCLL,mp4a.40.X` (H.264) bzw. `hvc1.1.6.L<level>.B0,mp4a.40.X`
// (HEVC Main, Main-Tier; Level = general_level_idc = Level × 30, 4.1 → 123).
//   PP = Profile-ID hex (Baseline=42, Main=4D, High=64, High10=6E)
//   CC = Constraint-Byte hex (bei unseren Preset-Ausgaben 00)
//   LL = Level hex (Level × 10 als Dezimal → hex; 3.0=1E, 3.1=1F, 4.0=28, 4.1=29)
//   X  = AAC-Object-Type (LC=2, HE-AAC v1=5, HE-AAC v2=29)

// probeSegmentCodecs ermittelt den CODECS-String durch getrennte ffprobe-Aufrufe
// auf den Video- und den Audio-Stream der gegebenen Datei (TS-Segment bzw. die
// fMP4-Playlist) und setzt sie zu `<video>,mp4a.40.X` zusammen. Ohne Tonspur
// (Aufnahme vor dem Upload stummgeschaltet) bleibt nur `<video>`: RFC 8216
// verlangt im CODECS-Attribut jeden vorhandenen Codec, eine nicht vorhandene
// Audiospur gehört nicht hinein.
func probeSegmentCodecs(ctx context.Context, segmentPath string) (string, error) {
	vCodec, vProfile, vLevel, err := ffprobeVideoProfileLevel(ctx, segmentPath)
	if err != nil {
		return "", fmt.Errorf("video probe: %w", err)
	}
	aProfile, hasAudio, err := ffprobeAudioProfile(ctx, segmentPath)
	if err != nil {
		return "", fmt.Errorf("audio probe: %w", err)
	}
	return buildCodecsString(vCodec, vProfile, vLevel, aProfile, hasAudio)
}

// buildCodecsString setzt den CODECS-String aus den Probe-Ergebnissen zusammen.
func buildCodecsString(vCodec, vProfile string, vLevel int, aProfile string, hasAudio bool) (string, error) {
	var video string
	var err error
	switch vCodec {
	case codecHEVC:
		video, err = hevcCodecString(vProfile, vLevel)
	default:
		video, err = h264CodecString(vProfile, vLevel)
	}
	if err != nil {
		return "", err
	}
	if !hasAudio {
		return video, nil
	}
	audio, err := aacCodecString(aProfile)
	if err != nil {
		return "", err
	}
	return video + "," + audio, nil
}

// ffprobeVideoProfileLevel ruft ffprobe für den ersten Video-Stream und liefert
// (codec_name, profile, level) — z.B. ("h264", "High", 40) für H.264 High @ L4.0
// bzw. ("hevc", "Main", 123) für HEVC Main @ L4.1.
func ffprobeVideoProfileLevel(ctx context.Context, path string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=codec_name,profile,level",
		"-of", "default=noprint_wrappers=1:nokey=0",
		path)
	out, err := cmd.Output()
	if err != nil {
		return "", "", 0, err
	}
	profile, level, err := parseVideoProfileLevel(string(out))
	if err != nil {
		return "", "", 0, err
	}
	return parseVideoCodecName(string(out)), profile, level, nil
}

// parseVideoCodecName liest `codec_name=` aus der ffprobe-Ausgabe. Fehlt es
// (ältere Ausgaben), gilt H.264 — der Zustand vor dem HEVC-Profil.
func parseVideoCodecName(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && k == "codec_name" {
			return strings.ToLower(strings.TrimSpace(v))
		}
	}
	return codecH264
}

// parseVideoProfileLevel liest (profile, level_x10) aus der ffprobe-Ausgabe.
// ffprobe gibt bei MPEG-TS-Segmenten den Stream-Eintrag mitunter doppelt aus
// (z.B. "profile=High 10\nlevel=31\nprofile=High 10\nlevel=31"); die letzte
// gültige Zeile pro Schlüssel gewinnt — bei identischen Duplikaten unkritisch.
func parseVideoProfileLevel(out string) (string, int, error) {
	var profile string
	var level int
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch k {
		case "profile":
			profile = strings.TrimSpace(v)
		case "level":
			n, convErr := strconv.Atoi(strings.TrimSpace(v))
			if convErr == nil {
				level = n
			}
		}
	}
	if profile == "" || level == 0 {
		return "", 0, fmt.Errorf("ffprobe returned incomplete video info: %q", out)
	}
	return profile, level, nil
}

// ffprobeAudioProfile ruft ffprobe für den ersten Audio-Stream und liefert das
// Profil ("LC", "HE-AAC", "HE-AACv2") und ob es überhaupt eine Audiospur gibt.
func ffprobeAudioProfile(ctx context.Context, path string) (string, bool, error) {
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-select_streams", "a:0",
		"-show_entries", "stream=codec_name,profile",
		"-of", "default=noprint_wrappers=1:nokey=0",
		path)
	out, err := cmd.Output()
	if err != nil {
		return "", false, err
	}
	return parseAudioProfile(string(out))
}

// parseAudioProfile liest Codec und AAC-Profil aus der ffprobe-Ausgabe
// (`codec_name=aac\nprofile=LC`). Ohne jede `codec_name`-Zeile hat die Datei
// keine Audiospur: kein Fehler, hasAudio=false — das Desktop-Tool mappt die
// Tonspur optional (`-map 0:a:0?`), stumm hochgeladene Aufnahmen sind gültig.
// Eine Audiospur ohne Profil bleibt ein Fehler. ffprobe gibt bei MPEG-TS-
// Segmenten den Stream-Eintrag mitunter doppelt aus (z.B. "LC" zweimal) —
// sonst scheiterte aacCodecString an "LC\nLC"; die erste nicht-leere
// Profil-Zeile gewinnt.
func parseAudioProfile(out string) (string, bool, error) {
	hasAudio := false
	profile := ""
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "codec_name":
			if v != "" {
				hasAudio = true
			}
		case "profile":
			if profile == "" && v != "" {
				profile = v
			}
		}
	}
	if !hasAudio {
		return "", false, nil
	}
	if profile == "" {
		return "", true, fmt.Errorf("ffprobe returned empty audio profile")
	}
	return profile, true, nil
}

// h264CodecString baut den `avc1.PPCCLL`-Substring aus ffprobe-Profil und
// -Level. Level ist die ffprobe-Konvention „Level × 10" (Level 4.0 → 40).
func h264CodecString(profile string, level int) (string, error) {
	var pp string
	switch strings.ToLower(profile) {
	case "baseline", "constrained baseline":
		pp = "42"
	case "main":
		pp = "4D"
	case "high":
		pp = "64"
	case "high 10":
		pp = "6E"
	default:
		return "", fmt.Errorf("unknown H.264 profile %q", profile)
	}
	// Constraint-Byte 00 — unsere ffmpeg-Args produzieren keine Constraint-Flags,
	// die ein anderes Byte rechtfertigen würden.
	return fmt.Sprintf("avc1.%s00%02X", pp, level), nil
}

// hevcCodecString baut den `hvc1.…`-Substring (ISO/IEC 14496-15 Anhang E) für
// HEVC Main: `hvc1.<profile_idc>.<compat-flags>.<tier><level_idc>.<constraints>`.
// Main = Profil 1, Kompatibilitäts-Flags 0x6 (Bits für Main und Main 10, in der
// Schreibweise bit-umgekehrt), Constraint-Byte B0 (progressive, frame-only) —
// derselbe String, den ffmpeg/Apple-Tools für 8-bit-Main-Material schreiben.
// ffprobe liefert level direkt als general_level_idc (4.1 → 123). Der Tier ist
// immer „L“ (Main-Tier): das Tool encodiert ohne high-tier. Main 10 lehnen wir
// ab — die Eingangsprüfung lässt nur yuv420p (8-bit) durch.
func hevcCodecString(profile string, level int) (string, error) {
	if !strings.EqualFold(profile, "main") {
		return "", fmt.Errorf("unknown HEVC profile %q", profile)
	}
	return fmt.Sprintf("hvc1.1.6.L%d.B0", level), nil
}

// aacCodecString bildet den `mp4a.40.X`-Substring aus dem ffprobe-Audio-Profil.
func aacCodecString(profile string) (string, error) {
	switch strings.ToUpper(profile) {
	case "LC":
		return "mp4a.40.2", nil
	case "HE-AAC":
		return "mp4a.40.5", nil
	case "HE-AACV2":
		return "mp4a.40.29", nil
	default:
		return "", fmt.Errorf("unknown AAC profile %q", profile)
	}
}
