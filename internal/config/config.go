package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Neutrale Vereinsidentität, wenn die Instanz nichts konfiguriert. An keiner
// Stelle des Defaults darf ein realer Verein oder seine Domain stehen.
const (
	DefaultClubName  = "Beispielverein"
	DefaultBaseURL   = "http://localhost:8080"
	DefaultSMTPHost  = "localhost"
	DefaultMailFrom  = "TeamWERK <teamwerk@example.org>"
	DefaultVAPIDMail = "teamwerk@example.org"
	// DefaultSourceURL ist das öffentliche Repository von TeamWERK.
	DefaultSourceURL = "https://github.com/team-stuttgart/teamwerk-oss"
)

type Config struct {
	// ClubName ist der Anzeigename des Vereins (CLUB_NAME), z. B. in Mails,
	// auf der Login-Seite und im Tab-Titel. ClubShort (CLUB_SHORT) ist die
	// Kurzform für enge Stellen (SEPA-Verwendungszweck, App-Name); leer ⇒
	// ClubName. ClubHomepageURL (CLUB_HOMEPAGE_URL) ist optional.
	ClubName        string
	ClubShort       string
	ClubHomepageURL string
	// SourceURL (SOURCE_URL) ist der Ort des Quellcodes dieser Instanz, den die
	// App verlinkt (AGPL-3.0 §13). Wer TeamWERK verändert betreibt, setzt hier
	// sein eigenes Repository.
	SourceURL string
	// InstanceAssetsDir (INSTANCE_ASSETS_DIR) enthält optionale Ersatzdateien
	// für Logo, Icons und theme.css (Markenfarben); leer = eingebaute Defaults.
	InstanceAssetsDir string
	// SupportEmail (SUPPORT_EMAIL) ist die Kontaktadresse für Rückfragen von
	// Mitgliedern und Abruf-Partnern (BWHV-User-Agent). Optional.
	SupportEmail string

	Port      string
	DBPath    string
	JWTSecret string
	BaseURL   string
	UploadDir string
	FilesDir  string
	// FilesUserQuotaMB: Kontingent für Dokumente je hochladender Person in MB
	// (FILES_USER_QUOTA_MB, Default 2048, 0 = ohne Grenze).
	FilesUserQuotaMB int
	MediaDir         string
	BeitragslaufDir  string
	// TrainingDiaryDir hält die Nachweis-Dateien des Trainingstagebuchs.
	// Bewusst getrennt von MediaDir: /api/media/{id} liefert an jeden
	// Eingeloggten aus, Trainingsnachweise brauchen eine Prüfung pro Objekt.
	TrainingDiaryDir string

	// VideoEncoderDir hält die Binaries des Video-Encoder-Tools (Assets des
	// neuesten Releases), ausgeliefert über GET /api/videos/encoder-downloads.
	// Nicht backup-relevant: jede Version ist aus dem GitHub-Release
	// reproduzierbar.
	VideoEncoderDir string

	// VideoAnalysisDir hält die SpielWERK-Analysen als <video_id>.zip (Change
	// spielwerk-analyse). Gesichert wie die Videos (`make backup-videos`), nicht
	// im täglichen Backup: über eine Saison GB-Bereich.
	VideoAnalysisDir string

	// SpielwerkDir hält die SpielWERK-App (Assets des neuesten Releases),
	// ausgeliefert über GET /api/spielwerk/downloads. Nicht backup-relevant.
	SpielwerkDir string

	// ListenHost begrenzt die Schnittstelle, an die der Server bindet (z. B.
	// 127.0.0.1); leer = alle Schnittstellen.
	ListenHost string
	// TrustedProxies: Komma-getrennte CIDRs/IPs, deren X-Real-IP der Server
	// übernimmt (leer = Loopback, passend zu nginx auf demselben Host).
	TrustedProxies string

	// AuditDBPath ist die eigene SQLite-Datei des Aktivitätsprotokolls
	// (internal/audit). Getrennt von DBPath, damit sie weder ins Backup noch in
	// den Beta-Spiegel gelangt; auf dem Server absolut setzen.
	AuditDBPath string
	// AuditRetentionDays: Speicherdauer der Protokolleinträge (< 1 → 90).
	AuditRetentionDays int

	// BwhvReportDir hält die abgerufenen Spielbericht-PDFs des BWHV.
	// Backup-relevant: ~116 MB je Saison, kumulativ über Jahre.
	BwhvReportDir string
	// BwhvOrgID ist die Handball4All-Organisation des Verbands (BWHV: 216);
	// 0 (Default) schaltet den Verbandsabruf ab.
	// Konfigurierbar, damit eine Instanz eines anderen Landesverbands nicht am
	// verdrahteten Wert scheitert.
	BwhvOrgID       int
	SMTP            SMTPConfig
	VAPIDPublicKey  string
	VAPIDPrivateKey string
	VAPIDEmail      string
	MailerDisabled  bool
	// MetricsToken schützt GET /api/metrics. Leer ⇒ Endpoint deaktiviert (404).
	MetricsToken string
	// LogFormat steuert den slog-Handler: "json" (Default, Prod) oder "text" (lokal).
	LogFormat string
	// AuthRateLimitPerMin: erlaubte Anfragen pro Minute und Client-IP auf die
	// unauthentifizierten Auth-Routen (login/refresh/forgot-password/reset-password).
	// 0 deaktiviert das IP-Rate-Limiting (z.B. in Tests).
	AuthRateLimitPerMin int
	// LoginMaxFailures: aufeinanderfolgende Login-Fehlversuche, ab denen ein Konto
	// gesperrt wird. 0 deaktiviert den Account-Lockout (z.B. in Tests).
	LoginMaxFailures int
	// LoginLockMinutes: Dauer der Konto-Sperre in Minuten nach Überschreiten von
	// LoginMaxFailures.
	LoginLockMinutes int
	// AdminElevation: wie lange eine angenommene Admin-Rolle gilt
	// (ADMIN_ELEVATION, Change admin-rolle-auf-zeit). Default 12h, geklemmt
	// auf MinAdminElevation–MaxAdminElevation.
	AdminElevation time.Duration
	// ForgotPasswordCooldownSec: Mindestabstand in Sekunden zwischen zwei
	// Passwort-Reset-Mails pro Konto (zusätzlich zur IP-Drosselung). 0 deaktiviert
	// die Konto-Drosselung (z.B. in Tests).
	ForgotPasswordCooldownSec int
	// PasswordMinLength: serverseitig erzwungene Mindestlänge für neue Passwörter
	// (Register/Reset/Change). <=0 wird als Default 12 behandelt.
	PasswordMinLength int
	// PasswordHistory: Anzahl zuletzt verwendeter Passwörter (inkl. des
	// aktuellen), die ein neues Passwort nicht wiederholen darf. <1 gilt als 1.
	PasswordHistory int
	// HSTSEnabled steuert den Strict-Transport-Security-Header. Default false —
	// erst nach Live-Zertifikat aktivieren (sonst Aussperrung bei fehlendem TLS).
	HSTSEnabled bool
	// UIVariant schaltet pro Instanz eine Oberflächen-Variante ein (Beta:
	// "eckfahne" oder "matchday"). Leer = klassisches Design (Prod). Der Server schreibt den Wert
	// als data-ui ins <html> von index.html; unbekannte Werte ignoriert
	// app.WithUIVariant mit Warnung.
	UIVariant string

	// ChatE2EE (CHAT_E2EE) steuert die Ende-zu-Ende-Verschlüsselung der Chats:
	// "" = aus, "prepare" = Clients legen nur Schlüssel an, "on" = neue
	// Nachrichten nur noch verschlüsselt. Unbekannte Werte gelten als aus.
	ChatE2EE string
	// VideoStorageDir ist das Wurzelverzeichnis der selbst gehosteten Spielvideos
	// (raw/, processed/, uploads/). Default /storage/videos.
	VideoStorageDir string
	// VideoReservedBytes ist der freizuhaltende Disk-Puffer (DB-Wachstum, Logs,
	// parallele Uploads), gegen den der Pre-Upload-Disk-Guard prüft. Default 1 GiB
	// (passend zum aktuellen VPS mit ~8.7 GB Root; auf größerem Storage gerne
	// hochsetzen, um mehr Sicherheitsmarge gegen parallele Uploads zu haben).
	VideoReservedBytes uint64
	// VideoStreamSecret ist das HMAC-Secret für Stream-Token (getrennt von
	// JWTSecret). Leer ⇒ Streaming-Token-Signierung deaktiviert.
	VideoStreamSecret string
	// VideoEncodeProfile wählt, in welchem Format das Desktop-Tool Videos
	// encodiert (GET /api/videos/encoding-profile): "h265-1080p" (Default) oder
	// "h264-720p" als Kompatibilitäts-Rückfall für Geräte ohne HEVC (ältere
	// Chromecasts, Apple TV HD). Reine Konfiguration — der Worker nimmt beides an.
	VideoEncodeProfile string

	// TYPO3ImportURL ist der Endpoint einer TYPO3-Extension auf der
	// Vereins-Homepage, die Spielberichte entgegennimmt (siehe
	// spielbericht-typo3-publisher). Optional.
	// Leer ⇒ Publisher liefert ErrPublisherNotConfigured statt zu crashen.
	TYPO3ImportURL string
	// TYPO3ImportToken ist der Shared-Secret Bearer-Token für den Endpoint.
	// Muss auf der TYPO3-Seite (additional.php) identisch stehen.
	TYPO3ImportToken string
	// AnalyticsURL ist die Basis-URL einer Matomo-Instanz (ANALYTICS_URL),
	// AnalyticsSiteID die Site-ID dort (ANALYTICS_SITE_ID). Beide leer bzw. 0 ⇒
	// kein Tracking-Skript und kein Fremd-Host in der CSP. Das Frontend liest
	// die Werte zur Laufzeit über GET /api/instance, nicht beim Build.
	AnalyticsURL    string
	AnalyticsSiteID int
	// MatchReportImageDir ist das Verzeichnis für Draft-Bilder von
	// Spielberichten (pro Bericht ein Unterordner). Default
	// ./storage/match-report-images.
	MatchReportImageDir string
}

