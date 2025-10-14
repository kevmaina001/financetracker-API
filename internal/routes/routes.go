package routes

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/example/financetracker/internal/config"
	"github.com/example/financetracker/internal/middleware"
)

func Register(app *fiber.App, cfg config.Config, db *gorm.DB) {
	app.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })

	auth := app.Group("/auth")
	mountAuth(auth, cfg, db)

	protected := app.Group("", middleware.JWTGuard(cfg.JWTSecret))

	mountTransactions(protected.Group("/transactions"), db)
	mountMisc(protected, db)
}
