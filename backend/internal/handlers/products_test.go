package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"vibe-shop/internal/store"
)

var testDSN string

// TestMain starts one temporary PostgreSQL that every test in this package shares.
func TestMain(m *testing.M) {
	ctx := context.Background()
	db, err := postgres.Run(ctx, "postgres:17", postgres.BasicWaitStrategies())
	if err != nil {
		log.Fatalf("start test database (is Docker running?): %v", err)
	}
	defer testcontainers.TerminateContainer(db)

	testDSN, err = db.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Panic(err)
	}
	if err := store.Open(testDSN); err != nil {
		log.Panic(err)
	}
	m.Run()
}

var wantProducts = []store.Product{
	{ID: 1, Name: "Tişört", Price: 19999, PriceText: "199,99 TL"},
	{ID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL"},
	{ID: 3, Name: "Defter", Price: 4500, PriceText: "45,00 TL"},
}

func TestProductsGETReturnsAllProducts(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	var got []store.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %q is not a JSON product list: %v", rec.Body, err)
	}
	if !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, want %v", got, wantProducts)
	}
}

func TestProductsPOSTReturnsMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/products", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestOpenTwiceKeepsThreeProducts(t *testing.T) {
	if err := store.Open(testDSN); err != nil {
		t.Fatal(err)
	}
	got, err := store.Products()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, want %v", got, wantProducts)
	}
}

func TestProductGETReturnsProduct(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products/1", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	var got store.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %q is not a JSON product: %v", rec.Body, err)
	}
	if got != wantProducts[0] {
		t.Errorf("product = %v, want %v", got, wantProducts[0])
	}
}

func TestProductGETNonNumericIDReturnsBadRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products/abc", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestProductGETMissingReturnsNotFound(t *testing.T) {
	// 0 is checked too: GORM drops zero values from struct conditions, which would match any product.
	for _, path := range []string{"/api/products/999", "/api/products/0"} {
		rec := httptest.NewRecorder()
		newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}

func TestProductPOSTReturnsMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/products/1", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestOldProductsPathReturnsNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/products", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