type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

func Load() (*Config, error) {
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	c := &Config{
		Port:               getEnv("PORT", "8080"),
		ListenHost:         strings.TrimSpace(os.Getenv("LISTEN_HOST")),
		TrustedProxies:     os.Getenv("TRUSTED_PROXIES"),
		DBPath:             getEnv("DB_PATH", "./teamwerk.db"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		BaseURL:            getEnv("BASE_URL", DefaultBaseURL),
		UploadDir:          getEnv("UPLOAD_DIR", "./storage/uploads"),
		FilesDir:           getEnv("FILES_DIR", "./storage/files"),
		MediaDir:           getEnv("MEDIA_DIR", "./storage/media"),
		BeitragslaufDir:    getEnv("BEITRAGSLAUF_DIR", "./storage/beitragslauf-protokolle"),
		TrainingDiaryDir:   getEnv("TRAINING_DIARY_DIR", "./storage/training-diary"),
		BwhvReportDir:      getEnv("BWHV_REPORT_DIR", "./storage/bwhv-reports"),
		VideoEncoderDir:    getEnv("VIDEO_ENCODER_DIR", "./storage/video-encoder"),
		VideoAnalysisDir:   getEnv("VIDEO_ANALYSIS_DIR", "./storage/video-analyses"),
		SpielwerkDir:       getEnv("SPIELWERK_DIR", "./storage/spielwerk"),
		AuditDBPath:        getEnv("AUDIT_DB_PATH", "./audit.db"),
		AuditRetentionDays: getEnvInt("AUDIT_RETENTION_DAYS", 90),
		BwhvOrgID:          getEnvInt("BWHV_ORG_ID", 0),
		SMTP: SMTPConfig{
			Host:     getEnv("SMTP_HOST", DefaultSMTPHost),
			Port:     smtpPort,
			User:     os.Getenv("SMTP_USER"),
			Password: os.Getenv("SMTP_PASS"),
			From:     getEnv("SMTP_FROM", DefaultMailFrom),
		},
		VAPIDPublicKey:  os.Getenv("VAPID_PUBLIC_KEY"),
		VAPIDPrivateKey: os.Getenv("VAPID_PRIVATE_KEY"),
		VAPIDEmail:      os.Getenv("VAPID_EMAIL"),
		MailerDisabled:  os.Getenv("MAILER_DISABLED") == "true",
		MetricsToken:    os.Getenv("METRICS_TOKEN"),
		LogFormat:       getEnv("LOG_FORMAT", "json"),

		AuthRateLimitPerMin:       getEnvInt("AUTH_RATE_LIMIT_PER_MIN", 10),
		FilesUserQuotaMB:          getEnvInt("FILES_USER_QUOTA_MB", 2048),
		LoginMaxFailures:          getEnvInt("LOGIN_MAX_FAILURES", 5),
		LoginLockMinutes:          getEnvInt("LOGIN_LOCK_MINUTES", 15),
		AdminElevation:            adminElevation(os.Getenv("ADMIN_ELEVATION")),
		ForgotPasswordCooldownSec: getEnvInt("FORGOT_PASSWORD_COOLDOWN_SEC", 60),
		PasswordMinLength:         getEnvInt("PASSWORD_MIN_LENGTH", 12),
		PasswordHistory:           getEnvInt("PASSWORD_HISTORY", 3),
		HSTSEnabled:               os.Getenv("HSTS_ENABLED") == "true",
		UIVariant:                 os.Getenv("UI_VARIANT"),
		ChatE2EE:                  chatE2EE(os.Getenv("CHAT_E2EE")),

		VideoStorageDir:    getEnv("VIDEO_STORAGE_DIR", "/storage/videos"),
		VideoReservedBytes: getEnvUint64("VIDEO_RESERVED_BYTES", 1073741824), // 1 GiB
		VideoStreamSecret:  os.Getenv("VIDEO_STREAM_SECRET"),
		VideoEncodeProfile: getEnv("VIDEO_ENCODE_PROFILE", VideoProfileH265x1080),

		TYPO3ImportURL:      os.Getenv("TYPO3_IMPORT_URL"),
		TYPO3ImportToken:    os.Getenv("TYPO3_IMPORT_TOKEN"),
		MatchReportImageDir: getEnv("MATCH_REPORT_IMAGE_DIR", "./storage/match-report-images"),

		ClubName:          strings.TrimSpace(getEnv("CLUB_NAME", DefaultClubName)),
		ClubShort:         strings.TrimSpace(os.Getenv("CLUB_SHORT")),
		ClubHomepageURL:   strings.TrimSpace(os.Getenv("CLUB_HOMEPAGE_URL")),
		SupportEmail:      strings.TrimSpace(os.Getenv("SUPPORT_EMAIL")),
		InstanceAssetsDir: strings.TrimSpace(os.Getenv("INSTANCE_ASSETS_DIR")),
		SourceURL:         strings.TrimSpace(getEnv("SOURCE_URL", DefaultSourceURL)),

		AnalyticsURL:    strings.TrimSpace(os.Getenv("ANALYTICS_URL")),
		AnalyticsSiteID: getEnvInt("ANALYTICS_SITE_ID", 0),
	}
	if c.ClubShort == "" {
		c.ClubShort = c.ClubName
	}
	// Der Push-Dienst verlangt eine Kontaktadresse; ohne eigene nimmt TeamWERK
	// die Support-Adresse, sonst einen neutralen Platzhalter.
	if c.VAPIDEmail == "" {
		c.VAPIDEmail = c.SupportEmail
	}
	if c.VAPIDEmail == "" {
		c.VAPIDEmail = DefaultVAPIDMail
	}
	if c.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET must be set")
	}
	// Fail-Fast gegen zwei bekannte Schwächungen: den unveränderten Platzhalter aus
	// .env.example (Klartext im Repo, jedem bekannt) und ein zu kurzes Secret (HMAC-
	// Brute-Force). Reihenfolge bewusst: der Platzhalter ist selbst kürzer als 32 Byte,
	// die spezifischere Meldung ("Beispielwert") soll die generische Längenmeldung
	// nicht verdecken.
	if c.JWTSecret == "change-me-to-a-random-secret" {
		return nil, fmt.Errorf("JWT_SECRET is the example value from .env.example; set a real secret")
	}
	if len(c.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 bytes (got %d); generate one with: openssl rand -base64 48", len(c.JWTSecret))
	}
	// Fail-Fast: Im Produktionsmodus (LOG_FORMAT != "text" — derselbe Schalter, der
	// json- statt Klartext-Logs aktiviert, vgl. setupLogger) muss das Stream-Secret
	// gesetzt sein. Ohne Secret könnten Stream-Token nicht signiert/verifiziert
	// werden und Videos blieben unabspielbar. Lokal (LOG_FORMAT=text) bleibt es
	// optional, damit Entwicklung ohne Video-Setup möglich ist.
	if c.LogFormat != "text" && c.VideoStreamSecret == "" {
		return nil, fmt.Errorf("VIDEO_STREAM_SECRET must be set in production (LOG_FORMAT != \"text\")")
	}
	if c.VideoEncodeProfile != VideoProfileH265x1080 && c.VideoEncodeProfile != VideoProfileH264x720 {
		return nil, fmt.Errorf("VIDEO_ENCODE_PROFILE must be %q or %q (got %q)",
			VideoProfileH265x1080, VideoProfileH264x720, c.VideoEncodeProfile)
	}
	return c, nil
}

