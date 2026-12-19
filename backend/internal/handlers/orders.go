package handlers

import (
	"net/http"

	"vibe-shop/internal/store"
)

// CreateOrder turns the user's cart into an order and empties the cart.
func CreateOrder(w http.ResponseWriter, r *http.Request, user store.User) {
	order, err := store.CreateOrder(user.ID)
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
