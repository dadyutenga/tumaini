// Package monitoring reports errors, traces and warnings to Sentry. It does nothing until Init is
// called with a SENTRY_DSN, so tests and servers without one send nothing.
package monitoring

import (
	"context"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	sentryfiber "github.com/getsentry/sentry-go/fiberv3"
	sentryslog "github.com/getsentry/sentry-go/slog"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"bms/internal/config"
	"bms/internal/platform/httpx"
)

// Init starts reporting when cfg.SentryDSN is set. Call the returned function before the process
// exits, so what is still buffered is sent.
func Init(cfg config.Config) (flush func(), err error) {
	if cfg.SentryDSN == "" {
		return func() {}, nil
	}
	err = sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.SentryDSN,
		Environment:      cfg.SentryEnvironment,
		Release:          cfg.SentryRelease,
		EnableTracing:    true,
		TracesSampleRate: cfg.SentryTracesSampleRate,
		// A panic with a string value is reported as a message, which has no stack unless asked.
		AttachStacktrace: true,
		DataCollection:   dataCollection(),
		BeforeSend: func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
			return scrub(event)
		},
		BeforeSendTransaction: func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
			return scrub(event)
		},
	})
	if err != nil {
		return func() {}, err
	}
	return func() { sentry.Flush(2 * time.Second) }, nil
}

// Enabled reports whether Init turned reporting on. Without it the hub holds the SDK's shared
// client that discards everything, never nil.
func Enabled() bool { return sentry.CurrentHub().Client().IsEnabled() }

// dataCollection keeps what identifies a request and drops what belongs to the person making it.
// Request bodies carry passwords, MFA codes and national ID numbers; cookies carry the refresh
// token; the address and forwarding headers say who sent it.
func dataCollection() *sentry.DataCollection {
	return &sentry.DataCollection{
		UserInfo:   sentry.Set(false),
		Cookies:    &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff},
		HTTPBodies: []sentry.BodyType{},
		HTTPHeaders: &sentry.HeaderCollectionConfig{
			Request: &sentry.KeyValueCollectionBehavior{
				Mode:  sentry.CollectionAllowList,
				Terms: []string{"Accept-Language", "Content-Type", "Host", "User-Agent", "X-Branch-Id", "X-Business-Unit"},
			},
			Response: &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff},
		},
		// Search boxes and filters put names and phone numbers in query strings.
		QueryParams: &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff},
	}
}

// scrub removes the token from a public link's path: it is the credential for that link.
func scrub(event *sentry.Event) *sentry.Event {
	if event.Request != nil && event.Request.URL != "" {
		u, err := url.Parse(event.Request.URL)
		if err != nil {
			event.Request.URL = ""
		} else {
			u.Path, u.RawPath = httpx.RedactPath(u.Path), ""
			event.Request.URL = u.String()
		}
	}
	if method, path, ok := strings.Cut(event.Transaction, " "); ok {
		event.Transaction = method + " " + httpx.RedactPath(path)
	} else {
		event.Transaction = httpx.RedactPath(event.Transaction)
	}
	return event
}

// Middleware traces each request and reports a panic with its stack. It must run inside the
// recover middleware, which turns the panic into a 500 response, and after requestid, whose id
// tags the report so it matches the API log and the id the client was shown.
func Middleware() fiber.Handler {
	trace := sentryfiber.New(sentryfiber.Options{Repanic: true})
	return func(c fiber.Ctx) error {
		hub := sentry.CurrentHub().Clone()
		hub.Scope().SetTag("request_id", requestid.FromContext(c))
		sentryfiber.SetHubOnContext(c, hub)
		// The recover middleware hands the panic to the error handler as an error; it is already reported.
		defer func() {
			if r := recover(); r != nil {
				httpx.MarkReported(c)
				panic(r)
			}
		}()
		return trace(c)
	}
}

// LogHandler sends warnings and errors to Sentry Logs, or is nil when reporting is off. Info logs
// (one per successful request) stay in the API log only.
func LogHandler() slog.Handler {
	if !Enabled() {
		return nil
	}
	return sentryslog.Option{
		LogLevel:    []slog.Level{slog.LevelWarn, slog.LevelError},
		ReplaceAttr: withoutUser,
	}.NewSentryHandler(context.Background())
}

// withoutUser keeps the user id out of Sentry, which gets no user details (see dataCollection).
// The API's own log keeps it; the request id connects the two.
func withoutUser(_ []string, a slog.Attr) slog.Attr {
	if a.Key == "user_id" {
		return slog.Attr{}
	}
	return a
}
