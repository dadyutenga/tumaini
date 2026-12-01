package monitoring

import (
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
