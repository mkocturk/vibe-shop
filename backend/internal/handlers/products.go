package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"vibe-shop/internal/store"
)

// ListProducts returns every product as a JSON array.
func ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := store.Products()
	if err != nil {
		log.Printf("list products: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}
