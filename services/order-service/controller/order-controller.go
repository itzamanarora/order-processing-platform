package controller

import (
	"Order-Service/dto"
	"Order-Service/service"
	"Order-Service/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateOrderController(ctx *gin.Context) {
	var createOrder dto.CreateOrderDTO

	// 1. Controller parser the incoming JSON request
	if err := ctx.ShouldBindJSON(&createOrder); err != nil {
		appErr := utils.NewError(http.StatusBadRequest, "Invalid Request Body", err)
		utils.Error(ctx, appErr)
		return
	}

	// 2. Controller passes pure data to the service layer

	savedOrder, err := service.CreateOrderService(&createOrder)
	if err != nil {
		appErr := utils.NewError(http.StatusInternalServerError, "Failed to create order", err)
		utils.Error(ctx, appErr)
		return
	}

	// 3. Controller sends the sucess response
	utils.Success(ctx, http.StatusCreated, savedOrder)
}
