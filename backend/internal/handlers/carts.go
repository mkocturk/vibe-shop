package handlers

import (
	"encoding/json"
	"errors"
	"io"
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
	case errors.Is(err, store.ErrCartNotFound), errors.Is(err, store.ErrProductNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, store.ErrTooMany):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case err != nil:
		log.Printf("cart: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(cart)
	}
}

// AddCartItem adds a product to the cart and returns the updated cart.
func AddCartItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid cart id", http.StatusBadRequest)
		return
	}
	var item struct {
		ProductID int `json:"product_id"`
		Quantity  int `json:"quantity"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20)) // 1 MB
	if err != nil || json.Unmarshal(body, &item) != nil {
		http.Error(w, "invalid or too large JSON body", http.StatusBadRequest)
		return
	}
	if item.ProductID < 1 {
		http.Error(w, "product_id is missing or invalid", http.StatusBadRequest)
		return
	}
	if item.Quantity < 1 || item.Quantity > store.MaxQuantity {
		http.Error(w, "quantity must be between 1 and 100", http.StatusBadRequest)
		return
	}
	if err := store.AddItem(id, item.ProductID, item.Quantity); err != nil {
		respondCart(w, 0, store.Cart{}, err)
		return
	}
	cart, err := store.CartByID(id)
	respondCart(w, http.StatusOK, cart, err)
}
