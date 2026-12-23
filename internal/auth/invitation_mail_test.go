package auth_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Betreff und Text der Einladung nennen den konfigurierten Vereinsnamen und
// keinen fest eingebauten (opensource-2-entbranding, instance-branding).
func TestInvitationEmail_UsesConfiguredClubName(t *testing.T) {
	db := testutil.NewDB(t)
	cfg := testutil.TestConfig()
	cfg.ClubName = "SV Musterstadt"
	m, outbox := mailer.NewRecorder("http://localhost", cfg.ClubName)
	h := auth.NewHandler(db, cfg, testutil.TestJWTSecret, m, "http://localhost", hub.NewHub())
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.With(auth.RequireClubPermission(rights.Nutzer, rights.Write)).Post("/api/auth/invite", h.Invite)
	})

	uid := testutil.CreateUser(t, db, "standard")
	res := testutil.Post(t, srv, "/api/auth/invite", testutil.Token(t, uid, "standard", []string{"vorstand"}),
		map[string]string{"email": "neu@test.local", "role": "standard"})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("Invite: erwartet 204, bekam %d", res.StatusCode)
	}

	msgs := outbox.Messages()
	if len(msgs) != 1 {
		t.Fatalf("erwartet 1 Mail, bekam %d", len(msgs))
	}
	got := msgs[0]
	if got.To != "neu@test.local" {
		t.Errorf("Empfänger %q", got.To)
	}
	if !strings.Contains(got.Subject, "SV Musterstadt") || !strings.Contains(got.Body, "SV Musterstadt") {
		t.Errorf("Vereinsname fehlt: Betreff %q, Text %q", got.Subject, got.Body)
	}
	if strings.Contains(strings.ToLower(got.Subject+got.Body), "beispielverein") {
		t.Errorf("fest eingebauter Vereinsname in der Einladung: %q / %q", got.Subject, got.Body)
	}
	if !strings.Contains(got.Body, "http://localhost/register?token=") {
		t.Errorf("Registrierungslink fehlt: %q", got.Body)
	}
}
