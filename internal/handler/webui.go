package handler

import (
	"path"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

func registerWebUI(app *fiber.App, dir string) {
	index := filepath.Join(dir, "index.html")
	app.Static("/", dir, fiber.Static{Index: "index.html"})
	app.Use(func(c *fiber.Ctx) error {
		if (c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead) || path.Ext(c.Path()) != "" {
			return c.Next()
		}
		return c.SendFile(index)
	})
}
