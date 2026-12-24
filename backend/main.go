package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"vibe-shop/internal/handlers"
	"vibe-shop/internal/store"
)

// defaultDSN is for local development only: it matches the defaults in compose.yaml, and the database listens on 127.0.0.1 only.
// DATABASE_URL replaces it when set, as compose.yaml does.
const defaultDSN = "postgres://postgres:postgres@127.0.0.1:5432/vibeshop?sslmode=disable"

// The Keycloak that compose.yaml starts. Tokens name the address of the web UI, but the keys are read from Keycloak
// itself, so the web UI need not be running. KEYCLOAK_ISSUER and KEYCLOAK_KEYS_URL replace these when set.
const (
	defaultIssuer  = "http://localhost:3000/auth/realms/vibe-shop"
	defaultKeysURL = "http://localhost:8081/auth/realms/vibe-shop/protocol/openid-connect/certs"
)

func main() {
	if err := store.Open(cmp.Or(os.Getenv("DATABASE_URL"), defaultDSN)); err != nil {
		log.Fatalf("open database: %v", err)
	}
	handlers.SetKeycloak(cmp.Or(os.Getenv("KEYCLOAK_ISSUER"), defaultIssuer), cmp.Or(os.Getenv("KEYCLOAK_KEYS_URL"), defaultKeysURL))
	http.HandleFunc("GET /health", handlers.Health)
	http.HandleFunc("GET /api/products", handlers.ListProducts)
	http.HandleFunc("GET /api/products/{id}", handlers.GetProduct)
	http.HandleFunc("POST /api/products", handlers.WithAdmin(handlers.CreateProduct))
	http.HandleFunc("PUT /api/products/{id}", handlers.WithAdmin(handlers.UpdateProduct))
	http.HandleFunc("DELETE /api/products/{id}", handlers.WithAdmin(handlers.DeleteProduct))
	http.HandleFunc("GET /api/products/{id}/photo", handlers.GetPhoto)
	http.HandleFunc("PUT /api/products/{id}/photo", handlers.WithAdmin(handlers.SetPhoto))
	http.HandleFunc("DELETE /api/products/{id}/photo", handlers.WithAdmin(handlers.DeletePhoto))
	http.HandleFunc("GET /api/categories", handlers.ListCategories)
	http.HandleFunc("POST /api/categories", handlers.WithAdmin(handlers.CreateCategory))
	http.HandleFunc("PUT /api/categories/{id}", handlers.WithAdmin(handlers.RenameCategory))
	http.HandleFunc("DELETE /api/categories/{id}", handlers.WithAdmin(handlers.DeleteCategory))
	http.HandleFunc("GET /api/cart", handlers.WithUser(handlers.GetCart))
	http.HandleFunc("POST /api/cart/items", handlers.WithUser(handlers.AddCartItem))
	http.HandleFunc("PUT /api/cart/items/{product_id}", handlers.WithUser(handlers.SetCartItemQuantity))
	http.HandleFunc("DELETE /api/cart/items/{product_id}", handlers.WithUser(handlers.RemoveCartItem))
	http.HandleFunc("POST /api/orders", handlers.WithUser(handlers.CreateOrder))
	http.HandleFunc("GET /api/orders", handlers.WithUser(handlers.ListOrders))
	http.HandleFunc("GET /api/orders/{id}", handlers.WithUser(handlers.GetOrder))
	http.HandleFunc("POST /api/orders/{id}/cancel", handlers.WithUser(handlers.CancelOrder))
	http.HandleFunc("GET /api/admin/orders", handlers.WithAdmin(handlers.ListAllOrders))
	http.HandleFunc("PUT /api/admin/orders/{id}/status", handlers.WithAdmin(handlers.SetOrderStatus))
	http.HandleFunc("POST /api/admin/orders/{id}/cancel", handlers.WithAdmin(handlers.CancelAnyOrder))
	log.Println("listening on :8080")
	// Without these, a client that sends or reads too slowly holds its connection for ever.
	server := &http.Server{
		Addr:              ":8080",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	log.Fatal(server.ListenAndServe())
}
