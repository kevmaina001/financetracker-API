package handlers

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"
	"gorm.io/gorm"

	"github.com/example/financetracker/internal/models"
)

type FinanceHandler struct {
	DB *gorm.DB
}

type nameReq struct {
	Name string `json:"name"`
}

type goalReq struct {
	Title         string  `json:"title"`
	TargetAmount  float64 `json:"target_amount"`
	CurrentAmount float64 `json:"current_amount"`
	Deadline      string  `json:"deadline"`
}

type budgetReq struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type premiumReq struct {
	SubscriptionKey string `json:"subscription_key"`
}

func (h *FinanceHandler) ListCategories(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var categories []models.Category
	if err := h.DB.Where("user_id = ?", userID).Order("name asc").Find(&categories).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load categories")
	}

	return c.JSON(categories)
}

func (h *FinanceHandler) CreateCategory(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var req nameReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return fiber.NewError(fiber.StatusBadRequest, "name is required")
	}

	cat := models.Category{ID: uuid.New(), UserID: userID, Name: name}
	if err := h.DB.Create(&cat).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create category")
	}

	return c.Status(fiber.StatusCreated).JSON(cat)
}

func (h *FinanceHandler) ListGoals(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var goals []models.Goal
	if err := h.DB.Where("user_id = ?", userID).Order("deadline asc").Find(&goals).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load goals")
	}

	return c.JSON(goals)
}

func (h *FinanceHandler) CreateGoal(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var req goalReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	title := strings.TrimSpace(req.Title)
	if title == "" || req.TargetAmount <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "title and positive target_amount are required")
	}

	var deadline time.Time
	if req.Deadline != "" {
		deadline, err = parseISODate(req.Deadline)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "deadline must be ISO date")
		}
	}

	goal := models.Goal{
		ID:            uuid.New(),
		UserID:        userID,
		Title:         title,
		TargetAmount:  req.TargetAmount,
		CurrentAmount: req.CurrentAmount,
		Deadline:      deadline,
	}

	if err := h.DB.Create(&goal).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create goal")
	}

	return c.Status(fiber.StatusCreated).JSON(goal)
}

func (h *FinanceHandler) ListBudgets(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var budgets []models.Budget
	if err := h.DB.Where("user_id = ?", userID).Find(&budgets).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load budgets")
	}

	return c.JSON(budgets)
}

func (h *FinanceHandler) CreateBudget(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var req budgetReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	category := strings.TrimSpace(req.Category)
	if category == "" || req.Limit <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "category and positive limit are required")
	}

	budget := models.Budget{ID: uuid.New(), UserID: userID, Category: category, Limit: req.Limit}
	if err := h.DB.Create(&budget).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create budget")
	}

	return c.Status(fiber.StatusCreated).JSON(budget)
}

func (h *FinanceHandler) PremiumStatus(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var user models.User
	if err := h.DB.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "user not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load premium status")
	}

	return c.JSON(fiber.Map{"is_premium": user.IsPremium})
}

func (h *FinanceHandler) PremiumValidate(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var req premiumReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	if strings.TrimSpace(req.SubscriptionKey) == "" {
		return fiber.NewError(fiber.StatusBadRequest, "subscription_key is required")
	}

	if err := h.DB.Model(&models.User{}).Where("id = ?", userID).Update("is_premium", true).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to validate premium")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *FinanceHandler) ReportCSV(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var txs []models.Transaction
	if err := h.DB.Where("user_id = ?", userID).Order("date asc").Find(&txs).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load transactions")
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Write([]string{"id", "date", "sender", "type", "category", "amount", "message"})
	for _, tx := range txs {
		writer.Write([]string{
			tx.ID.String(),
			tx.Date.UTC().Format(time.RFC3339),
			tx.Sender,
			tx.Type,
			tx.Category,
			fmt.Sprintf("%.2f", tx.Amount),
			tx.Message,
		})
	}
	writer.Flush()

	if err := writer.Error(); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate csv")
	}

	filename := fmt.Sprintf("transactions_%s.csv", time.Now().UTC().Format("20060102"))
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	return c.Send(buf.Bytes())
}

func (h *FinanceHandler) ReportPDF(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var txs []models.Transaction
	if err := h.DB.Where("user_id = ?", userID).Order("date asc").Find(&txs).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load transactions")
	}

	var income, expense float64
	for _, tx := range txs {
		switch strings.ToLower(tx.Type) {
		case "income":
			income += tx.Amount
		case "expense":
			expense += tx.Amount
		}
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("Finance Tracker Report", false)
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 12, "Finance Tracker Summary")
	pdf.Ln(12)

	now := time.Now().UTC().Format(time.RFC1123)
	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 8, fmt.Sprintf("Generated: %s", now), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Total Income: %.2f", income), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Total Expense: %.2f", expense), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Net: %.2f", income-expense), "", 1, "L", false, 0, "")

	if len(txs) > 0 {
		pdf.Ln(6)
		pdf.SetFont("Arial", "B", 12)
		pdf.CellFormat(40, 8, "Date", "1", 0, "L", false, 0, "")
		pdf.CellFormat(35, 8, "Sender", "1", 0, "L", false, 0, "")
		pdf.CellFormat(25, 8, "Type", "1", 0, "L", false, 0, "")
		pdf.CellFormat(35, 8, "Category", "1", 0, "L", false, 0, "")
		pdf.CellFormat(30, 8, "Amount", "1", 0, "R", false, 0, "")
		pdf.CellFormat(0, 8, "Message", "1", 1, "L", false, 0, "")

		pdf.SetFont("Arial", "", 11)
		maxRows := len(txs)
		if maxRows > 40 {
			maxRows = 40 // keep pdf concise
		}
		for i := 0; i < maxRows; i++ {
			tx := txs[i]
			pdf.CellFormat(40, 8, tx.Date.UTC().Format("2006-01-02"), "1", 0, "L", false, 0, "")
			pdf.CellFormat(35, 8, truncate(tx.Sender, 14), "1", 0, "L", false, 0, "")
			pdf.CellFormat(25, 8, titleCase(tx.Type), "1", 0, "L", false, 0, "")
			pdf.CellFormat(35, 8, truncate(tx.Category, 14), "1", 0, "L", false, 0, "")
			pdf.CellFormat(30, 8, fmt.Sprintf("%.2f", tx.Amount), "1", 0, "R", false, 0, "")
			pdf.CellFormat(0, 8, truncate(tx.Message, 40), "1", 1, "L", false, 0, "")
		}

		if len(txs) > maxRows {
			pdf.CellFormat(0, 8, fmt.Sprintf("... %d more transactions", len(txs)-maxRows), "1", 1, "C", false, 0, "")
		}
	} else {
		pdf.Ln(6)
		pdf.CellFormat(0, 8, "No transactions recorded yet.", "", 1, "L", false, 0, "")
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate pdf")
	}

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "attachment; filename=finance_report.pdf")
	return c.Send(buf.Bytes())
}

func parseISODate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, nil
	}

	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}

	return time.Parse("2006-01-02", value)
}

func titleCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	runes := []rune(strings.ToLower(s))
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes)
}

func truncate(s string, length int) string {
	s = strings.TrimSpace(s)
	if len(s) <= length {
		return s
	}
	if length <= 3 {
		return s[:length]
	}
	return s[:length-3] + "..."
}







