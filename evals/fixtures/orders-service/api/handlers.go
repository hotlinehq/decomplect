// Package api holds the HTTP handlers.
package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"example.com/orders-service/orders"
	"example.com/orders-service/store"
)

type Handlers struct {
	DB    *sql.DB
	Store *store.Store
}

func (h *Handlers) GetOrder(w http.ResponseWriter, r *http.Request) {
	o, err := h.Store.GetOrder(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{
		"id": o.ID, "status": o.Status, "total": orders.CalculateTotal(o),
	})
}

func (h *Handlers) Ship(w http.ResponseWriter, r *http.Request) {
	if err := orders.MarkShipped(r.Context(), h.Store, r.PathValue("id")); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RecentShipments was added for the support team: orders shipped in the last week.
func (h *Handlers) RecentShipments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(),
		"SELECT id, customer_id FROM orders WHERE status = 'shipped' AND updated_at > now() - interval '7 days'")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type row struct {
		ID         string `json:"id"`
		CustomerID string `json:"customer_id"`
	}
	var out []row
	for rows.Next() {
		var x row
		if err := rows.Scan(&x.ID, &x.CustomerID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out = append(out, x)
	}
	json.NewEncoder(w).Encode(out)
}
