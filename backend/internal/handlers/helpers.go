package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"vibe-shop/internal/store"
)

// The read helpers below write a 400 response and return false when the input is invalid.

func readPathID(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	id, err := strconv.Atoi(r.PathValue(name))
	if err != nil {
		http.Error(w, "invalid "+name+" in URL", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20)) // 1 MB
	if err != nil || json.Unmarshal(body, v) != nil {
		http.Error(w, "invalid or too large JSON body", http.StatusBadRequest)
		return false
	}
	return true
}

// respond writes body as JSON, or the error response that matches err.
func respond(w http.ResponseWriter, status int, body any, err error) {
	var outOfStock store.OutOfStockError
	switch {
	case errors.As(err, &outOfStock):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, store.ErrProductNotFound), errors.Is(err, store.ErrNotInCart), errors.Is(err, store.ErrOrderNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, store.ErrTooMany), errors.Is(err, store.ErrCartEmpty):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case err != nil:
		log.Printf("store: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(body)
	}
}
