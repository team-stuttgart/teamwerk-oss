// Package prodserver provides a test HTTP server backed by the production
// router (app.BuildRouter). It lives in a subpackage so that packages
// referenced from the production wiring (e.g. internal/files, internal/auth)
// can still import internal/testutil without creating an import cycle.
package prodserver

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/absences"
	"github.com/team-stuttgart/teamwerk-oss/internal/app"
	"github.com/team-stuttgart/teamwerk-oss/internal/attendance"
	"github.com/team-stuttgart/teamwerk-oss/internal/audit"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/beitragslauf"
	"github.com/team-stuttgart/teamwerk-oss/internal/beitragssaetze"
	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	"github.com/team-stuttgart/teamwerk-oss/internal/calendar"
	"github.com/team-stuttgart/teamwerk-oss/internal/carpooling"
	"github.com/team-stuttgart/teamwerk-oss/internal/chat"
	"github.com/team-stuttgart/teamwerk-oss/internal/childprotection"
	"github.com/team-stuttgart/teamwerk-oss/internal/clubfunctions"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/dashboard"
	"github.com/team-stuttgart/teamwerk-oss/internal/development"
	"github.com/team-stuttgart/teamwerk-oss/internal/duties"
	"github.com/team-stuttgart/teamwerk-oss/internal/dutynudge"
	"github.com/team-stuttgart/teamwerk-oss/internal/files"
	"github.com/team-stuttgart/teamwerk-oss/internal/games"
	"github.com/team-stuttgart/teamwerk-oss/internal/gamestats"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/instance"
	"github.com/team-stuttgart/teamwerk-oss/internal/kader"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/matchreports"
	"github.com/team-stuttgart/teamwerk-oss/internal/media"
	"github.com/team-stuttgart/teamwerk-oss/internal/members"
	"github.com/team-stuttgart/teamwerk-oss/internal/notifications"
	"github.com/team-stuttgart/teamwerk-oss/internal/practicegroups"
	"github.com/team-stuttgart/teamwerk-oss/internal/scoreboard"
	"github.com/team-stuttgart/teamwerk-oss/internal/settings"
	"github.com/team-stuttgart/teamwerk-oss/internal/stammvereine"
	"github.com/team-stuttgart/teamwerk-oss/internal/teams"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/trainingdiary"
	"github.com/team-stuttgart/teamwerk-oss/internal/trainings"
	"github.com/team-stuttgart/teamwerk-oss/internal/upload"
	"github.com/team-stuttgart/teamwerk-oss/internal/venues"
	"github.com/team-stuttgart/teamwerk-oss/internal/videos"
)

