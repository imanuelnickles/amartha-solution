package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rh RouteHandler) http.Handler {
	r := gin.New()
	r.Use(gin.Recovery())
	router := r.Group("v1")

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}
