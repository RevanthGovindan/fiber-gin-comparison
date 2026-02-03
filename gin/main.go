package main

import (
	"net/http"
	_ "net/http/pprof"

	"github.com/gin-gonic/gin"

	"go-web-perf/gin/handlers"
	"go-web-perf/gin/store"
)

func main() {
	// IMPORTANT: release mode for performance
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	// Minimal middleware (fair comparison)
	r.Use(gin.Recovery())

	memStore := store.NewMemoryStore()

	r.POST("/login", handlers.Login)
	r.GET("/users/:id", handlers.GetUser(memStore))
	r.POST("/orders", handlers.CreateOrder(memStore))

	// pprof (same as Fiber)
	go func() {
		http.ListenAndServe(":6060", nil)
	}()

	r.Run(":3000")
}