func buildHandlers(t *testing.T, database *sql.DB) (*app.Handlers, *hub.EventHub) {
	t.Helper()
	cfg := testutil.TestConfig()
	hubInstance := hub.NewHub()
	// Eigener Hub für den Chat: /api/events und /api/chat/events abonnierten
	// sonst dieselbe Nutzer-Map, jedes Chat-Event lief auch durch den
	// Domänen-Stream (und umgekehrt) und füllte dessen Puffer.
	chatHub := hub.NewHub()
	m := mailer.New(appconfig.SMTPConfig{}, "http://localhost", appconfig.DefaultClubName, true)
	// SettingsStore ohne Poll-Loop (Tests stoßen den Poll bei Bedarf selbst an).
	settingsStore := settings.NewStoreForTest(database, 0)
	// t.TempDir() ist immer anlegbar — ein Fehler wäre ein kaputtes Test-Setup.
	// Aktivitätsprotokoll wie in Prod verdrahtet, eigene Datei je Test.
	auditLog := audit.Open(filepath.Join(t.TempDir(), "audit.db"), database, 90)
	t.Cleanup(func() { auditLog.Close(2 * time.Second) })
	diaryHandler, err := trainingdiary.NewHandler(database, hubInstance, t.TempDir())
	if err != nil {
		t.Fatalf("trainingdiary.NewHandler: %v", err)
	}
	dashboardH := dashboard.NewHandler(database)
	dashboardH.SetLiveTicker(cfg.ClubHomepageURL)
	return &app.Handlers{
		Auth:           auth.NewHandler(database, cfg, testutil.TestJWTSecret, m, "http://localhost", hubInstance),
		Config:         appconfig.NewHandler(database, hubInstance),
		Members:        members.NewHandler(database, hubInstance),
		WelcomeEmail:   members.NewWelcomeEmailHandler(database, m, cfg),
		Duties:         duties.NewHandler(database, cfg, hubInstance),
		Dashboard:      dashboardH,
		Games:          games.NewHandler(database, cfg, hubInstance),
		Kader:          kader.NewHandler(database, hubInstance),
		PracticeGroups: practicegroups.NewHandler(database, hubInstance),
		Upload:         upload.NewHandler(database, t.TempDir(), testutil.TestJWTSecret, hubInstance),
		Files:          files.NewHandler(database, t.TempDir(), testutil.TestJWTSecret).WithHub(hubInstance),
		Carpool:        carpooling.NewHandler(database, cfg, hubInstance),
		Chat:           chat.NewHandler(database, chatHub, cfg),
		Notif:          notifications.NewHandler(database, cfg),
		Training:       trainings.NewHandler(database, cfg, hubInstance),
		Absences:       absences.NewHandler(database, hubInstance),
		Attendance:     attendance.NewHandler(database, hubInstance),
		TrainingDiary:  diaryHandler,
		Teams:          teams.NewHandler(database, hubInstance),
		Venues:         venues.NewHandler(database, hubInstance),
		Beitragssaetze: beitragssaetze.NewHandler(database, hubInstance),
		Beitragslauf:   beitragslauf.NewHandler(database, hubInstance, t.TempDir()),
		Calendar:       calendar.NewHandler(database),
		Videos:         videos.NewHandler(database, hubInstance, cfg),
		MatchReports:   matchreports.NewHandler(database, hubInstance, cfg),
		Scoreboard:     scoreboard.NewHandler(database, hubInstance),
		// Unerreichbare Basis statt des echten BWHV-Hosts: die Matrix prüft nur Auth-Tiers,
		// und ein Netzabruf machte sie langsam (26 s für einen Katalog-Aufruf) und netzabhängig.
		GameStats: gamestats.NewHandler(database, hubInstance, bwhv.NewClientWithBase("http://127.0.0.1:1"),
			gamestats.NewReportStore(cfg.BwhvReportDir), cfg.BwhvOrgID).WithAnnouncer(gamestats.Announcer(database, cfg)),
		// Media fehlte hier bis zur Objekt-Matrix: GET /api/media/{id} lief mit
		// nil-Receiver in einen Panic (500) statt in das Objekt-Gate des Handlers.
		Media:           media.NewHandler(database, t.TempDir()),
		Settings:        settings.NewHandler(database, settingsStore, hubInstance),
		Instance:        instance.NewHandler(database, hubInstance, cfg),
		SettingsStore:   settingsStore,
		Stammvereine:    stammvereine.NewHandler(database, hubInstance),
		ClubFunctions:   clubfunctions.NewHandler(database, hubInstance),
		ChildProtection: childprotection.NewHandler(database, hubInstance),
		Development:     development.NewHandler(database, hubInstance),
		DutyNudge:       dutynudge.NewHandler(database, hubInstance),
		Hub:             hub.NewHandler(hubInstance, "test", auth.UserIDFromCtx),
		JWTSecret:       testutil.TestJWTSecret,
		Database:        database,
		BaseURL:         "",
		Audit:           auditLog,
	}, hubInstance
}

// BuildRouter returns the full production HTTP handler for use in tests that
// need direct access to the chi router (e.g. chi.Walk for drift checks).
func BuildRouter(t *testing.T, database *sql.DB) http.Handler {
	t.Helper()
	handlers, _ := buildHandlers(t, database)
	return app.BuildRouter(handlers, nil)
}

// New starts a test HTTP server backed by the same router definition used
// in production (app.BuildRouter). All routes, middleware groups, and
// authorization checks are wired exactly as in main.go.
//
// The server is closed automatically when the test ends.
func New(t *testing.T, database *sql.DB) *httptest.Server {
	t.Helper()
	srv, _ := NewWithHub(t, database)
	return srv
}

// NewWithHub is like New but also returns the EventHub wired into the server,
// so tests can subscribe and assert that mutation routes broadcast as required
// by the SSE hard-rule.
func NewWithHub(t *testing.T, database *sql.DB) (*httptest.Server, *hub.EventHub) {
	t.Helper()
	handlers, hubInstance := buildHandlers(t, database)
	srv := httptest.NewServer(app.BuildRouter(handlers, nil))
	t.Cleanup(srv.Close)
	return srv, hubInstance
}

// NewWithAuthRateLimit is like New but enables the IP-based auth rate limiter
// (httprate) with the given per-minute limit, so tests can assert throttling of
// the unauthenticated auth routes.
func NewWithAuthRateLimit(t *testing.T, database *sql.DB, perMin int) *httptest.Server {
	t.Helper()
	handlers, _ := buildHandlers(t, database)
	handlers.AuthRateLimitPerMin = perMin
	srv := httptest.NewServer(app.BuildRouter(handlers, nil))
	t.Cleanup(srv.Close)
	return srv
}
