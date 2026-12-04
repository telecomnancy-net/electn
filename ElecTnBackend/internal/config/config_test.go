package config

import (
	"strings"
	"testing"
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
	t.Setenv("GOOGLE_SCOPES", "")
	t.Setenv("OAUTH_STATE_EXPIRY", "")
	t.Setenv("SESSION_MAX_AGE", "")
	t.Setenv("TRUST_PROXY", "")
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
