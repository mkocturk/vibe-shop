package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"vibe-shop/internal/store"
)

// openCart opens a new cart through the API and returns its id.
func openCart(t *testing.T) int {
	t.Helper()
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/carts", nil))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	var cart store.Cart
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("body %q is not a JSON cart: %v", rec.Body, err)
	}
	return cart.ID
}

func TestCartPOSTOpensEmptyCart(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/carts", nil))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	var cart store.Cart
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("body %q is not a JSON cart: %v", rec.Body, err)
	}
	if cart.ID < 1 {
		t.Errorf("id = %d, want a positive number", cart.ID)
	}
	// The raw text is compared because items must be [], not null.
	if want := fmt.Sprintf(`{"id":%d,"items":[],"total":0,"total_text":"0,00 TL"}`+"\n", cart.ID); rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
}

func TestCartPOSTGivesEachCartItsOwnID(t *testing.T) {
	if first, second := openCart(t), openCart(t); first == second {
		t.Errorf("both carts have id %d", first)
	}
}

func TestCartGETReturnsCart(t *testing.T) {
	id := openCart(t)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/carts/%d", id), nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	if want := fmt.Sprintf(`{"id":%d,"items":[],"total":0,"total_text":"0,00 TL"}`+"\n", id); rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
}

func TestCartErrors(t *testing.T) {
	tests := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/api/carts/abc", http.StatusBadRequest},
		{http.MethodGet, "/api/carts/999999", http.StatusNotFound},
		{http.MethodGet, "/api/carts/0", http.StatusNotFound},
		{http.MethodGet, "/api/carts", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/api/carts/1", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		newMux().ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

		if rec.Code != tt.want {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.want)
		}
	}
}

// addItem adds a product to a cart through the API and returns the response.
func addItem(cartID int, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	path := fmt.Sprintf("/api/carts/%d/items", cartID)
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

// checkCart fails the test unless GET returns exactly these items and this total.
func checkCart(t *testing.T, id int, wantItems []store.CartItem, wantTotal int) {
	t.Helper()
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/carts/%d", id), nil))

	var cart store.Cart
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("body %q is not a JSON cart: %v", rec.Body, err)
	}
	if !slices.Equal(cart.Items, wantItems) {
		t.Errorf("items = %v, want %v", cart.Items, wantItems)
	}
	if cart.Total != wantTotal {
		t.Errorf("total = %d, want %d", cart.Total, wantTotal)
	}
}

func TestCartItemPOSTReturnsUpdatedCart(t *testing.T) {
	id := openCart(t)
	rec := addItem(id, `{"product_id": 2, "quantity": 2}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	want := fmt.Sprintf(`{"id":%d,"items":[{"product_id":2,"name":"Kupa","price":8990,"price_text":"89,90 TL","quantity":2,"subtotal":17980,"subtotal_text":"179,80 TL"}],"total":17980,"total_text":"179,80 TL"}`+"\n", id)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
}

func TestCartItemPOSTSameProductAddsQuantities(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 2}`)
	addItem(id, `{"product_id": 2, "quantity": 1}`)

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 3, Subtotal: 26970, SubtotalText: "269,70 TL"}}, 26970)
}

func TestCartItemsAreOrderedByProductAndKeptPerCart(t *testing.T) {
	id, other := openCart(t), openCart(t)
	addItem(id, `{"product_id": 3, "quantity": 2}`)
	addItem(id, `{"product_id": 1, "quantity": 1}`)
	addItem(other, `{"product_id": 2, "quantity": 1}`)

	checkCart(t, id, []store.CartItem{
		{ProductID: 1, Name: "Tişört", Price: 19999, PriceText: "199,99 TL", Quantity: 1, Subtotal: 19999, SubtotalText: "199,99 TL"},
		{ProductID: 3, Name: "Defter", Price: 4500, PriceText: "45,00 TL", Quantity: 2, Subtotal: 9000, SubtotalText: "90,00 TL"},
	}, 28999)
}

func TestCartItemPOSTAtTheSameTimeLosesNothing(t *testing.T) {
	id := openCart(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { addItem(id, `{"product_id": 2, "quantity": 1}`) })
	}
	wg.Wait()

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 20, Subtotal: 179800, SubtotalText: "1.798,00 TL"}}, 179800)
}

