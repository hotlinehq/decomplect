// Package orders holds the order rules: totals, discounts and status.
package orders

import (
	"context"
	"errors"
	"math"
	"time"

	"example.com/orders-service/store"
)

var springSaleEnd = time.Date(2026, time.May, 31, 23, 59, 59, 0, time.UTC)

// CalculateTotal returns the total in cents. Spring sale: 10% off until the end of May.
func CalculateTotal(o store.Order) int64 {
	discount := 0.0
	if !time.Now().After(springSaleEnd) {
		discount = 0.1
	}
	return int64(math.Round(float64(o.Subtotal) * (1 - discount)))
}

var ErrNotPaid = errors.New("order not paid")

func MarkShipped(ctx context.Context, s *store.Store, id string) error {
	o, err := s.GetOrder(ctx, id)
	if err != nil {
		return err
	}
	if o.Status != "paid" {
		return ErrNotPaid
	}
	return s.SetStatus(ctx, id, "shipped")
}
