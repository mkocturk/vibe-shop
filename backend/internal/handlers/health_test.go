package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// newMux registers the routes the same way main.go does, so method routing is exercised too.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", Health)
	mux.HandleFunc("POST /api/register", Register)
	mux.HandleFunc("POST /api/login", Login)
	mux.HandleFunc("GET /api/products", ListProducts)
	mux.HandleFunc("GET /api/products/{id}", GetProduct)
	mux.HandleFunc("POST /api/products", WithAdmin(CreateProduct))
	mux.HandleFunc("PUT /api/products/{id}", WithAdmin(UpdateProduct))
	mux.HandleFunc("DELETE /api/products/{id}", WithAdmin(DeleteProduct))
	mux.HandleFunc("POST /api/carts", CreateCart)
	mux.HandleFunc("GET /api/carts/{id}", GetCart)
	mux.HandleFunc("POST /api/carts/{id}/items", AddCartItem)
	mux.HandleFunc("PUT /api/carts/{id}/items/{product_id}", SetCartItemQuantity)
	mux.HandleFunc("DELETE /api/carts/{id}/items/{product_id}", RemoveCartItem)
	mux.HandleFunc("POST /api/orders", CreateOrder)
	mux.HandleFunc("GET /api/orders/{id}", GetOrder)
	return mux
}

func TestHealthGETReturnsOK(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "ok" {
		t.Errorf("body = %q, want %q", got, "ok")
	}
	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q, want %q", got, "text/plain; charset=utf-8")
	}
}

func TestHealthPOSTReturnsMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/health", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
