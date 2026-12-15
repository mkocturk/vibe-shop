package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"vibe-shop/internal/store"
)

// CreateCart opens a new empty cart.
func CreateCart(w http.ResponseWriter, r *http.Request) {
	cart, err := store.CreateCart()
	respondCart(w, http.StatusCreated, cart, err)
}

// GetCart returns the cart whose id is in the URL.
func GetCart(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid cart id", http.StatusBadRequest)
		return
	}
	cart, err := store.CartByID(id)
	respondCart(w, http.StatusOK, cart, err)
}

// respondCart writes the cart as JSON, or the error response that matches err.
func respondCart(w http.ResponseWriter, status int, cart store.Cart, err error) {
	switch {
	case errors.Is(err, store.ErrCartNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case err != nil:
		log.Printf("cart: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(cart)
	}
}
