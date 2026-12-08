package config

import (
	"fmt"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embed IANA zones so Alpine images can resolve MAIL_TIMEZONE

	"golang.org/x/oauth2"
)

// defaultFrontendURL is where the browser is sent after a successful login
// when APP_URL is not set. It matches the SvelteKit dev server origin.
const defaultFrontendURL = "http://localhost:5173/"

// defaultSessionMaxAge is how long a login lasts. It is intentionally shorter
// than the cookie library default because sessions cannot be revoked server
// side yet: a stolen cookie is valid at most for this duration.
const defaultSessionMaxAge = 86400 // 24 hours

// Connection pool defaults. database/sql defaults to an unlimited number of
// open connections, which lets a traffic spike exhaust the server's
// max_connections and take down every other client of the same instance.
const (
	defaultDBMaxOpenConns        = 25
	defaultDBMaxIdleConns        = 5
	defaultDBConnMaxLifetimeSecs = 1800 // 30 minutes
)

// Config holds all application configuration
type Config struct {
	Mode             string
	Port             string
	DatabaseURL      string
	SessionSecret    string
	SessionMaxAge    int
	AppURL           string
	AllowedOrigins   []string
	OAuthConfig      *oauth2.Config
	OAuthStateExpiry time.Duration
	TrustProxy       bool

	// Mail delivery. An empty SMTPHost selects the development log mailer; the
	// production validation requires a real SMTP server instead.
	SMTPHost       string
	SMTPPort       int
	SMTPUsername   string
	SMTPPassword   string
	SMTPFrom       string
	SMTPEncryption string
	MailLocation   *time.Location

	// Database pool bounds.
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	// These flags distinguish an explicit environment value from a safe default,
	// so production validation can require an operator decision.
	redirectURLConfigured    bool
	allowedOriginsConfigured bool
	smtpFromConfigured       bool
}

