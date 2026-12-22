package handlers

import (
	"net/http"

	"vibe-shop/internal/store"
)

// GetCart returns the user's cart.
func GetCart(w http.ResponseWriter, r *http.Request, user store.User) {
	cart, err := store.CartOf(user.ID)
	respond(w, http.StatusOK, cart, err)
}

// AddCartItem adds a product to the user's cart and returns the updated cart.
func AddCartItem(w http.ResponseWriter, r *http.Request, user store.User) {
	var item struct {
		ProductID int `json:"product_id"`
		Quantity  int `json:"quantity"`
	}
	if !readJSON(w, r, &item) {
		return
	}
	if item.ProductID < 1 {
		http.Error(w, "product_id is missing or invalid", http.StatusBadRequest)
		return
	}
	if !checkQuantity(w, item.Quantity) {
		return
	}
	respondUpdatedCart(w, user.ID, store.AddItem(user.ID, item.ProductID, item.Quantity))
}

// SetCartItemQuantity changes the quantity of a product in the user's cart and returns the updated cart.
func SetCartItemQuantity(w http.ResponseWriter, r *http.Request, user store.User) {
	productID, ok := readPathID(w, r, "product_id")
	if !ok {
		return
	}
	var item struct {
		Quantity int `json:"quantity"`
	}
	if !readJSON(w, r, &item) || !checkQuantity(w, item.Quantity) {
		return
	}
	respondUpdatedCart(w, user.ID, store.SetQuantity(user.ID, productID, item.Quantity))
}

// RemoveCartItem takes a product out of the user's cart and returns the updated cart.
func RemoveCartItem(w http.ResponseWriter, r *http.Request, user store.User) {
	productID, ok := readPathID(w, r, "product_id")
	if !ok {
		return
	}
	respondUpdatedCart(w, user.ID, store.RemoveItem(user.ID, productID))
}

// checkQuantity writes a 400 response and returns false when the quantity is out of range.
func checkQuantity(w http.ResponseWriter, quantity int) bool {
	if quantity < 1 || quantity > store.MaxQuantity {
		http.Error(w, "quantity must be between 1 and 100", http.StatusBadRequest)
		return false
	}
	return true
}

// respondUpdatedCart writes the cart as it is after a change, or the error the change returned.
func respondUpdatedCart(w http.ResponseWriter, userID int, err error) {
	var cart store.Cart
	if err == nil {
		cart, err = store.CartOf(userID)
	}
	respond(w, http.StatusOK, cart, err)
}
