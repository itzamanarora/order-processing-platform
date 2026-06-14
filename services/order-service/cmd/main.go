package main

import (
	"Order-Service/config"
	"Order-Service/models"
	"Order-Service/routes"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Warn(".env file not found, using environment variables")
	}

	cfg := config.Load()

	gin.SetMode(cfg.GINMode)

	if err := config.ConnectDB(cfg); err != nil {
		slog.Error(
			"failed to connect database",
			"Error", err,
		)
		os.Exit(1)
	}
	slog.Info("Database Connected")

	if err := config.DB.AutoMigrate(&models.Order{}); err != nil {
		slog.Error(
			"Error in DB migration",
			"error", err,
		)
	}

	router := gin.Default()
	routes.RegisterRoutes(router)

	serverPort := ":" + cfg.AppPort
	if err := router.Run(serverPort); err != nil {
		slog.Error(
			"server failed",
			"error", err,
		)
		os.Exit(1)
	}
}
