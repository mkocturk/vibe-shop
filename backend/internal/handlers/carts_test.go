package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
