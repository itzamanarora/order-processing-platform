package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HealthController(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"service": "order-service",
		"status":  "healthy",
		"version": "1.0.0",
	})
}
