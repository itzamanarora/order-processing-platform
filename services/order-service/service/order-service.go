package service

import (
	"Order-Service/constants"
	"Order-Service/dto"
	"Order-Service/models"
	"Order-Service/repository"
)

func CreateOrderService(createOrder *dto.CreateOrderDTO) (models.Order, error) {
	var order models.Order
	order.ProductName = createOrder.ProductName
	order.Quantity = createOrder.Quantity
	order.Status = constants.OrderPending

	if err := repository.CreatedOrder(&order); err != nil {
		return models.Order{}, err
	}

	//Success
	return order, nil
}
