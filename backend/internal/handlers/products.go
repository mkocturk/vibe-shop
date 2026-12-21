package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"vibe-shop/internal/store"
)

// ListProducts returns every product as a JSON array. An admin also gets the stock counts.
func ListProducts(w http.ResponseWriter, r *http.Request) {
	user, ok := readOptionalUser(w, r)
	if !ok {
		return
	}
	products, err := store.Products()
	if err != nil {
		log.Printf("list products: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if user.IsAdmin {
		for i := range products {
			products[i] = products[i].WithStock()
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

// GetProduct returns the product whose id is in the URL. An admin also gets the stock count.
func GetProduct(w http.ResponseWriter, r *http.Request) {
	user, ok := readOptionalUser(w, r)
	if !ok {
		return
	}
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
	if user.IsAdmin {
		product = product.WithStock()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

// CreateProduct adds a new product.
func CreateProduct(w http.ResponseWriter, r *http.Request, _ store.User) {
	name, price, stock, ok := readProduct(w, r)
	if !ok {
		return
	}
	product, err := store.CreateProduct(name, price, stock)
	respond(w, http.StatusCreated, product.WithStock(), err)
}

// UpdateProduct replaces the name, price and stock of the product whose id is in the URL.
func UpdateProduct(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	name, price, stock, ok := readProduct(w, r)
	if !ok {
		return
	}
	product, err := store.UpdateProduct(id, name, price, stock)
	respond(w, http.StatusOK, product.WithStock(), err)
}

// DeleteProduct deletes the product whose id is in the URL and takes it out of every cart.
func DeleteProduct(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	if err := store.DeleteProduct(id); err != nil {
		respond(w, 0, nil, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// readProduct reads a name, a price and a stock from the body. It writes a 400 response and returns false when they are invalid.
func readProduct(w http.ResponseWriter, r *http.Request) (name string, price, stock int, ok bool) {
	var body struct {
		Name  string `json:"name"`
		Price int    `json:"price"`
		Stock *int   `json:"stock"` // a pointer, so that a missing stock is not read as 0
	}
	if !readJSON(w, r, &body) {
		return "", 0, 0, false
	}
	name = strings.TrimSpace(body.Name)
	// PostgreSQL cannot store a zero byte in text.
	if name == "" || utf8.RuneCountInString(name) > store.MaxNameLength || strings.Contains(name, "\x00") {
		http.Error(w, "name must be between 1 and 100 characters, without \\u0000", http.StatusBadRequest)
		return "", 0, 0, false
	}
	if body.Price < 1 || body.Price > store.MaxPrice {
		http.Error(w, "price must be between 1 and 100000000 kuruş", http.StatusBadRequest)
		return "", 0, 0, false
	}
	if body.Stock == nil || *body.Stock < 0 || *body.Stock > store.MaxStock {
		http.Error(w, "stock must be between 0 and 1000000", http.StatusBadRequest)
		return "", 0, 0, false
	}
	return name, body.Price, *body.Stock, true
}
