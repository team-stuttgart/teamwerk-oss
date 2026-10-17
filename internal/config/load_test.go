package config

import (
	"strings"
	"testing"
)

// TestLoad_VideoStreamSecretFailFast verifies the production fail-fast for the
// HLS stream secret: in production mode (LOG_FORMAT != "text") an empty
// VIDEO_STREAM_SECRET must abort startup, while local mode (LOG_FORMAT=text)
// tolerates it.
func TestLoad_VideoStreamSecretFailFast(t *testing.T) {
	// JWT_SECRET is required by Load regardless; set it for all cases.
	// Muss >= 32 Byte sein (config.Load lehnt kürzere Secrets ab).
	t.Setenv("JWT_SECRET", "test-jwt-secret-at-least-32-bytes-long")

	t.Run("production without stream secret fails", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "test-jwt-secret-at-least-32-bytes-long")
		t.Setenv("LOG_FORMAT", "json")
		t.Setenv("VIDEO_STREAM_SECRET", "")
		if _, err := Load(); err == nil {
			t.Fatal("expected error for missing VIDEO_STREAM_SECRET in production")
		}
	})

	t.Run("production with stream secret succeeds", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "test-jwt-secret-at-least-32-bytes-long")
		t.Setenv("LOG_FORMAT", "json")
		t.Setenv("VIDEO_STREAM_SECRET", "s3cr3t")
		if _, err := Load(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("local mode tolerates missing stream secret", func(t *testing.T) {
		t.Setenv("JWT_SECRET", "test-jwt-secret-at-least-32-bytes-long")
		t.Setenv("LOG_FORMAT", "text")
		t.Setenv("VIDEO_STREAM_SECRET", "")
		if _, err := Load(); err != nil {
			t.Fatalf("local mode should tolerate empty secret, got %v", err)
		}
	})
}

// TestConfig_DefaultBrandingIsNeutral: ohne Branding-Variablen startet TeamWERK
// mit neutraler Identität; kein Default nennt einen realen Verein oder seine
// Domain.
func TestConfig_DefaultBrandingIsNeutral(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-jwt-secret-at-least-32-bytes-long")
	t.Setenv("LOG_FORMAT", "text")
	for _, k := range []string{"BASE_URL", "CLUB_NAME", "CLUB_SHORT", "CLUB_HOMEPAGE_URL",
		"SUPPORT_EMAIL", "SMTP_HOST", "SMTP_FROM", "VAPID_EMAIL", "SOURCE_URL"} {
		t.Setenv(k, "")
	}

	c, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.ClubName != DefaultClubName || c.ClubShort != DefaultClubName {
		t.Errorf("ClubName/ClubShort = %q/%q, erwartet %q", c.ClubName, c.ClubShort, DefaultClubName)
	}
	if c.BaseURL != DefaultBaseURL {
		t.Errorf("BaseURL = %q, erwartet %q", c.BaseURL, DefaultBaseURL)
	}
	if c.VAPIDEmail != DefaultVAPIDMail {
		t.Errorf("VAPIDEmail = %q, erwartet %q", c.VAPIDEmail, DefaultVAPIDMail)
	}
	// AGPL-3.0 §13: ohne Konfiguration verweist die App auf das öffentliche Repo.
	if c.SourceURL != DefaultSourceURL || !strings.HasPrefix(c.SourceURL, "https://") {
		t.Errorf("SourceURL = %q, erwartet %q", c.SourceURL, DefaultSourceURL)
	}
	for name, v := range map[string]string{
		"ClubName": c.ClubName, "ClubHomepageURL": c.ClubHomepageURL, "SupportEmail": c.SupportEmail,
		"BaseURL": c.BaseURL, "SMTP.Host": c.SMTP.Host, "SMTP.From": c.SMTP.From, "VAPIDEmail": c.VAPIDEmail,
	} {
		// Erlaubt sind nur neutrale Platzhalter: localhost und example.org.
		if strings.Contains(v, ".") && !strings.Contains(v, "example.org") && !strings.Contains(v, "localhost") {
			t.Errorf("%s-Default nennt eine reale Domain: %q", name, v)
		}
	}
}

// TestConfig_BrandingOverrideFromEnv: gesetzte Variablen überschreiben den
// Default; ohne VAPID_EMAIL dient die Support-Adresse als Push-Kontakt.
func TestConfig_BrandingOverrideFromEnv(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-jwt-secret-at-least-32-bytes-long")
	t.Setenv("LOG_FORMAT", "text")
	t.Setenv("CLUB_NAME", "SV Musterstadt e. V.")
	t.Setenv("CLUB_SHORT", "SV Musterstadt")
	t.Setenv("CLUB_HOMEPAGE_URL", "https://www.example.org")
	t.Setenv("SUPPORT_EMAIL", "vorstand@example.org")
	t.Setenv("VAPID_EMAIL", "")
	t.Setenv("BASE_URL", "https://teamwerk.example.org")

	c, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.ClubName != "SV Musterstadt e. V." || c.ClubShort != "SV Musterstadt" ||
		c.ClubHomepageURL != "https://www.example.org" || c.SupportEmail != "vorstand@example.org" ||
		c.BaseURL != "https://teamwerk.example.org" {
		t.Errorf("Overrides nicht übernommen: %+v", c)
	}
	if c.VAPIDEmail != "vorstand@example.org" {
		t.Errorf("VAPIDEmail = %q, erwartet die Support-Adresse", c.VAPIDEmail)
	}
}

