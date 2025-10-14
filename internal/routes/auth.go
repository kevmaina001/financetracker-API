package routes

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/example/financetracker/internal/config"
	"github.com/example/financetracker/internal/handlers"
	"github.com/example/financetracker/internal/middleware"
)

func mountAuth(g fiber.Router, cfg config.Config, db *gorm.DB) {
	h := &handlers.AuthHandler{DB: db, Cfg: cfg}

	g.Post("/register", h.Register)
	g.Post("/login", h.Login)

	secure := g.Group("", middleware.JWTGuard(cfg.JWTSecret))
	secure.Get("/profile", h.Profile)
}
