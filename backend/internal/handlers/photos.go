package handlers

import (
	"io"
	"net/http"
	"strconv"

	"vibe-shop/internal/store"
)

// GetPhoto returns the photo of the product whose id is in the URL.
func GetPhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	photo, err := store.PhotoOf(id)
	if err != nil {
		respond(w, 0, nil, err)
		return
	}
	// Only the address of this very photo may be kept. With an older one, asked for just as the photo changed,
	// the browser would show the new photo under the old address for a year.
	caching := "no-cache"
	if r.URL.Query().Get("v") == photo.Version {
		caching = "public, max-age=31536000, immutable"
	}
	w.Header().Set("Cache-Control", caching)
	w.Header().Set("Content-Type", photo.ContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(photo.Content)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(photo.Content)
}

// SetPhoto gives the product whose id is in the URL the photo in the body, in place of the one it may have.
func SetPhoto(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	content, err := io.ReadAll(http.MaxBytesReader(w, r.Body, store.MaxPhotoSize))
	contentType := http.DetectContentType(content) // what the sender says it is does not count
	if err != nil || contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		http.Error(w, "photo must be a JPEG, PNG or WebP file of at most 1 MB", http.StatusBadRequest)
		return
	}
	product, err := store.SetPhoto(id, contentType, content)
	respond(w, http.StatusOK, product.WithStock(), err)
}

// DeletePhoto takes the photo away from the product whose id is in the URL.
func DeletePhoto(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	if err := store.DeletePhoto(id); err != nil {
		respond(w, 0, nil, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
