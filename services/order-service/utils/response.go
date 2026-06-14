package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Success(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, gin.H{
		"success": "true",
		"data":    data,
	})
}

func Error(ctx *gin.Context, appError *AppError) {

	requestId, _ := ctx.Get("X-Request-ID")

	ctx.JSON(appError.Code, gin.H{
		"success":    "false",
		"error":      appError.Message,
		"request_id": requestId,
	})
}
