package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"

	"bms/internal/platform/httpx"
)

// TestRequestLoggerWarnsOnRefusedRequests checks which failures reach Sentry Logs (warn and
// above) and that they say why, without the values the client sent.
func TestRequestLoggerWarnsOnRefusedRequests(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	a := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	a.Use(RequestLogger())
	a.Get("/ok", func(c fiber.Ctx) error { return c.SendString("ok") })
	a.Get("/bad", func(fiber.Ctx) error { return httpx.BadRequest("branch_required", "Choose a branch first") })
	a.Get("/invalid", func(fiber.Ctx) error {
		return &httpx.Error{Status: fiber.StatusUnprocessableEntity, Code: "validation_failed", Message: "Check the highlighted fields",
			Fields: map[string]string{"phone": "e164", "name": "required"}}
	})
	a.Get("/fiber", func(fiber.Ctx) error {
		return fiber.NewError(fiber.StatusRequestEntityTooLarge, "Request Entity Too Large")
	})
	a.Get("/signed-out", func(fiber.Ctx) error { return httpx.Unauthorized("unauthenticated", "Sign in") })
	a.Get("/missing", func(fiber.Ctx) error { return httpx.NotFound("not_found", "Not found") })
	a.Get("/boom", func(fiber.Ctx) error { return errors.New("db down") })

	cases := []struct {
		path, level, code, message, fields string
		status                             int
	}{
		{"/ok", "INFO", "", "", "", 200},
		{"/bad", "WARN", "branch_required", "Choose a branch first", "", 400},
		{"/invalid", "WARN", "validation_failed", "Check the highlighted fields", "name=required,phone=e164", 422},
		{"/fiber", "WARN", "http_error", "Request Entity Too Large", "", 413},
		{"/signed-out", "INFO", "", "", "", 401},
		{"/missing", "INFO", "", "", "", 404},
		// An unexpected error is logged and reported by the error handler; the client only sees internal_error.
		{"/boom", "WARN", "", "", "", 500},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			buf.Reset()
			resp, err := a.Test(httptest.NewRequest(fiber.MethodGet, tc.path, nil))
			require.NoError(t, err)
			require.Equal(t, tc.status, resp.StatusCode)

			var entry map[string]any
			for _, line := range bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n")) {
				var e map[string]any
				require.NoError(t, json.Unmarshal(line, &e))
				if e["msg"] == "request" {
					entry = e
				}
			}
			require.NotNil(t, entry, "no request log in %s", buf.String())
			require.Equal(t, tc.level, entry["level"])
			require.EqualValues(t, tc.status, entry["status"])
			for key, want := range map[string]string{"code": tc.code, "message": tc.message, "fields": tc.fields} {
				if want == "" {
					require.NotContains(t, entry, key)
				} else {
					require.Equal(t, want, entry[key])
				}
			}
		})
	}
}
