package main

import (
	"log"
	"net/http"

	"vibe-shop/internal/handlers"
)

func main() {
	http.HandleFunc("GET /health", handlers.Health)
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
