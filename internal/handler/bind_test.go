package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type sampleRequest struct {
	CheckInDate  string `json:"checkInDate" validate:"required"`
	GuestCount   int    `json:"guestCount,omitempty" validate:"omitempty,min=1"`
	ContactEmail string `json:"contactEmail,omitempty" validate:"omitempty,email"`
}

type sampleParams struct {
	PageSize int `query:"pageSize" validate:"required,min=1"`
}

type samplePathParams struct {
	BookingID string `params:"bookingId" validate:"required,min=3"`
}

type sampleNumericPathParams struct {
	Sequence int `params:"sequence" validate:"required,min=1"`
}

type untaggedInput struct {
	RawToken string `validate:"required"`
}

func TestBindJSONFieldError(t *testing.T) {
	t.Parallel()

	app := fiber.New(fiber.Config{ErrorHandler: NewErrorHandler(discardLog())})
	app.Post("/bookings", func(c *fiber.Ctx) error {
		var req sampleRequest
		if err := bindJSON(c, &req); err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, req)
	})
	body := strings.NewReader(`{"guestCount":-1,"contactEmail":"bad-email"}`)
	req := httptest.NewRequest(http.MethodPost, "/bookings", body)
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("Test() error = %v", err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", res.StatusCode)
	}
	payload := decodeError(t, res)
	if payload.Error.Code != "INVALID_ARGUMENT" {
		t.Fatalf("code = %q", payload.Error.Code)
	}
	if len(payload.Error.Details) != 3 {
		t.Fatalf("details = %#v, want 3 validation errors", payload.Error.Details)
	}
}

func TestBindJSONSuccessAndMalformedBody(t *testing.T) {
	t.Parallel()

	app := fiber.New(fiber.Config{ErrorHandler: NewErrorHandler(discardLog())})
	app.Post("/bookings", func(c *fiber.Ctx) error {
		var req sampleRequest
		if err := bindJSON(c, &req); err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, req)
	})

	okReq := httptest.NewRequest(http.MethodPost, "/bookings", strings.NewReader(`{"checkInDate":"2026-12-01","guestCount":2}`))
	okReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	okRes, err := app.Test(okReq)
	if err != nil {
		t.Fatalf("valid Test() error = %v", err)
	}
	if okRes.StatusCode != http.StatusCreated {
		t.Fatalf("valid status = %d, want 201", okRes.StatusCode)
	}
	_ = readAll(t, okRes)

	badReq := httptest.NewRequest(http.MethodPost, "/bookings", strings.NewReader(`{"checkInDate":`))
	badReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	badRes, err := app.Test(badReq)
	if err != nil {
		t.Fatalf("malformed Test() error = %v", err)
	}
	if badRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed status = %d, want 400", badRes.StatusCode)
	}
	payload := decodeError(t, badRes)
	if payload.Error.Code != "INVALID_ARGUMENT" || len(payload.Error.Details) != 0 {
		t.Fatalf("malformed error = %#v", payload.Error)
	}
}

func TestBindQuery(t *testing.T) {
	t.Parallel()

	app := fiber.New(fiber.Config{ErrorHandler: NewErrorHandler(discardLog())})
	app.Get("/bookings", func(c *fiber.Ctx) error {
		var params sampleParams
		if err := bindQuery(c, &params); err != nil {
			return err
		}
		return noContent(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/bookings?pageSize=20", nil)
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("Test() error = %v", err)
	}
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", res.StatusCode)
	}
	_ = readAll(t, res)

	badTypeRes, err := app.Test(httptest.NewRequest(http.MethodGet, "/bookings?pageSize=abc", nil))
	if err != nil {
		t.Fatalf("bad type Test() error = %v", err)
	}
	if badTypeRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad type status = %d, want 400", badTypeRes.StatusCode)
	}
	_ = decodeError(t, badTypeRes)

	missingRes, err := app.Test(httptest.NewRequest(http.MethodGet, "/bookings", nil))
	if err != nil {
		t.Fatalf("missing query Test() error = %v", err)
	}
	if missingRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing query status = %d, want 400", missingRes.StatusCode)
	}
	payload := decodeError(t, missingRes)
	if len(payload.Error.Details) != 1 || payload.Error.Details[0].Field != "pageSize" {
		t.Fatalf("missing query details = %#v", payload.Error.Details)
	}
}

func TestBindParams(t *testing.T) {
	t.Parallel()

	app := fiber.New(fiber.Config{ErrorHandler: NewErrorHandler(discardLog())})
	app.Get("/bookings/:bookingId", func(c *fiber.Ctx) error {
		var params samplePathParams
		if err := bindParams(c, &params); err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, params)
	})

	okRes, err := app.Test(httptest.NewRequest(http.MethodGet, "/bookings/bk-42", nil))
	if err != nil {
		t.Fatalf("valid Test() error = %v", err)
	}
	if okRes.StatusCode != http.StatusOK {
		t.Fatalf("valid status = %d, want 200", okRes.StatusCode)
	}
	_ = readAll(t, okRes)

	shortRes, err := app.Test(httptest.NewRequest(http.MethodGet, "/bookings/ab", nil))
	if err != nil {
		t.Fatalf("validation Test() error = %v", err)
	}
	if shortRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("validation status = %d, want 400", shortRes.StatusCode)
	}
	payload := decodeError(t, shortRes)
	if len(payload.Error.Details) != 1 || payload.Error.Details[0].Field != "bookingId" {
		t.Fatalf("validation details = %#v, want bookingId", payload.Error.Details)
	}

	app.Get("/sequences/:sequence", func(c *fiber.Ctx) error {
		var params sampleNumericPathParams
		if bindErr := bindParams(c, &params); bindErr != nil {
			return bindErr
		}
		return noContent(c)
	})
	badTypeRes, err := app.Test(httptest.NewRequest(http.MethodGet, "/sequences/not-int", nil))
	if err != nil {
		t.Fatalf("bad type Test() error = %v", err)
	}
	if badTypeRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad type status = %d, want 400", badTypeRes.StatusCode)
	}
	_ = decodeError(t, badTypeRes)
}

func TestValidateInputUntaggedStructField(t *testing.T) {
	t.Parallel()

	err := validateInput(&untaggedInput{})
	if err == nil {
		t.Fatal("validateInput() = nil, want validation error")
	}
	_, resp := errorResponse(err)
	if len(resp.Error.Details) != 1 || resp.Error.Details[0].Field != "RawToken" {
		t.Fatalf("details = %#v, want RawToken", resp.Error.Details)
	}
}

func decodeError(t *testing.T, res *http.Response) ErrorResponse {
	t.Helper()
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var payload ErrorResponse
	if decodeErr := unmarshalJSON(raw, &payload); decodeErr != nil {
		t.Fatalf("decode %s: %v", raw, decodeErr)
	}
	return payload
}
