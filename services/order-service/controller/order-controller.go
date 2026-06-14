package controller

import (
	"Order-Service/models"
	"Order-Service/service"
	"Order-Service/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateOrderController(ctx *gin.Context) {
	var order models.Order

	// 1. Controller parser the incoming JSON request
	if err := ctx.ShouldBindJSON(&order); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid Reques",
		})
		return
	}

	// 2. Controller passes pure data to the service layer

	if err := service.CreateOrderService(&order); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create order",
		})
	}

	// 3. Controller sends the sucess response
	utils.Success(ctx, order)
}
