package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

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

// GetProduct returns the product whose id is in the URL.
func GetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}
	product, found, err := store.ProductByID(id)
	if err != nil {
		log.Printf("get product %d: %v", id, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}
