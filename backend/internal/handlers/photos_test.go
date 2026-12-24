package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"vibe-shop/internal/store"
)

// The first bytes of each kind of file, which is all the API looks at.
const (
	jpegPhoto = "\xff\xd8\xff\xe0 a photo"
	pngPhoto  = "\x89PNG\r\n\x1a\n a photo"
	webpPhoto = "RIFF\x10\x00\x00\x00WEBPVP8 a photo"
)

func photoPath(productID int) string { return fmt.Sprintf("/api/products/%d/photo", productID) }

func putPhoto(productID int, photo string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodPut, photoPath(productID), photo)
}

// photoURLIn returns the photo_url in the answer about one product, "" when it is null.
func photoURLIn(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var product struct {
		PhotoURL *string `json:"photo_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil || !strings.Contains(rec.Body.String(), `"photo_url":`) {
		t.Fatalf("%d %q is not a product with a photo_url: %v", rec.Code, rec.Body, err)
	}
	if product.PhotoURL == nil {
		return ""
	}
	return *product.PhotoURL
}

func addKalem(t *testing.T) store.Product {
	t.Helper()
	removeAddedProducts(t)
	return createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`)
}

func TestPhotoIsStoredReplacedAndDeleted(t *testing.T) {
	id := addKalem(t).ID
	product := fmt.Sprintf("/api/products/%d", id)
	if url := photoURLIn(t, sendAs("", http.MethodGet, product, "")); url != "" {
		t.Errorf("photo_url of a new product = %q, want null", url)
	}
	checkError(t, "read without a photo", sendAs("", http.MethodGet, photoPath(id), ""), http.StatusNotFound, "photo not found")
	checkError(t, "delete without a photo", sendAs(adminToken(), http.MethodDelete, photoPath(id), ""), http.StatusNotFound, "photo not found")

	seen := map[string]bool{}
	for _, photo := range []struct{ content, contentType string }{{jpegPhoto, "image/jpeg"}, {pngPhoto, "image/png"}, {webpPhoto, "image/webp"}} {
		rec := putPhoto(id, photo.content)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"stock":40`) {
			t.Fatalf("%s: %d %q, want 200 and the product as an admin sees it", photo.contentType, rec.Code, rec.Body)
		}
		url := photoURLIn(t, rec)
		if !strings.HasPrefix(url, photoPath(id)+"?v=") || seen[url] {
			t.Errorf("%s: photo_url = %q, want a new address of the photo", photo.contentType, url)
		}
		seen[url] = true
		if got := photoURLIn(t, sendAs("", http.MethodGet, product, "")); got != url {
			t.Errorf("%s: photo_url of the product = %q, want %q", photo.contentType, got, url)
		}
		if list := getList("").Body.String(); !strings.Contains(list, `"photo_url":"`+url+`"`) {
			t.Errorf("%s: the list %q does not have %q", photo.contentType, list, url)
		}
		read := sendAs("", http.MethodGet, url, "")
		if read.Code != http.StatusOK || read.Body.String() != photo.content {
			t.Errorf("%s: read %d %q, want what was sent", photo.contentType, read.Code, read.Body)
		}
		for header, want := range map[string]string{
			"Content-Type": photo.contentType, "X-Content-Type-Options": "nosniff",
			"Content-Length": fmt.Sprint(len(photo.content)), "Cache-Control": "public, max-age=31536000, immutable",
		} {
			if got := read.Header().Get(header); got != want {
				t.Errorf("%s: %s = %q, want %q", photo.contentType, header, got, want)
			}
		}
	}

	// Only the address of the photo as it is now may be kept: another one would show this photo for a year.
	for _, query := range []string{"", "?v=", "?v=old"} {
		if rec := sendAs("", http.MethodGet, photoPath(id)+query, ""); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%q: %d, Cache-Control = %q, want 200 and no-cache", query, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}

	if rec := sendAs(adminToken(), http.MethodDelete, photoPath(id), ""); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("delete: %d %q, want 204 and no body", rec.Code, rec.Body)
	}
	if url := photoURLIn(t, sendAs("", http.MethodGet, product, "")); url != "" {
		t.Errorf("photo_url after deleting = %q, want null", url)
	}
}

func TestTheSamePhotoKeepsItsAddress(t *testing.T) {
	id := addKalem(t).ID
	first := photoURLIn(t, putPhoto(id, jpegPhoto))
	if again := photoURLIn(t, putPhoto(id, jpegPhoto)); again != first {
		t.Errorf("photo_url = %q, want %q again", again, first)
	}
	// Changing the product leaves the photo alone.
	if after := photoURLIn(t, putProduct(fmt.Sprint(id), `{"name": "Kalem 2", "price": 1500, "stock": 40}`)); after != first {
		t.Errorf("photo_url after changing the product = %q, want %q", after, first)
	}
}

func TestPhotoPUTErrorsKeepTheOldPhoto(t *testing.T) {
	id := addKalem(t).ID
	const limit = 1 << 20
	largest := jpegPhoto + strings.Repeat("x", limit-len(jpegPhoto))
	if rec := putPhoto(id, largest); rec.Code != http.StatusOK {
		t.Fatalf("exactly 1 MB: %d %q, want 200", rec.Code, rec.Body)
	}
	const message = "photo must be a JPEG, PNG or WebP file of at most 1 MB"
	for what, photo := range map[string]string{
		"empty": "", "too large": largest + "x", "text": "a photo.jpg", "html": "<html><script>alert(1)</script>",
		"svg": `<svg xmlns="http://www.w3.org/2000/svg"/>`, "gif": "GIF89a a photo", "pdf": "%PDF-1.7",
	} {
		checkError(t, what, putPhoto(id, photo), http.StatusBadRequest, message)
	}
	if rec := sendAs("", http.MethodGet, photoPath(id), ""); rec.Body.String() != largest {
		t.Errorf("the old photo is gone: %d, %d bytes", rec.Code, rec.Body.Len())
	}
}

func TestPhotoRequestErrors(t *testing.T) {
	id := addKalem(t).ID
	customer := tokenFor("photo-customer")
	tests := []struct {
		token, method, path string
		want                int
		message             string
	}{
		{"", http.MethodPut, photoPath(id), http.StatusUnauthorized, ""},
		{"", http.MethodDelete, photoPath(id), http.StatusUnauthorized, ""},
		{customer, http.MethodPut, photoPath(id), http.StatusForbidden, ""},
		{customer, http.MethodDelete, photoPath(id), http.StatusForbidden, ""},
		{customer, http.MethodPut, "/api/products/abc/photo", http.StatusForbidden, ""},
		{adminToken(), http.MethodPut, photoPath(999999), http.StatusNotFound, "product not found"},
		{adminToken(), http.MethodDelete, photoPath(999999), http.StatusNotFound, "product not found"},
		{"", http.MethodGet, photoPath(999999), http.StatusNotFound, "product not found"},
		{adminToken(), http.MethodPut, "/api/products/abc/photo", http.StatusBadRequest, "invalid id in URL"},
		{adminToken(), http.MethodDelete, "/api/products/abc/photo", http.StatusBadRequest, "invalid id in URL"},
		{"", http.MethodGet, "/api/products/abc/photo", http.StatusBadRequest, "invalid id in URL"},
		{adminToken(), http.MethodPost, photoPath(id), http.StatusMethodNotAllowed, ""},
	}
	for _, tt := range tests {
		rec := sendAs(tt.token, tt.method, tt.path, jpegPhoto)
		if rec.Code != tt.want || tt.message != "" && rec.Body.String() != tt.message+"\n" {
			t.Errorf("%s %s: %d %q, want %d %q", tt.method, tt.path, rec.Code, rec.Body, tt.want, tt.message)
		}
	}
	if rec := sendAs("", http.MethodGet, photoPath(id), ""); rec.Code != http.StatusNotFound {
		t.Errorf("a refused request stored a photo: %d", rec.Code)
	}
}

func TestProductDELETERemovesItsPhoto(t *testing.T) {
	id := addKalem(t).ID
	putPhoto(id, jpegPhoto)
	if rec := sendProduct(http.MethodDelete, fmt.Sprint(id)); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %q, want 204", rec.Code, rec.Body)
	}
	checkError(t, "read", sendAs("", http.MethodGet, photoPath(id), ""), http.StatusNotFound, "product not found")
	if n := queryText(t, "SELECT count(*) FROM product_photos WHERE product_id = ?", id); n != "0" {
		t.Errorf("%s photos are left without a product", n)
	}
}

// Photos are sent and removed while the product is deleted, for products with and without a photo.
func TestPhotosAtTheSameTimeAsProductDELETE(t *testing.T) {
	removeAddedProducts(t)
	for round := range 30 {
		id := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`).ID
		if round%2 == 0 {
			putPhoto(id, webpPhoto)
		}
		var wg sync.WaitGroup
		for _, photo := range []string{jpegPhoto, pngPhoto, jpegPhoto, pngPhoto} {
			wg.Go(func() {
				if rec := putPhoto(id, photo); rec.Code != http.StatusOK && rec.Code != http.StatusNotFound {
					t.Errorf("put: %d %q, want 200 or 404", rec.Code, rec.Body)
				}
			})
		}
		wg.Go(func() {
			if rec := sendAs(adminToken(), http.MethodDelete, photoPath(id), ""); rec.Code != http.StatusNoContent && rec.Code != http.StatusNotFound {
				t.Errorf("delete the photo: %d %q, want 204 or 404", rec.Code, rec.Body)
			}
		})
		wg.Go(func() {
			if rec := sendProduct(http.MethodDelete, fmt.Sprint(id)); rec.Code != http.StatusNoContent {
				t.Errorf("delete: %d %q, want 204", rec.Code, rec.Body)
			}
		})
		wg.Wait()
	}
	if n := queryText(t, "SELECT count(*) FROM product_photos WHERE product_id > 3"); n != "0" {
		t.Errorf("%s photos are left without a product", n)
	}
}

