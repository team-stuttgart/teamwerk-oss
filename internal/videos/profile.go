package videos

import (
	"encoding/json"
	"net/http"
	"strings"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
)

// Codec-Namen, wie ffprobe sie für den Video-Stream meldet (`codec_name`).
const (
	codecH264 = "h264"
	codecHEVC = "hevc"
)

// EncodingProfile beschreibt, in welchem Format das Desktop-Tool encodiert
// (TeamWERK-VideoEncoder, Repository teamwerk-oss-videoencoder). Der SERVER entscheidet — das Tool fragt es per
// GET /api/videos/encoding-profile ab —, damit ein Wechsel (z. B. zurück auf
// H.264, weil ein Gerät HEVC nicht abspielt) reine Konfiguration ist
// (VIDEO_ENCODE_PROFILE) und kein neues Tool-Release braucht.
//
// Das Profil legt nur fest, was NEU encodiert wird. Der Worker nimmt beide
// Codecs an und packt jeweils passend um (siehe packagingFor), deshalb bricht
// ein Wechsel weder Bestandsvideos noch einen schon laufenden Upload.
type EncodingProfile struct {
	Name        string `json:"profile"`
	Codec       string `json:"codec"` // codecH264 | codecHEVC
	Height      int    `json:"height"`
	CRF         int    `json:"crf"`
	Preset      string `json:"preset"`
	MaxrateKbps int    `json:"maxrate_kbps"`
	BufsizeKbps int    `json:"bufsize_kbps"`
}

// Bandwidth ist der BANDWIDTH-Wert im master.m3u8 (bit/s): die Obergrenze des
// Encoders, grob geschätzt wie bisher.
func (p EncodingProfile) Bandwidth() int { return p.MaxrateKbps * 1000 }

var (
	profileH264x720 = EncodingProfile{
		Name: appconfig.VideoProfileH264x720, Codec: codecH264, Height: 720,
		CRF: 26, Preset: "medium", MaxrateKbps: 2800, BufsizeKbps: 5600,
	}
	// x265 erreicht bei CRF 28 etwa die Qualität von x264 bei CRF 23 und liegt
	// damit knapp über der bisherigen 720p-Stufe; 1080p kostet dennoch nur etwa
	// 1,1–1,4× des 720p-H.264-Platzbedarfs. `fast` statt `medium`: x265 medium
	// braucht auf einem Laptop für ein Vollspiel Stunden.
	profileH265x1080 = EncodingProfile{
		Name: appconfig.VideoProfileH265x1080, Codec: codecHEVC, Height: 1080,
		CRF: 28, Preset: "fast", MaxrateKbps: 5000, BufsizeKbps: 10000,
	}
	encodingProfiles = []EncodingProfile{profileH264x720, profileH265x1080}
)

// encodingProfileByName liefert das Profil zu einem VIDEO_ENCODE_PROFILE-Wert.
// Ein unbekannter Name (config.Load lehnt ihn ab, Tests bauen Configs von Hand)
// fällt auf H.264/720p — das Format, das überall abspielbar ist.
func encodingProfileByName(name string) EncodingProfile {
	for _, p := range encodingProfiles {
		if p.Name == name {
			return p
		}
	}
	return profileH264x720
}

// EncodingProfile liefert das aktive Encodier-Profil.
// GET /api/videos/encoding-profile (Authenticated-Tier: das Tool fragt es nach
// dem Login ab; es ist keine Berechtigung, nur eine Server-Einstellung).
func (h *Handler) EncodingProfile(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(encodingProfileByName(h.cfg.VideoEncodeProfile))
}

// encoderUAPrefix kennzeichnet das Desktop-Tool seit der Version, die das
// Encodier-Profil beim Server abfragt (User-Agent „TeamWERK-Video-Encoder/<Version>“).
// Frühere Versionen schickten den Go-Standard-User-Agent.
const encoderUAPrefix = "TeamWERK-Video-Encoder/"

// outdatedEncoderTitle ist zugleich der Dedupe-Schlüssel im Event-Log.
const outdatedEncoderTitle = "Neue Version des Video-Encoders"

// hintOutdatedEncoder weist Filmende auf die neue Tool-Version hin, wenn ein
// älteres Tool hochlädt, obwohl der Server ein anderes Format wünscht. Das alte
// Tool kann selbst nichts anzeigen (es kennt das Profil nicht) — der Server ist
// die einzige Stelle, die es merkt: ein Upload ohne Tool-User-Agent kommt von
// einer Version vor dem Profil. Nur bei HEVC-Profil, denn nur dann entgeht dem
// Nutzer etwas; mit `h264-720p` liefern alte und neue Tools dasselbe.
// Höchstens einmal je Nutzer innerhalb des Dedupe-Fensters, damit mehrere
// Uploads hintereinander nicht mehrfach melden. Der Upload selbst bleibt
// unberührt: der Server akzeptiert beide Formate.
func (h *Handler) hintOutdatedEncoder(r *http.Request, userID int) {
	if encodingProfileByName(h.cfg.VideoEncodeProfile).Codec != codecHEVC ||
		strings.HasPrefix(r.UserAgent(), encoderUAPrefix) {
		return
	}
	var n int
	if err := h.db.QueryRow(
		`SELECT COUNT(*) FROM user_events WHERE user_id = ? AND title = ? AND created_at > datetime('now', '-7 days')`,
		userID, outdatedEncoderTitle).Scan(&n); err != nil || n > 0 {
		return
	}
	notify.SendAsync(h.db, h.cfg, []int{userID}, "sonstiges", outdatedEncoderTitle,
		"Dein Video wurde noch als H.264/720p hochgeladen. Die neue Version des Tools encodiert H.265/1080p. "+
			"Download unter „Video hochladen“.", "/videos")
}
