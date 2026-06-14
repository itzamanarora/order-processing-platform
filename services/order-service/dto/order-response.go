package dto

import (
	"time"

	"github.com/google/uuid"
)

type OrderResponse struct {
	ID          uuid.UUIDs `json:"id"`
	ProductName string     `json:"product_name"`
	Quantity    int        `json:"quantity"`
	Status      string     `json:"order_status"`
	CreatedAt   time.Time  `json:"created_at"`
}
