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
	mux.HandleFunc("GET /api/products", ListProducts)
	mux.HandleFunc("GET /api/products/{id}", GetProduct)
	mux.HandleFunc("POST /api/products", WithAdmin(CreateProduct))
	mux.HandleFunc("PUT /api/products/{id}", WithAdmin(UpdateProduct))
	mux.HandleFunc("DELETE /api/products/{id}", WithAdmin(DeleteProduct))
	mux.HandleFunc("GET /api/products/{id}/photo", GetPhoto)
	mux.HandleFunc("PUT /api/products/{id}/photo", WithAdmin(SetPhoto))
	mux.HandleFunc("DELETE /api/products/{id}/photo", WithAdmin(DeletePhoto))
	mux.HandleFunc("GET /api/categories", ListCategories)
	mux.HandleFunc("POST /api/categories", WithAdmin(CreateCategory))
	mux.HandleFunc("PUT /api/categories/{id}", WithAdmin(RenameCategory))
	mux.HandleFunc("DELETE /api/categories/{id}", WithAdmin(DeleteCategory))
	mux.HandleFunc("GET /api/cart", WithUser(GetCart))
	mux.HandleFunc("POST /api/cart/items", WithUser(AddCartItem))
	mux.HandleFunc("PUT /api/cart/items/{product_id}", WithUser(SetCartItemQuantity))
	mux.HandleFunc("DELETE /api/cart/items/{product_id}", WithUser(RemoveCartItem))
	mux.HandleFunc("POST /api/orders", WithUser(CreateOrder))
	mux.HandleFunc("GET /api/orders", WithUser(ListOrders))
	mux.HandleFunc("GET /api/orders/{id}", WithUser(GetOrder))
	mux.HandleFunc("POST /api/orders/{id}/cancel", WithUser(CancelOrder))
	mux.HandleFunc("GET /api/admin/orders", WithAdmin(ListAllOrders))
	mux.HandleFunc("PUT /api/admin/orders/{id}/status", WithAdmin(SetOrderStatus))
	mux.HandleFunc("POST /api/admin/orders/{id}/cancel", WithAdmin(CancelAnyOrder))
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