func TestCartItemPOSTAllowsUpTo100(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 99}`)

	if rec := addItem(id, `{"product_id": 2, "quantity": 2}`); rec.Code != http.StatusBadRequest {
		t.Errorf("99 + 2: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 99, Subtotal: 890010, SubtotalText: "8.900,10 TL"}}, 890010)

	if rec := addItem(id, `{"product_id": 2, "quantity": 1}`); rec.Code != http.StatusOK {
		t.Errorf("99 + 1: status = %d, want %d", rec.Code, http.StatusOK)
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 100, Subtotal: 899000, SubtotalText: "8.990,00 TL"}}, 899000)
}

func TestCartItemPOSTErrorsLeaveCartUnchanged(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 1}`)

	tests := []struct {
		body string
		want int
	}{
		{`not json`, http.StatusBadRequest},
		{``, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 1} extra`, http.StatusBadRequest},
		{`{"product_id": 2}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 0}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": -1}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 101}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 1.5}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": "1"}`, http.StatusBadRequest},
		{`{"quantity": 1}`, http.StatusBadRequest},
		{`{"product_id": 0, "quantity": 1}`, http.StatusBadRequest},
		{`{"product_id": -1, "quantity": 1}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 1, "note": "` + strings.Repeat("a", 1<<20) + `"}`, http.StatusBadRequest}, // over 1 MB
		{`{"product_id": 999, "quantity": 1}`, http.StatusNotFound},
	}
	for _, tt := range tests {
		if rec := addItem(id, tt.body); rec.Code != tt.want {
			t.Errorf("%.60q: status = %d, want %d", tt.body, rec.Code, tt.want)
		}
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
}

func TestCartItemPOSTUnknownCart(t *testing.T) {
	if rec := addItem(999999, `{"product_id": 2, "quantity": 1}`); rec.Code != http.StatusNotFound {
		t.Errorf("missing cart: status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/carts/abc/items", strings.NewReader(`{"product_id": 2, "quantity": 1}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("non-numeric cart: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// setPrice changes a product's price directly in the test database, since the API cannot.
func setPrice(t *testing.T, productID, price int) error {
	t.Helper()
	db, err := gorm.Open(postgres.Open(testDSN), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := db.DB(); err == nil {
		defer conn.Close()
	}
	return db.Exec("UPDATE products SET price = ? WHERE id = ?", price, productID).Error
}

func TestCartShowsNewPriceAfterPriceChange(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 2}`)

	t.Cleanup(func() { setPrice(t, 2, 8990) })
	if err := setPrice(t, 2, 9990); err != nil {
		t.Fatal(err)
	}

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 9990, PriceText: "99,90 TL", Quantity: 2, Subtotal: 19980, SubtotalText: "199,80 TL"}}, 19980)
}

func TestDatabaseRejectsNegativePrice(t *testing.T) {
	t.Cleanup(func() { setPrice(t, 3, 4500) })
	if err := setPrice(t, 3, -1); err == nil {
		t.Error("price -1 was accepted")
	}
}

// changeItem sends a PUT or DELETE for one product in a cart and returns the response.
func changeItem(method, cartID, productID, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	path := fmt.Sprintf("/api/carts/%s/items/%s", cartID, productID)
	newMux().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCartItemPUTSetsQuantity(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 3}`)

	for _, quantity := range []int{1, 100} {
		rec := changeItem(http.MethodPut, fmt.Sprint(id), "2", fmt.Sprintf(`{"quantity": %d}`, quantity))
		if rec.Code != http.StatusOK {
			t.Fatalf("quantity %d: status = %d, want %d, body %q", quantity, rec.Code, http.StatusOK, rec.Body)
		}
		var cart store.Cart
		if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
			t.Fatalf("body %q is not a JSON cart: %v", rec.Body, err)
		}
		if cart.Total != 8990*quantity {
			t.Errorf("quantity %d: returned total = %d, want %d", quantity, cart.Total, 8990*quantity)
		}
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 100, Subtotal: 899000, SubtotalText: "8.990,00 TL"}}, 899000)
}

func TestCartItemDELETERemovesOnlyThatProduct(t *testing.T) {
	id, other := openCart(t), openCart(t)
	addItem(id, `{"product_id": 1, "quantity": 1}`)
	addItem(id, `{"product_id": 2, "quantity": 3}`)
	addItem(other, `{"product_id": 2, "quantity": 1}`)

	rec := changeItem(http.MethodDelete, fmt.Sprint(id), "2", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	want := fmt.Sprintf(`{"id":%d,"items":[{"product_id":1,"name":"Tişört","price":19999,"price_text":"199,99 TL","quantity":1,"subtotal":19999,"subtotal_text":"199,99 TL"}],"total":19999,"total_text":"199,99 TL"}`+"\n", id)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
	checkCart(t, other, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
}

func TestCartItemChangeErrorsLeaveCartUnchanged(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 3}`)
	cart := fmt.Sprint(id)

	tests := []struct {
		method, cart, product, body string
		want                        int
	}{
		{http.MethodPut, "abc", "2", `{"quantity": 1}`, http.StatusBadRequest},
		{http.MethodPut, cart, "abc", `{"quantity": 1}`, http.StatusBadRequest},
		{http.MethodPut, cart, "2", `not json`, http.StatusBadRequest},
		{http.MethodPut, cart, "2", `{}`, http.StatusBadRequest},
		{http.MethodPut, cart, "2", `{"quantity": 0}`, http.StatusBadRequest},
		{http.MethodPut, cart, "2", `{"quantity": -1}`, http.StatusBadRequest},
		{http.MethodPut, cart, "2", `{"quantity": 101}`, http.StatusBadRequest},
		{http.MethodPut, cart, "2", `{"quantity": 1, "note": "` + strings.Repeat("a", 1<<20) + `"}`, http.StatusBadRequest}, // over 1 MB
		{http.MethodPut, "999999", "2", `{"quantity": 1}`, http.StatusNotFound},
		{http.MethodPut, cart, "1", `{"quantity": 1}`, http.StatusNotFound},
		{http.MethodPut, cart, "999", `{"quantity": 1}`, http.StatusNotFound},
		{http.MethodDelete, "abc", "2", "", http.StatusBadRequest},
		{http.MethodDelete, cart, "abc", "", http.StatusBadRequest},
		{http.MethodDelete, "999999", "2", "", http.StatusNotFound},
		{http.MethodDelete, cart, "1", "", http.StatusNotFound},
		{http.MethodPatch, cart, "2", `{"quantity": 1}`, http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		if rec := changeItem(tt.method, tt.cart, tt.product, tt.body); rec.Code != tt.want {
			t.Errorf("%s cart %s product %s %.40q: status = %d, want %d", tt.method, tt.cart, tt.product, tt.body, rec.Code, tt.want)
		}
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 3, Subtotal: 26970, SubtotalText: "269,70 TL"}}, 26970)
}
