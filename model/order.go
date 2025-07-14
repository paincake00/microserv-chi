package model

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	OrderID     uint64     `json:"order_id"`
	CustomerID  uuid.UUID  `json:"customer_id"`
	LineItems   []LineItem `json:"line_items"`
	CreatedAt   *time.Time `json:"created_at"`
	ShipppedAt  *time.Time `json:"shipped_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

// позиция в заказе
type LineItem struct {
	ItemID   uuid.UUID
	Quantity uint
	Price    uint // цена за единицу товара
}
