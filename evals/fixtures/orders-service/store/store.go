// Package store holds all database access for the orders service.
package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type Order struct {
	ID         string
	CustomerID string
	Subtotal   int64 // cents
	Status     string
	UpdatedAt  time.Time
}

type Store struct {
	DB *sql.DB
}

var ErrNotFound = errors.New("order not found")

func (s *Store) GetOrder(ctx context.Context, id string) (Order, error) {
	var o Order
	err := s.DB.QueryRowContext(ctx,
		"SELECT id, customer_id, subtotal, status, updated_at FROM orders WHERE id = $1", id,
	).Scan(&o.ID, &o.CustomerID, &o.Subtotal, &o.Status, &o.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

func (s *Store) SetStatus(ctx context.Context, id, status string) error {
	_, err := s.DB.ExecContext(ctx,
		"UPDATE orders SET status = $1, updated_at = now() WHERE id = $2", status, id)
	return err
}