// itemPhotos returns the photo_url of every item in the answer about a cart or orders, "" when it is null.
func itemPhotos(rec *httptest.ResponseRecorder) []string {
	urls := []string{}
	for _, part := range strings.Split(rec.Body.String(), `"photo_url":`)[1:] {
		value := part[:strings.IndexAny(part, ",}")]
		urls = append(urls, strings.Trim(strings.Replace(value, "null", "", 1), `"`))
	}
	return urls
}

// An order shows the photo the product has now, not the one from when it was ordered.
func TestCartsAndOrdersShowThePhoto(t *testing.T) {
	pen := addKalem(t).ID
	userID := newUser(t)
	add := func() *httptest.ResponseRecorder {
		addItem(userID, `{"product_id": 2, "quantity": 1}`)
		return addItem(userID, fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, pen))
	}
	mug := string(wantProducts[1].PhotoURL)
	check := func(what string, rec *httptest.ResponseRecorder, want ...string) {
		t.Helper()
		if got := itemPhotos(rec); !slices.Equal(got, want) {
			t.Errorf("%s: photos = %q, want %q", what, got, want)
		}
	}

	check("cart", add(), mug, "")
	first := photoURLIn(t, putPhoto(pen, jpegPhoto))
	check("cart with a photo", sendAsUser(userID, http.MethodGet, "/api/cart", ""), mug, first)
	check("new order", placeOrder(userID), mug, first)
	add()
	order := orderCart(t, userID)

	second := photoURLIn(t, putPhoto(pen, pngPhoto))
	checkOrders := func(what, photo string) {
		t.Helper()
		check(what+", own orders", sendAsUser(userID, http.MethodGet, "/api/orders", ""), mug, photo, mug, photo)
		check(what+", one order", getOrder(order.ID), mug, photo)
		check(what+", status", putStatus(fmt.Sprint(order.ID), `{"status": "shipped"}`), mug, photo)
		if all := getAdminOrders("").Body.String(); photo != "" && strings.Count(all, photo) != 2 || strings.Contains(all, first) {
			t.Errorf("%s, all orders: want %q twice and not the old photo: %s", what, photo, all)
		}
	}
	checkOrders("another photo", second)
	if rec := sendProduct(http.MethodDelete, fmt.Sprint(pen)); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %q", rec.Code, rec.Body)
	}
	checkOrders("deleted product", "")
}

