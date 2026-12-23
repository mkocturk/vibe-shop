package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"vibe-shop/internal/store"
)

// ListProducts returns one page of the products that match q and category_id, if the URL has them.
// An admin also gets the stock of each and how many are in stock, and can ask for only those in stock or sold out.
func ListProducts(w http.ResponseWriter, r *http.Request) {
	readSender := readOptionalUser
	if r.URL.Query().Has("stock") {
		readSender = readAdmin
	}
	user, ok := readSender(w, r)
	if !ok {
		return
	}
	stock := r.URL.Query().Get("stock")
	if r.URL.Query().Has("stock") && stock != store.InStock && stock != store.SoldOut {
		http.Error(w, "stock must be in or out", http.StatusBadRequest)
		return
	}
	page, ok := readQueryNumber(w, r, "page")
	if !ok {
		return
	}
	if page == nil {
		page = new(1)
	}
	categoryID, ok := readQueryNumber(w, r, "category_id")
	if !ok {
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	// PostgreSQL cannot store a zero byte in text, or text that is not UTF-8.
	if utf8.RuneCountInString(search) > store.MaxSearchLength || strings.Contains(search, "\x00") || !utf8.ValidString(search) {
		http.Error(w, fmt.Sprintf("q must be at most %d characters, without \\u0000", store.MaxSearchLength), http.StatusBadRequest)
		return
	}
	list, err := store.Products(store.ProductQuery{Search: search, CategoryID: categoryID, Page: *page, CountStock: user.IsAdmin, Stock: stock})
	if user.IsAdmin {
		for i := range list.Items {
			list.Items[i] = list.Items[i].WithStock()
		}
	}
	respond(w, http.StatusOK, list, err)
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
	if err == nil && !found {
		err = store.ErrProductNotFound
	}
	if user.IsAdmin {
		product = product.WithStock()
	}
	respond(w, http.StatusOK, product, err)
}

// CreateProduct adds a new product.
func CreateProduct(w http.ResponseWriter, r *http.Request, _ store.User) {
	input, ok := readProduct(w, r)
	if !ok {
		return
	}
	product, err := store.CreateProduct(input.name, input.price, input.stock, input.category.ID)
	respond(w, http.StatusCreated, product.WithStock(), err)
}

// UpdateProduct replaces the name, price and stock of the product whose id is in the URL, and its category when the body has one.
// With an expected_stock in the body, it changes nothing unless that is the stock at this moment.
func UpdateProduct(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	input, ok := readProduct(w, r)
	if !ok {
		return
	}
	product, err := store.UpdateProduct(id, input.name, input.price, input.stock, input.category, input.expectedStock)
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

type productInput struct {
	name          string
	price, stock  int
	category      store.CategoryChange
	expectedStock *int // nil when missing; only UpdateProduct uses it
}

// readProduct reads a product from the body. It writes a 400 response and returns false when it is invalid.
func readProduct(w http.ResponseWriter, r *http.Request) (input productInput, ok bool) {
	var body struct {
		Name       string          `json:"name"`
		Price      int             `json:"price"`
		Stock      *int            `json:"stock"`       // a pointer, so that a missing stock is not read as 0
		CategoryID json.RawMessage `json:"category_id"` // empty when missing, which is not the same as null

		ExpectedStock *int `json:"expected_stock"`
	}
	if !readJSON(w, r, &body) {
		return input, false
	}
	if input.name, ok = checkText(w, "name", body.Name, store.MaxNameLength); !ok {
		return input, false
	}
	if body.Price < 1 || body.Price > store.MaxPrice {
		http.Error(w, "price must be between 1 and 100000000 kuruş", http.StatusBadRequest)
		return input, false
	}
	if body.Stock == nil || *body.Stock < 0 || *body.Stock > store.MaxStock {
		http.Error(w, "stock must be between 0 and 1000000", http.StatusBadRequest)
		return input, false
	}
	if body.ExpectedStock != nil && (*body.ExpectedStock < 0 || *body.ExpectedStock > store.MaxStock) {
		http.Error(w, "expected_stock must be between 0 and 1000000", http.StatusBadRequest)
		return input, false
	}
	input.price, input.stock, input.expectedStock = body.Price, *body.Stock, body.ExpectedStock
	if body.CategoryID != nil {
		input.category.Set = true
		if json.Unmarshal(body.CategoryID, &input.category.ID) != nil {
			http.Error(w, "category_id must be a whole number or null", http.StatusBadRequest)
			return input, false
		}
	}
	return input, true
}