// LoadConfig loads configuration from environment variables
func Load() (*Config, error) {
	mode := os.Getenv("APP_MODE")
	if mode == "" {
		mode = "development"
	}

	// Get session secret - required in production, optional in development
	sessionSecret := os.Getenv("SESSION_SECRET")
	if mode == "production" && sessionSecret == "" {
		return nil, fmt.Errorf("SESSION_SECRET environment variable is required in production mode")
	}
	if mode == "development" && sessionSecret == "" {
		sessionSecret = "dev-secret-key-change-in-production"
		fmt.Println("WARNING: Using default session secret for development. Do NOT use this in production!")
	}

	// Database URL
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		if mode == "production" {
			return nil, fmt.Errorf("DATABASE_URL environment variable is required in production mode")
		}
		// Default for development - matches docker-compose setup
		databaseURL = "postgres://electTN:devpassword@localhost/electTN?sslmode=disable"
		fmt.Println("WARNING: Using default database URL for development. Do NOT use this in production!")
	}

	// Server port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Google OAuth configuration
	googleClientID := os.Getenv("GOOGLE_CLIENT_ID")
	googleClientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	if mode == "production" {
		if googleClientID == "" {
			return nil, fmt.Errorf("GOOGLE_CLIENT_ID environment variable is required in production mode")
		}
		if googleClientSecret == "" {
			return nil, fmt.Errorf("GOOGLE_CLIENT_SECRET environment variable is required in production mode")
		}
	}

	// The OAuth callback must go through the frontend, which owns the session
	// cookie: pointing at the backend breaks the state check and the login flow.
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")
	redirectURLConfigured := redirectURL != ""
	if redirectURL == "" {
		redirectURL = strings.TrimSuffix(defaultFrontendURL, "/") + "/auth/callback"
	}

	scopes := []string{"email", "profile"}
	if raw := os.Getenv("GOOGLE_SCOPES"); raw != "" {
		scopes = nil
		for _, scope := range strings.Split(raw, ",") {
			if scope = strings.TrimSpace(scope); scope != "" {
				scopes = append(scopes, scope)
			}
		}
		if len(scopes) == 0 {
			return nil, fmt.Errorf("GOOGLE_SCOPES is set but contains no scope")
		}
	}

	stateExpiry := 5 * time.Minute
	if raw := os.Getenv("OAUTH_STATE_EXPIRY"); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds <= 0 {
			return nil, fmt.Errorf("OAUTH_STATE_EXPIRY must be a positive number of seconds, got %q", raw)
		}
		stateExpiry = time.Duration(seconds) * time.Second
	}

	oauthConfig := &oauth2.Config{
		ClientID:     googleClientID,
		ClientSecret: googleClientSecret,
		RedirectURL:  redirectURL,
		Scopes:       scopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}

	// APP_URL is the frontend URL the user is redirected to after login.
	// It must not point at the backend: /auth/callback is an API endpoint.
	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		appURL = defaultFrontendURL
	}

	// CORS origins default to local SvelteKit dev servers; production must set
	// ALLOWED_ORIGINS to the real frontend origin.
	allowedOriginsConfigured := os.Getenv("ALLOWED_ORIGINS") != ""
	allowedOrigins := []string{"http://localhost:*"}
	if raw := os.Getenv("ALLOWED_ORIGINS"); raw != "" {
		allowedOrigins = nil
		for _, origin := range strings.Split(raw, ",") {
			if origin = strings.TrimSpace(origin); origin != "" {
				allowedOrigins = append(allowedOrigins, origin)
			}
		}
		if len(allowedOrigins) == 0 {
			return nil, fmt.Errorf("ALLOWED_ORIGINS is set but contains no origin")
		}
	}

	sessionMaxAge := defaultSessionMaxAge
	if raw := os.Getenv("SESSION_MAX_AGE"); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds <= 0 {
			return nil, fmt.Errorf("SESSION_MAX_AGE must be a positive number of seconds, got %q", raw)
		}
		sessionMaxAge = seconds
	}

	trustProxy := false
	if raw := os.Getenv("TRUST_PROXY"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("TRUST_PROXY must be a boolean, got %q", raw)
		}
		trustProxy = parsed
	}

	dbMaxOpenConns := defaultDBMaxOpenConns
	if raw := os.Getenv("DB_MAX_OPEN_CONNS"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 {
			return nil, fmt.Errorf("DB_MAX_OPEN_CONNS must be a positive number, got %q", raw)
		}
		dbMaxOpenConns = value
	}

	dbMaxIdleConns := defaultDBMaxIdleConns
	if raw := os.Getenv("DB_MAX_IDLE_CONNS"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			return nil, fmt.Errorf("DB_MAX_IDLE_CONNS must be a positive number or zero, got %q", raw)
		}
		dbMaxIdleConns = value
	}
	if dbMaxIdleConns > dbMaxOpenConns {
		return nil, fmt.Errorf("DB_MAX_IDLE_CONNS (%d) cannot exceed DB_MAX_OPEN_CONNS (%d)", dbMaxIdleConns, dbMaxOpenConns)
	}

	dbConnMaxLifetimeSeconds := defaultDBConnMaxLifetimeSecs
	if raw := os.Getenv("DB_CONN_MAX_LIFETIME_SECONDS"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 {
			return nil, fmt.Errorf("DB_CONN_MAX_LIFETIME_SECONDS must be a positive number, got %q", raw)
		}
		dbConnMaxLifetimeSeconds = value
	}

	// Mail delivery. SMTP_HOST empty means the development log mailer, which
	// lets the admin UI be exercised without a real server. Production refuses
	// that fallback.
	smtpHost := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	smtpPort := 587
	if raw := os.Getenv("SMTP_PORT"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 || value > 65535 {
			return nil, fmt.Errorf("SMTP_PORT must be a valid port number, got %q", raw)
		}
		smtpPort = value
	}

	smtpFrom := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	smtpFromConfigured := smtpFrom != ""
	if smtpFrom == "" {
		smtpFrom = "ElectTN <no-reply@localhost>"
	}

	smtpEncryption := strings.ToLower(strings.TrimSpace(os.Getenv("SMTP_ENCRYPTION")))
	if smtpEncryption == "" {
		if smtpPort == 465 {
			smtpEncryption = "tls"
		} else {
			smtpEncryption = "starttls"
		}
	}
	switch smtpEncryption {
	case "starttls", "tls", "none":
	default:
		return nil, fmt.Errorf("SMTP_ENCRYPTION must be starttls, tls or none, got %q", smtpEncryption)
	}

	smtpUsername := os.Getenv("SMTP_USERNAME")
	smtpPassword := os.Getenv("SMTP_PASSWORD")
	if (smtpUsername == "") != (smtpPassword == "") {
		return nil, fmt.Errorf("SMTP_USERNAME and SMTP_PASSWORD must be set together")
	}

	mailTimezone := os.Getenv("MAIL_TIMEZONE")
	if mailTimezone == "" {
		mailTimezone = "Africa/Tunis"
	}
	mailLocation, err := time.LoadLocation(mailTimezone)
	if err != nil {
		return nil, fmt.Errorf("MAIL_TIMEZONE must be a valid IANA time zone, got %q", mailTimezone)
	}

	config := &Config{
		Mode:              mode,
		Port:              port,
		AppURL:            appURL,
		DatabaseURL:       databaseURL,
		SessionSecret:     sessionSecret,
		SessionMaxAge:     sessionMaxAge,
		AllowedOrigins:    allowedOrigins,
		OAuthConfig:       oauthConfig,
		OAuthStateExpiry:  stateExpiry,
		TrustProxy:        trustProxy,
		SMTPHost:          smtpHost,
		SMTPPort:          smtpPort,
		SMTPUsername:      smtpUsername,
		SMTPPassword:      smtpPassword,
		SMTPFrom:          smtpFrom,
		SMTPEncryption:    smtpEncryption,
		MailLocation:      mailLocation,
		DBMaxOpenConns:    dbMaxOpenConns,
		DBMaxIdleConns:    dbMaxIdleConns,
		DBConnMaxLifetime: time.Duration(dbConnMaxLifetimeSeconds) * time.Second,
	}

	// Store the “was it explicitly configured?” information for Validate.
	config.redirectURLConfigured = redirectURLConfigured
	config.allowedOriginsConfigured = allowedOriginsConfigured
	config.smtpFromConfigured = smtpFromConfigured

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Mode != "development" && c.Mode != "production" {
		return fmt.Errorf("APP_MODE must be 'development' or 'production', got: %s", c.Mode)
	}

	if c.Mode == "production" {
		if c.SessionSecret == "dev-secret-key-change-in-production" {
			return fmt.Errorf("cannot use default development secret in production mode")
		}
		// Session cookies are signed and encrypted with keys derived from this
		// secret; a short secret would make them guessable.
		if len(c.SessionSecret) < 32 {
			return fmt.Errorf("SESSION_SECRET must be at least 32 characters in production mode")
		}
		if c.DatabaseURL == "postgres://user:password@localhost/elections_dev?sslmode=disable" {
			return fmt.Errorf("cannot use default development database URL in production mode")
		}
		if c.OAuthConfig.ClientID == "" {
			return fmt.Errorf("Google OAuth Client ID is required in production mode")
		}
		if c.OAuthConfig.ClientSecret == "" {
			return fmt.Errorf("Google OAuth Client Secret is required in production mode")
		}
		if !c.redirectURLConfigured {
			return fmt.Errorf("GOOGLE_REDIRECT_URL is required in production mode (it must point at the frontend /auth/callback endpoint)")
		}
		if !c.allowedOriginsConfigured {
			return fmt.Errorf("ALLOWED_ORIGINS is required in production mode")
		}
		if err := requireHTTPSURL("GOOGLE_REDIRECT_URL", c.OAuthConfig.RedirectURL, "/auth/callback"); err != nil {
			return err
		}
		if err := requireHTTPSURL("APP_URL", c.AppURL, ""); err != nil {
			return err
		}
		if c.SMTPHost == "" {
			return fmt.Errorf("SMTP_HOST is required in production mode")
		}
		if !c.smtpFromConfigured {
			return fmt.Errorf("SMTP_FROM is required in production mode")
		}
		if c.SMTPEncryption == "none" {
			return fmt.Errorf("SMTP_ENCRYPTION cannot be none in production mode")
		}
	}

	if c.SMTPFrom != "" {
		address, err := mail.ParseAddress(c.SMTPFrom)
		if err != nil || !strings.Contains(address.Address, "@") {
			return fmt.Errorf("SMTP_FROM must be a valid email address, got %q", c.SMTPFrom)
		}
	}
	if (c.SMTPUsername == "") != (c.SMTPPassword == "") {
		return fmt.Errorf("SMTP_USERNAME and SMTP_PASSWORD must be set together")
	}

	return nil
}

// requireHTTPSURL rejects relative URLs and plain HTTP in production. An empty
// suffix means any path is accepted.
func requireHTTPSURL(name, raw, requiredPathSuffix string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("%s must be an absolute URL, got %q", name, raw)
	}
	if parsed.Scheme != "https" {
		return fmt.Errorf("%s must use https in production mode, got %q", name, raw)
	}
	if requiredPathSuffix != "" && !strings.HasSuffix(parsed.Path, requiredPathSuffix) {
		return fmt.Errorf("%s must end with %s, got %q", name, requiredPathSuffix, raw)
	}
	return nil
}

// IsDevelopment returns true if the application is running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Mode == "development"
}

// IsProduction returns true if the application is running in production mode
func (c *Config) IsProduction() bool {
	return c.Mode == "production"
}

// GetServerAddress returns the server address in host:port format
func (c *Config) GetServerAddress() string {
	return ":" + c.Port
}
