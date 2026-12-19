package main

import (
	"cmp"
	"log"
	"net/http"
	"os"

	"vibe-shop/internal/handlers"
	"vibe-shop/internal/store"
)

// defaultDSN is for local development only: it matches the defaults in compose.yaml, and the database listens on 127.0.0.1 only.
// DATABASE_URL replaces it when set, as compose.yaml does.
const defaultDSN = "postgres://postgres:postgres@127.0.0.1:5432/vibeshop?sslmode=disable"

func main() {
	if err := store.Open(cmp.Or(os.Getenv("DATABASE_URL"), defaultDSN)); err != nil {
		log.Fatalf("open database: %v", err)
	}
	// The default admin is for local development only: its password is public.
	if err := store.EnsureAdmin(cmp.Or(os.Getenv("ADMIN_USERNAME"), "admin"), cmp.Or(os.Getenv("ADMIN_PASSWORD"), "admin1234")); err != nil {
		log.Fatalf("add the admin from ADMIN_USERNAME and ADMIN_PASSWORD: %v", err)
	}
	if err := handlers.SetJWTSecret(os.Getenv("JWT_SECRET")); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("GET /health", handlers.Health)
	http.HandleFunc("POST /api/register", handlers.Register)
	http.HandleFunc("POST /api/login", handlers.Login)
	http.HandleFunc("GET /api/products", handlers.ListProducts)
	http.HandleFunc("GET /api/products/{id}", handlers.GetProduct)
	http.HandleFunc("POST /api/products", handlers.WithAdmin(handlers.CreateProduct))
	http.HandleFunc("PUT /api/products/{id}", handlers.WithAdmin(handlers.UpdateProduct))
	http.HandleFunc("DELETE /api/products/{id}", handlers.WithAdmin(handlers.DeleteProduct))
	http.HandleFunc("GET /api/cart", handlers.WithUser(handlers.GetCart))
	http.HandleFunc("POST /api/cart/items", handlers.WithUser(handlers.AddCartItem))
	http.HandleFunc("PUT /api/cart/items/{product_id}", handlers.WithUser(handlers.SetCartItemQuantity))
	http.HandleFunc("DELETE /api/cart/items/{product_id}", handlers.WithUser(handlers.RemoveCartItem))
	http.HandleFunc("POST /api/orders", handlers.WithUser(handlers.CreateOrder))
	http.HandleFunc("GET /api/orders/{id}", handlers.WithUser(handlers.GetOrder))
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