// TestLoad_JWTSecretMinLength: Load lehnt ein zu kurzes JWT_SECRET ab
// (security-haertung-welle-1, Entscheidung 6) — ein 16-Byte-Secret ist per
// Brute-Force gegen HMAC angreifbar.
func TestLoad_JWTSecretMinLength(t *testing.T) {
	t.Setenv("LOG_FORMAT", "text")
	t.Setenv("JWT_SECRET", "0123456789abcdef") // 16 Byte

	if _, err := Load(); err == nil {
		t.Fatal("expected error for JWT_SECRET shorter than 32 bytes")
	}
}

// TestLoad_JWTSecretRejectsExampleValue: der unveränderte Platzhalter aus
// .env.example darf den Server nicht produktiv machen — er steht im Klartext
// im Repo und ist damit jedem bekannt.
func TestLoad_JWTSecretRejectsExampleValue(t *testing.T) {
	t.Setenv("LOG_FORMAT", "text")
	t.Setenv("JWT_SECRET", "change-me-to-a-random-secret")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for JWT_SECRET equal to the .env.example placeholder")
	}
}

// TestLoad_JWTSecretAccepts48ByteValue: ein per `openssl rand -base64 48`
// erzeugtes Secret (Referenzbefehl aus der Fehlermeldung/.env.example) wird
// akzeptiert.
func TestLoad_JWTSecretAccepts48ByteValue(t *testing.T) {
	t.Setenv("LOG_FORMAT", "text")
	// 48 zufällige Bytes, base64-kodiert (Länge > 32 Byte als String).
	t.Setenv("JWT_SECRET", "kQ8sSTn3z2m9pXqv7Yc4Ld6Rj1Wb0Fh5Ae2Nt8Gy9Uo3Ix6Pk7Vz1Cs4Bm=")

	if _, err := Load(); err != nil {
		t.Fatalf("unexpected error for valid 32+ byte JWT_SECRET: %v", err)
	}
}

// TestLoad_VideoEncodeProfile: das Encodier-Profil ist reine Konfiguration —
// Default H.265/1080p, H.264/720p als Rückfall, alles andere bricht den Start
// ab (ein Tippfehler dürfte sonst still das falsche Format ausrollen).
func TestLoad_VideoEncodeProfile(t *testing.T) {
	base := func(t *testing.T) {
		t.Setenv("JWT_SECRET", "test-jwt-secret-at-least-32-bytes-long")
		t.Setenv("LOG_FORMAT", "text")
	}
	for _, c := range []struct {
		env, want string
		wantErr   bool
	}{
		{"", VideoProfileH265x1080, false},
		{"h265-1080p", VideoProfileH265x1080, false},
		{"h264-720p", VideoProfileH264x720, false},
		{"h265-720p", "", true},
	} {
		t.Run("env="+c.env, func(t *testing.T) {
			base(t)
			t.Setenv("VIDEO_ENCODE_PROFILE", c.env)
			cfg, err := Load()
			if c.wantErr {
				if err == nil {
					t.Fatal("expected error for unknown VIDEO_ENCODE_PROFILE")
				}
				return
			}
			if err != nil || cfg.VideoEncodeProfile != c.want {
				t.Fatalf("profile = %q, err = %v, want %q", cfg.VideoEncodeProfile, err, c.want)
			}
		})
	}
}

// Analytics ist nur mit URL und Site-ID aktiv; der CSP-Ursprung ist Schema+Host.
func TestConfig_AnalyticsOrigin(t *testing.T) {
	cases := []struct {
		url  string
		site int
		want string
	}{
		{"", 0, ""},
		{"https://analytics.example.org/", 0, ""},
		{"https://analytics.example.org/matomo/", 3, "https://analytics.example.org"},
		{"javascript:alert(1)", 3, ""},
		{"analytics.example.org", 3, ""},
	}
	for _, tc := range cases {
		c := Config{AnalyticsURL: tc.url, AnalyticsSiteID: tc.site}
		if got := c.AnalyticsOrigin(); got != tc.want {
			t.Errorf("AnalyticsOrigin(%q, %d) = %q, erwartet %q", tc.url, tc.site, got, tc.want)
		}
	}
}
