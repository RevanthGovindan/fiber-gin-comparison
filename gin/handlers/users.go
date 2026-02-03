package handlers

import (
	"net/http"

	"go-web-perf/gin/store"

	"github.com/gin-gonic/gin"
)

func GetUser(store *store.MemoryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		user, ok := store.GetUser(id)
		if !ok {
			c.Status(http.StatusNotFound)
			return
		}

		c.JSON(http.StatusOK, user)
	}
}
