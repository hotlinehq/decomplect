package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"example.com/orders-service/api"
	"example.com/orders-service/store"
)

func main() {
	// The Postgres driver is linked in by the deploy build (see the Dockerfile in the infra repo).
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	h := &api.Handlers{DB: db, Store: &store.Store{DB: db}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", h.GetOrder)
	mux.HandleFunc("POST /orders/{id}/ship", h.Ship)
	mux.HandleFunc("GET /shipments/recent", h.RecentShipments)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
