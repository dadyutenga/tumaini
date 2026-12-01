package monitoring

import (
	"log/slog"
	"testing"

	"github.com/getsentry/sentry-go"
	"github.com/stretchr/testify/require"

	"bms/internal/config"
)

func TestScrubRemovesPublicLinkTokens(t *testing.T) {
	e := scrub(&sentry.Event{
		Transaction: "GET /api/v1/public/quotations/secret-token/pdf",
		Request:     &sentry.Request{URL: "https://bms.example.com/api/v1/public/quotations/secret-token/pdf"},
	})
	require.Equal(t, "GET /api/v1/public/quotations/:token/pdf", e.Transaction)
	require.Equal(t, "https://bms.example.com/api/v1/public/quotations/:token/pdf", e.Request.URL)

	e = scrub(&sentry.Event{
		Transaction: "POST /api/v1/sales",
		Request:     &sentry.Request{URL: "https://bms.example.com/api/v1/sales"},
	})
	require.Equal(t, "POST /api/v1/sales", e.Transaction)
	require.Equal(t, "https://bms.example.com/api/v1/sales", e.Request.URL)

	e = scrub(&sentry.Event{Request: &sentry.Request{URL: "://bad\x7f"}})
	require.Empty(t, e.Request.URL)
}

func TestInitWithoutDSNSendsNothing(t *testing.T) {
	flush, err := Init(config.Config{})
	require.NoError(t, err)
	flush()
	require.False(t, Enabled())
	require.Nil(t, LogHandler())
}

func TestLogsLeaveOutTheUser(t *testing.T) {
	require.Equal(t, slog.Attr{}, withoutUser(nil, slog.String("user_id", "0b6c1d7e-0000-0000-0000-000000000000")))
	require.Equal(t, slog.Int("status", 400), withoutUser(nil, slog.Int("status", 400)))
}
