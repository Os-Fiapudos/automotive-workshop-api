package config

import (
	"fmt"
	"os"
	"time"
)

const defaultJWTTTL = time.Hour

// minJWTSecretLength is the minimum byte length accepted for JWT_SECRET. A
// short/trivial secret undermines HS256 signing regardless of everything
// else being correct — the signature's strength is entirely a function of
// this value's entropy (docs/security/owasp-vulnerability-and-coverage-report.md
// VULN-05). 32 bytes (256 bits) matches the entropy already used for
// tracking tokens (internal/shared/trackingtoken).
const minJWTSecretLength = 32

// Config holds the process-wide configuration read from the environment.
type Config struct {
	DatabaseURL string
	Port        string
	JWTSecret   string
	JWTTTL      time.Duration

	// ResendAPIKey/ResendFromEmail configure the optional quote-sent e-mail
	// notification (specs/service-order-email-notification/). Both empty means
	// the integration is disabled; Load rejects a key without a sender.
	ResendAPIKey    string
	ResendFromEmail string
}

// Load reads DATABASE_URL and JWT_SECRET (both required — the process fails
// fast without them, per specs/auth/design.md §5), and PORT/JWT_TTL
// (optional, defaulting to "8080" and 1h respectively) from the environment.
// RESEND_API_KEY and RESEND_FROM_EMAIL are an optional pair: neither set
// disables e-mail notification, but a key without a sender is a startup error.
func Load() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET environment variable is not set")
	}
	if len(jwtSecret) < minJWTSecretLength {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least %d bytes long (got %d)", minJWTSecretLength, len(jwtSecret))
	}

	jwtTTL := defaultJWTTTL
	if raw := os.Getenv("JWT_TTL"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid JWT_TTL %q: %w", raw, err)
		}
		jwtTTL = parsed
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	resendAPIKey := os.Getenv("RESEND_API_KEY")
	resendFromEmail := os.Getenv("RESEND_FROM_EMAIL")
	if resendAPIKey != "" && resendFromEmail == "" {
		return Config{}, fmt.Errorf("RESEND_FROM_EMAIL is required when RESEND_API_KEY is set")
	}

	return Config{
		DatabaseURL:     databaseURL,
		Port:            port,
		JWTSecret:       jwtSecret,
		JWTTTL:          jwtTTL,
		ResendAPIKey:    resendAPIKey,
		ResendFromEmail: resendFromEmail,
	}, nil
}

// LoggingConfig is the optional observability configuration
// (specs/observability/): APP_ENV names the environment (e.g. local,
// homologacao, producao) stamped on every log line and span, LOG_LEVEL is
// debug, info (default), warn or error. Read apart from Load so the logger
// exists before Load can fail. Tracing reads the standard OTEL_* variables
// itself.
type LoggingConfig struct {
	AppEnv   string
	LogLevel string
}

// LoadLogging reads APP_ENV and LOG_LEVEL; both are optional.
func LoadLogging() LoggingConfig {
	return LoggingConfig{AppEnv: os.Getenv("APP_ENV"), LogLevel: os.Getenv("LOG_LEVEL")}
}

// AdminBootstrapConfig is what cmd/bootstrap-admin needs
// (specs/database-migrations/design.md §7.1).
type AdminBootstrapConfig struct {
	DatabaseURL   string
	AdminName     string // optional
	AdminEmail    string
	AdminPassword string
}

// LoadAdminBootstrap reads DATABASE_URL, ADMIN_EMAIL and ADMIN_PASSWORD
// (required) and ADMIN_NAME (optional). It does not require JWT_SECRET: the
// bootstrap command issues no token. Validating the e-mail and password is
// the auth slice's job (auth.BootstrapAdmin); errors here never include a
// value.
func LoadAdminBootstrap() (AdminBootstrapConfig, error) {
	cfg := AdminBootstrapConfig{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AdminName:     os.Getenv("ADMIN_NAME"),
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}
	required := []struct{ name, value string }{
		{"DATABASE_URL", cfg.DatabaseURL},
		{"ADMIN_EMAIL", cfg.AdminEmail},
		{"ADMIN_PASSWORD", cfg.AdminPassword},
	}
	for _, variable := range required {
		if variable.value == "" {
			return AdminBootstrapConfig{}, fmt.Errorf("%s environment variable is not set", variable.name)
		}
	}
	return cfg, nil
}
