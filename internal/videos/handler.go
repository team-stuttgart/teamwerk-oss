// Package videos verwaltet selbst gehostete Spielvideos: Upload, Transcode,
// HLS-Streaming und Management. Dieses File enthält nur das Handler-Skelett;
// die einzelnen Routen/Worker liegen in den weiteren Files des Pakets.
package videos

import (
	"database/sql"
	"sync"
	"sync/atomic"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
)

// Handler bündelt die Abhängigkeiten der Video-Routen.
type Handler struct {
	db  *sql.DB
	hub *hub.EventHub
	cfg *appconfig.Config

	// remux ist die ffmpeg-Naht für GET /api/videos/{id}/download
	// (video-download-duty-upload); Produktion nutzt realFFmpegRemux, Tests
	// injizieren eine Fake analog zu Worker.transcode.
	remux remuxFunc

	// downloadSlots begrenzt gleichzeitige Download-Remuxe (je ein ffmpeg plus
	// eine volle Temp-Kopie des Videos); downloadReserved hält die geschätzten
	// Bytes der laufenden Remuxe, damit der Disk-Guard sie mitzählt.
	downloadSlots    chan struct{}
	downloadReserved atomic.Int64
	// downloadUsers: User-IDs mit laufendem Download (je Nutzer höchstens einer).
	downloadUsers sync.Map
	// analysisUploads: Video-IDs mit laufendem Analyse-Upload (je Video einer).
	analysisUploads sync.Map
}

// maxConcurrentDownloads: mehr parallele Remuxe vertragen der 1-GB-VPS und
// seine Platte nicht; weitere Anfragen bekommen 503 mit Retry-After.
const maxConcurrentDownloads = 2

// NewHandler verdrahtet DB, Event-Hub und Config zu einem Video-Handler.
func NewHandler(db *sql.DB, h *hub.EventHub, cfg *appconfig.Config) *Handler {
	return &Handler{db: db, hub: h, cfg: cfg, remux: realFFmpegRemux,
		downloadSlots: make(chan struct{}, maxConcurrentDownloads)}
}
