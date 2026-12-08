package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadDefaultsPostLoginRedirectToFrontend(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("APP_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.AppURL != defaultFrontendURL {
		t.Fatalf("expected default APP_URL %q, got %q", defaultFrontendURL, cfg.AppURL)
	}
	if strings.Contains(cfg.AppURL, "/auth/") {
		t.Fatalf("APP_URL must not point at a backend auth endpoint, got %q", cfg.AppURL)
	}
}

func TestLoadDefaultsOAuthRedirectToFrontendCallback(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("GOOGLE_REDIRECT_URL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.OAuthConfig.RedirectURL != "http://localhost:5173/auth/callback" {
		t.Fatalf("unexpected default redirect URL %q", cfg.OAuthConfig.RedirectURL)
	}
}

func TestLoadHonoursOAuthScopesAndStateExpiry(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("GOOGLE_SCOPES", "email, https://www.googleapis.com/auth/userinfo.profile")
	t.Setenv("OAUTH_STATE_EXPIRY", "90")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if len(cfg.OAuthConfig.Scopes) != 2 {
		t.Fatalf("expected 2 scopes, got %v", cfg.OAuthConfig.Scopes)
	}
	if cfg.OAuthStateExpiry.Seconds() != 90 {
		t.Fatalf("expected 90s state expiry, got %s", cfg.OAuthStateExpiry)
	}
}

func TestLoadRejectsInvalidStateExpiry(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("OAUTH_STATE_EXPIRY", "not-a-number")

	if _, err := Load(); err == nil {
		t.Fatal("expected an error for an invalid OAUTH_STATE_EXPIRY")
	}
}

func TestLoadDefaultsDatabasePoolBounds(t *testing.T) {
	t.Setenv("APP_MODE", "development")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.DBMaxOpenConns != defaultDBMaxOpenConns || cfg.DBMaxIdleConns != defaultDBMaxIdleConns {
		t.Fatalf("unexpected default pool bounds: open=%d idle=%d", cfg.DBMaxOpenConns, cfg.DBMaxIdleConns)
	}
	if cfg.DBConnMaxLifetime != defaultDBConnMaxLifetimeSecs*time.Second {
		t.Fatalf("unexpected default connection lifetime: %s", cfg.DBConnMaxLifetime)
	}
}

func TestLoadHonoursDatabasePoolBounds(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("DB_MAX_OPEN_CONNS", "10")
	t.Setenv("DB_MAX_IDLE_CONNS", "2")
	t.Setenv("DB_CONN_MAX_LIFETIME_SECONDS", "60")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.DBMaxOpenConns != 10 || cfg.DBMaxIdleConns != 2 {
		t.Fatalf("unexpected pool bounds: open=%d idle=%d", cfg.DBMaxOpenConns, cfg.DBMaxIdleConns)
	}
	if cfg.DBConnMaxLifetime != time.Minute {
		t.Fatalf("unexpected connection lifetime: %s", cfg.DBConnMaxLifetime)
	}
}

func TestLoadRejectsIdleConnsAboveOpenConns(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("DB_MAX_OPEN_CONNS", "5")
	t.Setenv("DB_MAX_IDLE_CONNS", "6")

	if _, err := Load(); err == nil {
		t.Fatal("expected an error when idle connections exceed open connections")
	}
}

func TestLoadRejectsInvalidDatabasePoolBounds(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("DB_MAX_OPEN_CONNS", "0")

	if _, err := Load(); err == nil {
		t.Fatal("expected an error for a non-positive DB_MAX_OPEN_CONNS")
	}
}

func TestProductionRequiresAllowedOrigins(t *testing.T) {
	setProductionEnv(t)
	t.Setenv("ALLOWED_ORIGINS", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "ALLOWED_ORIGINS") {
		t.Fatalf("expected ALLOWED_ORIGINS error, got %v", err)
	}
}

