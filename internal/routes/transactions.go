package routes

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/example/financetracker/internal/handlers"
)

func mountTransactions(g fiber.Router, db *gorm.DB) {
	h := &handlers.TransactionsHandler{DB: db}
	g.Post("/", h.Create)
	g.Get("/", h.List)
	g.Get("/stats", h.Stats)
	g.Put("/:id/category", h.UpdateCategory)
}
