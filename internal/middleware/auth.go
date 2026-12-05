package middleware

import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/model"
)

type authClaimsContextKey struct{}

type TokenVerifier interface {
	VerifyToken(ctx context.Context, token string) (model.AuthClaims, error)
}

func RequireAuth(verifier TokenVerifier, enabled bool) fiber.Handler {
	if !enabled {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}
	return func(c *fiber.Ctx) error {
		if verifier == nil {
			return fmt.Errorf("auth verifier not configured: %w", model.ErrInvalidToken)
		}
		token, ok := bearerToken(c.Get(fiber.HeaderAuthorization))
		if !ok {
			return fmt.Errorf("authorization header: %w", model.ErrInvalidToken)
		}
		claims, err := verifier.VerifyToken(c.UserContext(), token)
		if err != nil {
			return fmt.Errorf("verify bearer token: %w", err)
		}
		c.Locals(authClaimsContextKey{}, claims)
		return c.Next()
	}
}

func AuthClaims(c *fiber.Ctx) (model.AuthClaims, bool) {
	claims, ok := c.Locals(authClaimsContextKey{}).(model.AuthClaims)
	return claims, ok
}

func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(strings.TrimSpace(header), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	return token, true
}
