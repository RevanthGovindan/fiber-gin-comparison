package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/pprof"

	"fiber-go/handlers"
	"fiber-go/store"
)

func main() {
	app := fiber.New(fiber.Config{
		Immutable: true, // important for perf
	})

	app.Use(logger.New())
	app.Use(pprof.New())

	memStore := store.NewMemoryStore()

	app.Post("/login", handlers.Login)
	app.Get("/users/:id", handlers.GetUser(memStore))
	app.Post("/orders", handlers.CreateOrder(memStore))

	log.Fatal(app.Listen(":3000"))
}
