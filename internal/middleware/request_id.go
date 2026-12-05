package middleware

import (
	"context"
	"crypto/rand"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const maxRequestIDLen = 128

type requestIDKey struct{}

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := strings.TrimSpace(c.Get(fiber.HeaderXRequestID))
		if !isSafeRequestID(id) {
			id = strings.ToLower(rand.Text())
		}
		c.Locals(requestIDKey{}, id)
		c.Set(fiber.HeaderXRequestID, id)
		c.SetUserContext(context.WithValue(c.UserContext(), requestIDKey{}, id))
		return c.Next()
	}
}

func RequestIDFromFiber(c *fiber.Ctx) string {
	if c == nil {
		return ""
	}
	if id, ok := c.Locals(requestIDKey{}).(string); ok && id != "" {
		return id
	}
	return RequestIDFromContext(c.UserContext())
}

func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, ok := ctx.Value(requestIDKey{}).(string)
	if !ok {
		return ""
	}
	return id
}

func isSafeRequestID(raw string) bool {
	if len(raw) == 0 || len(raw) > maxRequestIDLen {
		return false
	}
	for i := range len(raw) {
		if !isSafeRequestIDByte(raw[i]) {
			return false
		}
	}
	return true
}

func isSafeRequestIDByte(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z':
		return true
	case b >= 'A' && b <= 'Z':
		return true
	case b >= '0' && b <= '9':
		return true
	case b == '-', b == '_', b == '.', b == ':':
		return true
	default:
		return false
	}
}
