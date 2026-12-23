package handlers

import (
	"net/http"

	"vibe-shop/internal/store"
)

// ListCategories returns every category as a JSON array, also those without products.
func ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := store.Categories()
	respond(w, http.StatusOK, categories, err)
}

// CreateCategory adds a new category.
func CreateCategory(w http.ResponseWriter, r *http.Request, _ store.User) {
	name, ok := readCategoryName(w, r)
	if !ok {
		return
	}
	category, err := store.CreateCategory(name)
	respond(w, http.StatusCreated, category, err)
}

// RenameCategory changes the name of the category whose id is in the URL.
func RenameCategory(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	name, ok := readCategoryName(w, r)
	if !ok {
		return
	}
	category, err := store.RenameCategory(id, name)
	respond(w, http.StatusOK, category, err)
}

// DeleteCategory deletes the category whose id is in the URL.
func DeleteCategory(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	if err := store.DeleteCategory(id); err != nil {
		respond(w, 0, nil, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readCategoryName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var body struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &body) {
		return "", false
	}
	return checkText(w, "name", body.Name, store.MaxCategoryNameLength)
}
