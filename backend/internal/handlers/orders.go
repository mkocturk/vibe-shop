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

// ListOrders returns the user's own orders, newest first. An admin too sees only their own here.
func ListOrders(w http.ResponseWriter, r *http.Request, user store.User) {
	orders, err := store.OrdersOf(user.ID)
	respond(w, http.StatusOK, orders, err)
}

// GetOrder returns the order whose id is in the URL to its owner or an admin. For others it does not exist.
func GetOrder(w http.ResponseWriter, r *http.Request, user store.User) {
	orderID, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	order, err := store.OrderByID(orderID)
	if err == nil && order.UserID != user.ID && !user.IsAdmin {
		err = store.ErrOrderNotFound
	}
	respond(w, http.StatusOK, order, err)
}