func TestOpenGivesProductsFromV14TheirPhotosOnce(t *testing.T) {
	dsn := useNewDatabase(t, "photos_from_v14")
	reopen(t, dsn)
	// As V14 left it: no photo table. One sample was renamed, one was deleted, and the shop has a product of its own.
	execSQLIn(t, dsn, "DROP TABLE product_photos")
	execSQLIn(t, dsn, "DELETE FROM products WHERE id = 3")
	execSQLIn(t, dsn, "UPDATE products SET name = 'Bardak' WHERE id = 2")
	execSQLIn(t, dsn, "INSERT INTO products (name, price, stock) VALUES ('Kalem', 1500, 40)")
	check := func(what string, want ...store.PhotoURL) {
		t.Helper()
		reopen(t, dsn)
		products, err := allProducts()
		if err != nil {
			t.Fatal(err)
		}
		got := []store.PhotoURL{}
		for _, product := range products {
			got = append(got, product.PhotoURL)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: photos = %q, want %q", what, got, want)
		}
	}
	shirt, mug := wantProducts[0].PhotoURL, wantProducts[1].PhotoURL
	check("first time", shirt, mug, "")
	if rec := sendAs("", http.MethodGet, string(mug), ""); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/webp" {
		t.Errorf("the photo: %d, %q, want a WebP file", rec.Code, rec.Header().Get("Content-Type"))
	}
	if err := store.DeletePhoto(1); err != nil {
		t.Fatal(err)
	}
	check("after removing one", "", mug, "")
}
