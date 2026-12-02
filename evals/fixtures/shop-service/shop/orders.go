package shop

import (
	"context"
	"time"
)

type Order struct {
	ID         string
	CustomerID string
	TotalCents int64
	PlacedAt   time.Time
}

type Store interface {
	InsertOrder(ctx context.Context, o Order) error
}

// PlaceOrder records a paid order.
func PlaceOrder(ctx context.Context, s Store, o Order, now time.Time) (Order, error) {
	o.PlacedAt = now
	if err := s.InsertOrder(ctx, o); err != nil {
		return Order{}, err
	}
	return o, nil
}
