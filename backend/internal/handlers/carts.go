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

// The read and check helpers below write a 400 response and return false when the input is invalid.

func readPathID(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	id, err := strconv.Atoi(r.PathValue(name))
	if err != nil {
		http.Error(w, "invalid "+name+" in URL", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20)) // 1 MB
	if err != nil || json.Unmarshal(body, v) != nil {
		http.Error(w, "invalid or too large JSON body", http.StatusBadRequest)
		return false
	}
	return true
}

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

// respond writes body as JSON, or the error response that matches err.
func respond(w http.ResponseWriter, status int, body any, err error) {
	switch {
	case errors.Is(err, store.ErrProductNotFound), errors.Is(err, store.ErrNotInCart), errors.Is(err, store.ErrOrderNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, store.ErrTooMany), errors.Is(err, store.ErrCartEmpty), errors.Is(err, store.ErrBadUsername), errors.Is(err, store.ErrBadPassword):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, store.ErrWrongLogin):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, store.ErrUsernameTaken):
		http.Error(w, err.Error(), http.StatusConflict)
	case err != nil:
		log.Printf("store: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(body)
	}
}
