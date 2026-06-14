package repository

import (
	"Order-Service/config"
	"Order-Service/models"
)

func CreatedOrder(order *models.Order) error {
	return config.DB.Create(order).Error
}
