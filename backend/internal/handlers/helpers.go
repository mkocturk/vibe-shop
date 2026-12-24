package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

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

// readQueryNumber reads a number from 1 up from the query of the URL. It returns nil when the parameter is not there.
func readQueryNumber(w http.ResponseWriter, r *http.Request, name string) (*int, bool) {
	query := r.URL.Query()
	if !query.Has(name) {
		return nil, true
	}
	n, err := strconv.Atoi(query.Get(name))
	if err != nil || n < 1 {
		http.Error(w, name+" must be a whole number, at least 1", http.StatusBadRequest)
		return nil, false
	}
	return &n, true
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20)) // 1 MB
	if err != nil || json.Unmarshal(body, v) != nil {
		http.Error(w, "invalid or too large JSON body", http.StatusBadRequest)
		return false
	}
	return true
}

// checkText returns the text of the named field without the spaces around it.
func checkText(w http.ResponseWriter, field, text string, maxLength int) (string, bool) {
	text = strings.TrimSpace(text)
	// PostgreSQL cannot store a zero byte in text.
	if text == "" || utf8.RuneCountInString(text) > maxLength || strings.Contains(text, "\x00") {
		http.Error(w, fmt.Sprintf("%s must be between 1 and %d characters, without \\u0000", field, maxLength), http.StatusBadRequest)
		return "", false
	}
	return text, true
}

// respond writes body as JSON, or the error response that matches err.
func respond(w http.ResponseWriter, status int, body any, err error) {
	var outOfStock store.OutOfStockError
	switch {
	case errors.As(err, &outOfStock), errors.Is(err, store.ErrCategoryExists), errors.Is(err, store.ErrCategoryNotEmpty), errors.Is(err, store.ErrStockChanged),
		errors.Is(err, store.ErrOrderShipped), errors.Is(err, store.ErrOrderCancelled):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, store.ErrProductNotFound), errors.Is(err, store.ErrNotInCart), errors.Is(err, store.ErrOrderNotFound), errors.Is(err, store.ErrCategoryNotFound), errors.Is(err, store.ErrPhotoNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, store.ErrTooMany), errors.Is(err, store.ErrCartEmpty), errors.Is(err, store.ErrRestockItems),
		errors.Is(err, store.ErrRestockQuantity), errors.Is(err, store.ErrReasonRequired), errors.Is(err, store.ErrReasonExtra):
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
