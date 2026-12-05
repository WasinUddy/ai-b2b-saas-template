package middleware_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/middleware"
)

func TestRequestIDGeneratesAndPropagates(t *testing.T) {
	t.Parallel()

	var logBuf strings.Builder
	log := slog.New(slog.NewTextHandler(&logBuf, nil))

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(log))
	app.Get("/ping", func(c *fiber.Ctx) error {
		fromCtx := middleware.RequestIDFromContext(c.UserContext())
		fromFiber := middleware.RequestIDFromFiber(c)
		if fromCtx == "" || fromCtx != fromFiber {
			t.Errorf("mismatched request IDs: ctx=%q fiber=%q", fromCtx, fromFiber)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})

	res, err := app.Test(httptest.NewRequest(http.MethodGet, "/ping", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer func() {
		if closeErr := res.Body.Close(); closeErr != nil {
			t.Errorf("close body: %v", closeErr)
		}
	}()

	generated := res.Header.Get(fiber.HeaderXRequestID)
	if generated == "" {
		t.Fatal("expected generated X-Request-Id header")
	}
	if !strings.Contains(logBuf.String(), "request_id="+generated) {
		t.Fatalf("log %q missing request_id=%s", logBuf.String(), generated)
	}
}

func TestRequestIDPreservesValidHeaderAndReplacesUnsafeHeader(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(slog.New(slog.DiscardHandler)))
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	validReq := httptest.NewRequest(http.MethodGet, "/ping", nil)
	validReq.Header.Set(fiber.HeaderXRequestID, "req_trace-2026.01:abc")
	validRes, err := app.Test(validReq)
	if err != nil {
		t.Fatalf("valid Test() error = %v", err)
	}
	defer func() {
		if closeErr := validRes.Body.Close(); closeErr != nil {
			t.Errorf("close body: %v", closeErr)
		}
	}()
	if got := validRes.Header.Get(fiber.HeaderXRequestID); got != "req_trace-2026.01:abc" {
		t.Fatalf("X-Request-Id = %q, want req_trace-2026.01:abc", got)
	}

	unsafeReq := httptest.NewRequest(http.MethodGet, "/ping", nil)
	unsafeReq.Header.Set(fiber.HeaderXRequestID, "bad value with spaces!")
	unsafeRes, err := app.Test(unsafeReq)
	if err != nil {
		t.Fatalf("unsafe Test() error = %v", err)
	}
	defer func() {
		if closeErr := unsafeRes.Body.Close(); closeErr != nil {
			t.Errorf("close body: %v", closeErr)
		}
	}()
	if got := unsafeRes.Header.Get(fiber.HeaderXRequestID); got == "" || got == "bad value with spaces!" {
		t.Fatalf("unsafe X-Request-Id was not replaced: %q", got)
	}
}
