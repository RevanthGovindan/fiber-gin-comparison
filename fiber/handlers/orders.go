package handlers

import (
	"strconv"

	"fiber-go/models"
	"fiber-go/store"

	"github.com/gofiber/fiber/v3"
)

type CreateOrderRequest struct {
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
}

func CreateOrder(store *store.MemoryStore) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req CreateOrderRequest
		if err := c.Bind().Body(&req); err != nil {
			return fiber.ErrBadRequest
		}

		order := models.Order{
			ID:     strconv.Itoa(len(req.UserID) + 1000), // deterministic
			UserID: req.UserID,
			Amount: req.Amount,
		}

		store.CreateOrder(order)

		return c.JSON(order)
	}
}
