package handler

import (
	"encoding/base64"
	"errors"
	"testing"
)

func TestClampPageSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   int
		want int
	}{
		{name: "zero uses default", in: 0, want: defaultPageSize},
		{name: "negative uses default", in: -3, want: defaultPageSize},
		{name: "within range", in: 50, want: 50},
		{name: "at max", in: maxPageSize, want: maxPageSize},
		{name: "above max clamps", in: 500, want: maxPageSize},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := clampPageSize(tt.in); got != tt.want {
				t.Fatalf("clampPageSize(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestEncodePageToken(t *testing.T) {
	t.Parallel()

	if emptyToken := encodePageToken("createdAt", ""); emptyToken != "" {
		t.Fatalf("empty id token = %q, want empty", emptyToken)
	}
	token := encodePageToken("2026-12-04T00:00:00Z", "booking:1")
	if token == "" {
		t.Fatal("encodePageToken() = empty, want token")
	}
	sortVal, id, err := decodePageToken(token)
	if err != nil {
		t.Fatalf("decodePageToken() error = %v", err)
	}
	if sortVal != "2026-12-04T00:00:00Z" || id != "booking:1" {
		t.Fatalf("round trip = (%q, %q), want (2026-12-04T00:00:00Z, booking:1)", sortVal, id)
	}
}

func TestDecodePageTokenEmpty(t *testing.T) {
	t.Parallel()

	sortVal, id, err := decodePageToken("")
	if err != nil {
		t.Fatalf("decodePageToken() error = %v", err)
	}
	if sortVal != "" || id != "" {
		t.Fatalf("decode empty = (%q, %q), want empty", sortVal, id)
	}
}

func TestDecodePageTokenInvalid(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		token string
	}{
		{name: "bad base64", token: "!!!"},
		{name: "missing colon", token: base64.RawURLEncoding.EncodeToString([]byte("raw"))},
		{name: "bad length", token: base64.RawURLEncoding.EncodeToString([]byte("abc:x:id"))},
		{name: "short payload", token: base64.RawURLEncoding.EncodeToString([]byte("10:x:id"))},
		{name: "missing separator", token: base64.RawURLEncoding.EncodeToString([]byte("1:xxid"))},
		{name: "missing id", token: base64.RawURLEncoding.EncodeToString([]byte("9:createdAt:"))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertInvalidPageToken(t, tc.token)
		})
	}
}

func assertInvalidPageToken(t *testing.T, token string) {
	t.Helper()
	_, _, err := decodePageToken(token)
	if err == nil {
		t.Fatal("decodePageToken() = nil, want error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.Code != "INVALID_ARGUMENT" {
		t.Fatalf("code = %q, want INVALID_ARGUMENT", apiErr.Code)
	}
	if len(apiErr.Details) != 1 {
		t.Fatalf("details = %#v, want one detail", apiErr.Details)
	}
	if apiErr.Details[0].Field != "pageToken" || apiErr.Details[0].Reason != "is invalid" {
		t.Fatalf("detail = %#v, want pageToken invalid", apiErr.Details[0])
	}
}
