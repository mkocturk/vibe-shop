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
	if want := fmt.Sprintf(`{"id":%d,"items":[],"total":0}`+"\n", cart.ID); rec.Body.String() != want {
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
	if want := fmt.Sprintf(`{"id":%d,"items":[],"total":0}`+"\n", id); rec.Body.String() != want {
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
	want := fmt.Sprintf(`{"id":%d,"items":[{"product_id":2,"name":"Kupa","price":8990,"quantity":2}],"total":17980}`+"\n", id)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
}

func TestCartItemPOSTSameProductAddsQuantities(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 2}`)
	addItem(id, `{"product_id": 2, "quantity": 1}`)

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, Quantity: 3}}, 26970)
}

func TestCartItemsAreOrderedByProductAndKeptPerCart(t *testing.T) {
	id, other := openCart(t), openCart(t)
	addItem(id, `{"product_id": 3, "quantity": 2}`)
	addItem(id, `{"product_id": 1, "quantity": 1}`)
	addItem(other, `{"product_id": 2, "quantity": 1}`)

	checkCart(t, id, []store.CartItem{
		{ProductID: 1, Name: "Tişört", Price: 19999, Quantity: 1},
		{ProductID: 3, Name: "Defter", Price: 4500, Quantity: 2},
	}, 28999)
}

func TestCartItemPOSTAtTheSameTimeLosesNothing(t *testing.T) {
	id := openCart(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { addItem(id, `{"product_id": 2, "quantity": 1}`) })
	}
	wg.Wait()

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, Quantity: 20}}, 179800)
}

func TestCartItemPOSTAllowsUpTo100(t *testing.T) {
	id := openCart(t)
	addItem(id, `{"product_id": 2, "quantity": 99}`)

	if rec := addItem(id, `{"product_id": 2, "quantity": 2}`); rec.Code != http.StatusBadRequest {
		t.Errorf("99 + 2: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, Quantity: 99}}, 890010)

	if rec := addItem(id, `{"product_id": 2, "quantity": 1}`); rec.Code != http.StatusOK {
		t.Errorf("99 + 1: status = %d, want %d", rec.Code, http.StatusOK)
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, Quantity: 100}}, 899000)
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
		{`{"product_id": 999, "quantity": 1}`, http.StatusNotFound},
	}
	for _, tt := range tests {
		if rec := addItem(id, tt.body); rec.Code != tt.want {
			t.Errorf("%q: status = %d, want %d", tt.body, rec.Code, tt.want)
		}
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, Quantity: 1}}, 8990)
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
