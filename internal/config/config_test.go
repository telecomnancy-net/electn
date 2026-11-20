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
