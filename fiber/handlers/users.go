package handlers

import (
	"fiber-go/store"

	"github.com/gofiber/fiber/v3"
)

func burnCPU(iter int) {
	x := 0
	for i := 0; i < iter; i++ {
		x += i
	}
	_ = x
}

func GetUser(store *store.MemoryStore) fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Params("id")

		user, ok := store.GetUser(id)
		if !ok {
			return fiber.ErrNotFound
		}
		burnCPU(50_000)

		return c.JSON(user)
	}
}
