package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func userIDFromCtx(c *fiber.Ctx) (uuid.UUID, error) {
	raw := c.Locals("user_id")
	if raw == nil {
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized)
	}

	switch v := raw.(type) {
	case string:
		if v == "" {
			return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized)
		}
		id, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized)
		}
		return id, nil
	case uuid.UUID:
		if v == uuid.Nil {
			return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized)
		}
		return v, nil
	default:
		return uuid.Nil, fiber.NewError(fiber.StatusUnauthorized)
	}
}
