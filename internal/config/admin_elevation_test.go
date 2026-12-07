package config

import (
	"testing"
	"time"
)

func TestAdminElevation(t *testing.T) {
	cases := map[string]time.Duration{
		"":       12 * time.Hour,
		"kaputt": 12 * time.Hour,
		"8h":     8 * time.Hour,
		"90m":    90 * time.Minute,
		"1m":     15 * time.Minute,
		"24h":    12 * time.Hour,
	}
	for in, want := range cases {
		if got := adminElevation(in); got != want {
			t.Errorf("adminElevation(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestLoad_AdminElevationAusEnv(t *testing.T) {
	t.Setenv("JWT_SECRET", "ein-ausreichend-langes-test-secret-0123456789")
	t.Setenv("LOG_FORMAT", "text")
	t.Setenv("ADMIN_ELEVATION", "2h")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AdminElevation != 2*time.Hour {
		t.Fatalf("AdminElevation = %v, want 2h", cfg.AdminElevation)
	}
}
