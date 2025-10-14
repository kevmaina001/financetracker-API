package routes

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/example/financetracker/internal/handlers"
)

func mountMisc(r fiber.Router, db *gorm.DB) {
	h := &handlers.FinanceHandler{DB: db}

	cats := r.Group("/categories")
	cats.Get("/", h.ListCategories)
	cats.Post("/", h.CreateCategory)

	goals := r.Group("/goals")
	goals.Get("/", h.ListGoals)
	goals.Post("/", h.CreateGoal)

	budgets := r.Group("/budgets")
	budgets.Get("/", h.ListBudgets)
	budgets.Post("/", h.CreateBudget)

	reports := r.Group("/reports")
	reports.Get("/csv", h.ReportCSV)
	reports.Get("/pdf", h.ReportPDF)

	premium := r.Group("/premium")
	premium.Get("/status", h.PremiumStatus)
	premium.Post("/validate", h.PremiumValidate)
}