// Werte für VIDEO_ENCODE_PROFILE (Config.VideoEncodeProfile).
const (
	VideoProfileH265x1080 = "h265-1080p"
	VideoProfileH264x720  = "h264-720p"
)

// Grenzen und Standard der Admin-Rolle auf Zeit (ADMIN_ELEVATION).
const (
	DefaultAdminElevation = 12 * time.Hour
	MinAdminElevation     = 15 * time.Minute
	MaxAdminElevation     = 12 * time.Hour
)

// adminElevation liest ADMIN_ELEVATION (Go-Dauer, z. B. "8h", "90m"). Leer oder
// ungültig ergibt den Standard; Werte außerhalb der Grenzen werden mit Warnung
// auf die Grenze gesetzt — länger als 12 Stunden gilt die Rolle nie.
func adminElevation(v string) time.Duration {
	if v == "" {
		return DefaultAdminElevation
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		slog.Warn("ADMIN_ELEVATION ungültig, Standard 12h", "value", v)
		return DefaultAdminElevation
	}
	switch {
	case d < MinAdminElevation:
		slog.Warn("ADMIN_ELEVATION unter 15m, auf 15m gesetzt", "value", v)
		return MinAdminElevation
	case d > MaxAdminElevation:
		slog.Warn("ADMIN_ELEVATION über 12h, auf 12h gesetzt", "value", v)
		return MaxAdminElevation
	}
	return d
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getEnvInt liest einen ganzzahligen Env-Wert; bei fehlendem oder ungültigem
// Wert wird der Fallback verwendet.
func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// getEnvUint64 liest einen vorzeichenlosen 64-Bit-Env-Wert; bei fehlendem oder
// ungültigem Wert wird der Fallback verwendet.
func getEnvUint64(key string, fallback uint64) uint64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseUint(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

// chatE2EE normalisiert CHAT_E2EE; alles außer "prepare" und "on" ist aus.
func chatE2EE(v string) string {
	switch v = strings.ToLower(strings.TrimSpace(v)); v {
	case "prepare", "on":
		return v
	}
	return ""
}

// AnalyticsOrigin liefert Schema und Host der konfigurierten Analytics-Instanz
// (z. B. "https://matomo.example.org") für die CSP. Leer, wenn Analytics nicht
// vollständig konfiguriert ist oder die URL kein absolutes http(s) ist.
func (c *Config) AnalyticsOrigin() string {
	// Fremdskripte könnten entschlüsselte Chats mitlesen.
	if c.ChatE2EE == "on" {
		return ""
	}
	if c.AnalyticsURL == "" || c.AnalyticsSiteID <= 0 {
		return ""
	}
	u, err := url.Parse(c.AnalyticsURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}
