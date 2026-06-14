package routes

import (
	"Order-Service/controller"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {

	router.GET("/health", controller.HealthController)

	router.POST("/order", controller.CreateOrderController)
}
