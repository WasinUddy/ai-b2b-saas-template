package handler

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/wasinuddy/ai-b2b-saas-template/internal/middleware"
)

type Dependencies struct {
	Health           *HealthHandler
	AuthGuard        fiber.Handler
	Log              *slog.Logger
	WebUIDir         string
	CORSAllowOrigins string
}

func Register(app *fiber.App, deps Dependencies) {
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(deps.Log))
	app.Use(fiberrecover.New())
	app.Use(helmet.New(helmet.Config{
		CrossOriginEmbedderPolicy: "unsafe-none",
	}))
	if deps.CORSAllowOrigins != "" {
		app.Use(cors.New(cors.Config{
			AllowOrigins:  deps.CORSAllowOrigins,
			ExposeHeaders: fiber.HeaderXRequestID,
		}))
	}

	app.Get("/healthz", deps.Health.Live)
	app.Get("/readyz", deps.Health.Ready)

	if deps.AuthGuard != nil {
		app.Group("/api/v1", deps.AuthGuard)
	}

	app.Use("/api", notFound)
	if deps.WebUIDir != "" {
		registerWebUI(app, deps.WebUIDir)
	}
	app.Use(notFound)
}

func notFound(_ *fiber.Ctx) error {
	return fiber.NewError(fiber.StatusNotFound, "not found")
}
