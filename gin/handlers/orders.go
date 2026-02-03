package handlers

import (
	"net/http"
	"strconv"

	"go-web-perf/gin/models"
	"go-web-perf/gin/store"

	"github.com/gin-gonic/gin"
)

type CreateOrderRequest struct {
	UserID string  `json:"user_id"`
	Amount float64 `json:"amount"`
}

func CreateOrder(store *store.MemoryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateOrderRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}

		order := models.Order{
			ID:     strconv.Itoa(len(req.UserID) + 1000),
			UserID: req.UserID,
			Amount: req.Amount,
		}

		store.CreateOrder(order)
		c.JSON(http.StatusOK, order)
	}
}
