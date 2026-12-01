package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func base(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	// CI exports these; the tests decide for themselves what they contain.
	t.Setenv("JOBS_DATABASE_URL", "")
	t.Setenv("MIGRATE_DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
}

func TestLoadDefaults(t *testing.T) {
	base(t)
	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":8080", c.HTTPAddr)
	require.Equal(t, c.DatabaseURL, c.MigrateDatabaseURL)
}

func TestSentryDefaults(t *testing.T) {
	base(t)
	c, err := Load()
	require.NoError(t, err)
	require.Empty(t, c.SentryDSN)
	require.Equal(t, "development", c.SentryEnvironment)
	require.Equal(t, 1.0, c.SentryTracesSampleRate)

	t.Setenv("APP_ENV", "production")
	t.Setenv("COOKIE_SECURE", "true")
	c, err = Load()
	require.NoError(t, err)
	require.Equal(t, "production", c.SentryEnvironment)
	require.Equal(t, 0.1, c.SentryTracesSampleRate)

	t.Setenv("SENTRY_ENVIRONMENT", "staging")
	t.Setenv("SENTRY_TRACES_SAMPLE_RATE", "0.25")
	c, err = Load()
	require.NoError(t, err)
	require.Equal(t, "staging", c.SentryEnvironment)
	require.Equal(t, 0.25, c.SentryTracesSampleRate)

	t.Setenv("SENTRY_TRACES_SAMPLE_RATE", "2")
	_, err = Load()
	require.ErrorContains(t, err, "SENTRY_TRACES_SAMPLE_RATE")
}

func TestLoadRejectsMalformedValues(t *testing.T) {
	base(t)
	t.Setenv("ACCESS_TOKEN_TTL", "fifteen")
	t.Setenv("COOKIE_SECURE", "maybe")
	_, err := Load()
	require.ErrorContains(t, err, "ACCESS_TOKEN_TTL")
	require.ErrorContains(t, err, "COOKIE_SECURE")
}

func TestLoadRequiresSecrets(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "short")
	_, err := Load()
	require.ErrorContains(t, err, "JWT_SECRET")
}

func TestProductionGuards(t *testing.T) {
	base(t)
	t.Setenv("APP_ENV", "production")
	_, err := Load()
	require.ErrorContains(t, err, "COOKIE_SECURE")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("CORS_ORIGINS", "*")
	_, err = Load()
	require.ErrorContains(t, err, "CORS_ORIGINS")
	t.Setenv("CORS_ORIGINS", "https://app.example.com")
	_, err = Load()
	require.NoError(t, err)
	t.Setenv("SMTP_HOST", "smtp.example.com")
	_, err = Load()
	require.ErrorContains(t, err, "SMTP_FROM")
	t.Setenv("SMTP_HOST", "")

	// Default dev DB credentials and weak Argon2id parameters are rejected in production.
	t.Setenv("DATABASE_URL", "postgres://bms_api:bms_api_dev@127.0.0.1:5432/bms")
	_, err = Load()
	require.ErrorContains(t, err, "development credentials")
	t.Setenv("DATABASE_URL", "postgres://bms_api:real-secret@127.0.0.1:5432/bms")

	t.Setenv("ARGON_MEMORY", "8192")
	t.Setenv("ARGON_TIME", "1")
	_, err = Load()
	require.ErrorContains(t, err, "Argon2id")
	t.Setenv("ARGON_MEMORY", "65536")
	t.Setenv("ARGON_TIME", "3")
	_, err = Load()
	require.NoError(t, err)

	// Debug mode is rejected in production.
	t.Setenv("LOG_LEVEL", "debug")
	_, err = Load()
	require.ErrorContains(t, err, "LOG_LEVEL=debug")
	t.Setenv("LOG_LEVEL", "info")
}

func TestLogLevelAndDefaultsAreValidated(t *testing.T) {
	base(t)
	t.Setenv("LOG_LEVEL", "chatty")
	_, err := Load()
	require.ErrorContains(t, err, "LOG_LEVEL")
	t.Setenv("LOG_LEVEL", "DEBUG")
	_, err = Load()
	require.NoError(t, err, "the level is case-insensitive")
	t.Setenv("DEFAULT_TIMEZONE", "Nowhere/Land")
	_, err = Load()
	require.ErrorContains(t, err, "DEFAULT_TIMEZONE")
	t.Setenv("DEFAULT_TIMEZONE", "Africa/Nairobi")
	t.Setenv("DEFAULT_CURRENCY", "kes")
	_, err = Load()
	require.ErrorContains(t, err, "DEFAULT_CURRENCY")
	t.Setenv("DEFAULT_CURRENCY", "KES")
	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, "Africa/Nairobi", c.DefaultTimezone)
	require.Equal(t, "KES", c.DefaultCurrency)
}
