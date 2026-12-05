package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRouterSetsSecurityHeadersCORSAndRequestIDCorrelation(t *testing.T) {
	t.Parallel()

	var logs strings.Builder
	log := textLog(&logs)
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          NewErrorHandler(log),
	})
	Register(app, Dependencies{
		Health:           &HealthHandler{health: fakeHealth{err: errors.New("sqlite locked")}},
		Log:              log,
		CORSAllowOrigins: "https://app.example.com",
	})

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	req.Header.Set("Origin", "https://app.example.com")
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("Test() error = %v", err)
	}
	raw := readAll(t, res)

	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", res.StatusCode)
	}
	if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := res.Header.Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q, want SAMEORIGIN", got)
	}
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want https://app.example.com", got)
	}

	headerID := res.Header.Get(fiber.HeaderXRequestID)
	if headerID == "" {
		t.Fatal("expected X-Request-Id response header")
	}

	var payload ErrorResponse
	if decodeErr := json.Unmarshal(raw, &payload); decodeErr != nil {
		t.Fatalf("decode ErrorResponse: %v", decodeErr)
	}
	if payload.Error.RequestID != headerID {
		t.Fatalf("body requestId = %q, want %q", payload.Error.RequestID, headerID)
	}
	if !strings.Contains(logs.String(), "request_id="+headerID) {
		t.Fatalf("logs %q missing request_id=%s", logs.String(), headerID)
	}
}
