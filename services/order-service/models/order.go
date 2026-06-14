package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Order struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	ProductName string    `gorm:"not null"`
	Quantity    int       `gorm:"not null;check:quantity>0"`
	Status      string    `gorm:"not null;default:PENDING"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	o.ID = uuid.New()
	return nil
}
