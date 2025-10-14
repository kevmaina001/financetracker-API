package handlers

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/example/financetracker/internal/models"
)

type TransactionsHandler struct {
	DB *gorm.DB
}

type createTxReq struct {
	Sender   string  `json:"sender"`
	Amount   float64 `json:"amount"`
	Category string  `json:"category"`
	Type     string  `json:"type"`
	Date     string  `json:"date"`
	Message  string  `json:"message"`
}

type updateCategoryReq struct {
	Category string `json:"category"`
}

type monthlyStat struct {
	Month   time.Time
	Income  float64
	Expense float64
}

func (h *TransactionsHandler) Create(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var req createTxReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	tType := strings.ToLower(strings.TrimSpace(req.Type))
	if tType != "income" && tType != "expense" {
		return fiber.NewError(fiber.StatusBadRequest, "type must be income or expense")
	}

	if req.Amount == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "amount must be non-zero")
	}

	parsedDate, err := parseISODate(req.Date)
	if err != nil || parsedDate.IsZero() {
		return fiber.NewError(fiber.StatusBadRequest, "date must be ISO8601 format")
	}

	tx := models.Transaction{
		ID:        uuid.New(),
		UserID:    userID,
		Sender:    strings.TrimSpace(req.Sender),
		Amount:    req.Amount,
		Category:  strings.TrimSpace(req.Category),
		Type:      tType,
		Date:      parsedDate,
		Message:   strings.TrimSpace(req.Message),
		CreatedAt: time.Now().UTC(),
	}

	if err := h.DB.Create(&tx).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to save transaction")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": tx.ID, "status": "saved"})
}

func (h *TransactionsHandler) List(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var transactions []models.Transaction
	if err := h.DB.Where("user_id = ?", userID).Order("date desc").Find(&transactions).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load transactions")
	}

	return c.JSON(transactions)
}

func (h *TransactionsHandler) Stats(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	var rows []monthlyStat
	query := h.DB.Table("transactions").Select(
		"date_trunc('month', date) as month, " +
		"SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END) as income, " +
		"SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END) as expense",
	).Where("user_id = ?", userID).Group("month").Order("month DESC")
	if err := query.Scan(&rows).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to calculate stats")
	}

	monthly := make([]fiber.Map, 0, len(rows))
	var totalIncome, totalExpense float64
	for _, row := range rows {
		net := row.Income - row.Expense
		monthly = append(monthly, fiber.Map{
			"month":   row.Month.Format("2006-01"),
			"income":  row.Income,
			"expense": row.Expense,
			"net":     net,
		})
		totalIncome += row.Income
		totalExpense += row.Expense
	}

	return c.JSON(fiber.Map{
		"monthly": monthly,
		"totals": fiber.Map{
			"income":  totalIncome,
			"expense": totalExpense,
			"net":     totalIncome - totalExpense,
		},
	})
}

func (h *TransactionsHandler) UpdateCategory(c *fiber.Ctx) error {
	userID, err := userIDFromCtx(c)
	if err != nil {
		return err
	}

	idParam := c.Params("id")
	if idParam == "" {
		return fiber.NewError(fiber.StatusBadRequest, "id is required")
	}

	txID, err := uuid.Parse(idParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	var body updateCategoryReq
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid payload")
	}

	category := strings.TrimSpace(body.Category)
	if category == "" {
		return fiber.NewError(fiber.StatusBadRequest, "category is required")
	}

	var tx models.Transaction
	if err := h.DB.Where("id = ? AND user_id = ?", txID, userID).First(&tx).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "transaction not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "failed to load transaction")
	}

	tx.Category = category
	if err := h.DB.Save(&tx).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to update category")
	}

	return c.SendStatus(fiber.StatusNoContent)
}



