package handlers

import (
	"net/http"

	"vibe-shop/internal/store"
)

// CreateOrder turns a cart into an order and empties the cart.
func CreateOrder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CartID int `json:"cart_id"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if body.CartID < 1 {
		http.Error(w, "cart_id is missing or invalid", http.StatusBadRequest)
		return
	}
	order, err := store.CreateOrder(body.CartID)
	respond(w, http.StatusCreated, order, err)
}

// GetOrder returns the order whose id is in the URL.
func GetOrder(w http.ResponseWriter, r *http.Request) {
	orderID, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	order, err := store.OrderByID(orderID)
	respond(w, http.StatusOK, order, err)
}