func TestProductionRequiresExplicitOAuthRedirect(t *testing.T) {
	setProductionEnv(t)
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com")
	t.Setenv("GOOGLE_REDIRECT_URL", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "GOOGLE_REDIRECT_URL") {
		t.Fatalf("expected GOOGLE_REDIRECT_URL error, got %v", err)
	}
}

func setProductionEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_MODE", "production")
	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("DATABASE_URL", "postgres://electTN:secret@db/electTN?sslmode=require")
	t.Setenv("GOOGLE_CLIENT_ID", "client-id")
	t.Setenv("GOOGLE_CLIENT_SECRET", "client-secret")
	t.Setenv("GOOGLE_REDIRECT_URL", "https://app.example.com/auth/callback")
	t.Setenv("APP_URL", "https://app.example.com/")
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com")
	t.Setenv("GOOGLE_SCOPES", "")
	t.Setenv("OAUTH_STATE_EXPIRY", "")
	t.Setenv("SESSION_MAX_AGE", "")
	t.Setenv("TRUST_PROXY", "")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_FROM", "ElectTN <no-reply@example.com>")
	t.Setenv("SMTP_ENCRYPTION", "starttls")
}

func TestLoadHonoursAppURL(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("APP_URL", "https://app.example.com/elections")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.AppURL != "https://app.example.com/elections" {
		t.Fatalf("expected APP_URL to be honoured, got %q", cfg.AppURL)
	}
}

func TestLoadMailDefaultsToDevelopmentLogMailer(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("SMTP_HOST", "")
	t.Setenv("SMTP_PORT", "")
	t.Setenv("SMTP_ENCRYPTION", "")
	t.Setenv("SMTP_USERNAME", "")
	t.Setenv("SMTP_PASSWORD", "")
	t.Setenv("SMTP_FROM", "")
	t.Setenv("MAIL_TIMEZONE", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.SMTPHost != "" {
		t.Fatalf("expected empty SMTP host, got %q", cfg.SMTPHost)
	}
	if cfg.SMTPPort != 587 {
		t.Fatalf("expected default SMTP port 587, got %d", cfg.SMTPPort)
	}
	if cfg.SMTPEncryption != "starttls" {
		t.Fatalf("expected default encryption starttls, got %q", cfg.SMTPEncryption)
	}
	if cfg.MailLocation == nil || cfg.MailLocation.String() != "Africa/Tunis" {
		t.Fatalf("unexpected mail location: %v", cfg.MailLocation)
	}
}

func TestLoadMailPort465SelectsImplicitTLS(t *testing.T) {
	t.Setenv("APP_MODE", "development")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "465")
	t.Setenv("SMTP_ENCRYPTION", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.SMTPEncryption != "tls" {
		t.Fatalf("expected tls encryption for port 465, got %q", cfg.SMTPEncryption)
	}
}

func TestLoadRejectsInvalidMailSettings(t *testing.T) {
	t.Setenv("APP_MODE", "development")

	t.Setenv("SMTP_ENCRYPTION", "ssl")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error for an invalid SMTP_ENCRYPTION")
	}

	t.Setenv("SMTP_ENCRYPTION", "starttls")
	t.Setenv("SMTP_USERNAME", "user")
	t.Setenv("SMTP_PASSWORD", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error for a missing SMTP_PASSWORD")
	}

	t.Setenv("SMTP_USERNAME", "")
	t.Setenv("SMTP_FROM", "not-an-address")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error for an invalid SMTP_FROM")
	}
}

func TestProductionRequiresSMTPSettings(t *testing.T) {
	setProductionEnv(t)
	t.Setenv("SMTP_HOST", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "SMTP_HOST") {
		t.Fatalf("expected SMTP_HOST error, got %v", err)
	}

	setProductionEnv(t)
	t.Setenv("SMTP_FROM", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "SMTP_FROM") {
		t.Fatalf("expected SMTP_FROM error, got %v", err)
	}

	setProductionEnv(t)
	t.Setenv("SMTP_ENCRYPTION", "none")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "SMTP_ENCRYPTION") {
		t.Fatalf("expected SMTP_ENCRYPTION error, got %v", err)
	}
}
