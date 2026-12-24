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

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"vibe-shop/internal/store"
)

// newUser adds a customer directly to the test database and returns the id.
func newUser(t *testing.T) int {
	t.Helper()
	db, err := gorm.Open(postgres.Open(testDSN), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := db.DB(); err == nil {
		defer conn.Close()
	}
	var id int
	err = db.Raw(`
		WITH new AS (SELECT nextval('users_id_seq') AS id)
		INSERT INTO users (id, keycloak_id) SELECT id, 'user-' || id FROM new RETURNING id`).Scan(&id).Error
	if err != nil {
		t.Fatal(err)
	}
	// Every test that orders makes its user here; the shared samples get their stock back.
	t.Cleanup(func() { execSQL(t, "UPDATE products SET stock = 100 WHERE id <= 3") })
	return id
}

// sendAsUser sends a request as a customer made by newUser and returns the response.
func sendAsUser(userID int, method, path, body string) *httptest.ResponseRecorder {
	return sendAs(tokenFor(fmt.Sprintf("user-%d", userID)), method, path, body)
}

func TestCartGETIsEmptyAtFirst(t *testing.T) {
	rec := sendAsUser(newUser(t), http.MethodGet, "/api/cart", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	// The raw text is compared because items must be [], not null.
	if want := `{"items":[],"total":0,"total_text":"0,00 TL"}` + "\n"; rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
}

// Every request that needs a login, with mistakes in some of them: the login is checked first.
func TestCartAndOrderNeedLogin(t *testing.T) {
	for _, tt := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/cart", ""},
		{http.MethodPost, "/api/cart/items", `{"product_id": 2, "quantity": 1}`},
		{http.MethodPost, "/api/cart/items", "not json"},
		{http.MethodPut, "/api/cart/items/2", `{"quantity": 1}`},
		{http.MethodPut, "/api/cart/items/abc", "not json"},
		{http.MethodDelete, "/api/cart/items/2", ""},
		{http.MethodPost, "/api/orders", ""},
		{http.MethodGet, "/api/orders", ""},
	} {
		if rec := sendAs("", tt.method, tt.path, tt.body); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, http.StatusUnauthorized)
		}
	}
}

func TestAdminCanShop(t *testing.T) {
	if rec := sendAs(adminToken(), http.MethodPost, "/api/cart/items", `{"product_id": 2, "quantity": 1}`); rec.Code != http.StatusOK {
		t.Fatalf("add: status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	if rec := sendAs(adminToken(), http.MethodPost, "/api/orders", orderBody); rec.Code != http.StatusCreated {
		t.Errorf("order: status = %d, want %d, body %q", rec.Code, http.StatusCreated, rec.Body)
	}
}

func TestOldCartPathsAreGone(t *testing.T) {
	id := newUser(t)
	for _, tt := range []struct{ method, path string }{
		{http.MethodPost, "/api/carts"},
		{http.MethodGet, "/api/carts/1"},
		{http.MethodPost, "/api/carts/1/items"},
		{http.MethodPut, "/api/carts/1/items/2"},
		{http.MethodDelete, "/api/carts/1/items/2"},
	} {
		if rec := sendAsUser(id, tt.method, tt.path, ""); rec.Code != http.StatusNotFound {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, http.StatusNotFound)
		}
	}
}

// addItem adds a product to the user's cart through the API and returns the response.
func addItem(userID int, body string) *httptest.ResponseRecorder {
	return sendAsUser(userID, http.MethodPost, "/api/cart/items", body)
}

// checkCart fails the test unless GET returns exactly these items and this total. The sample products must have their photos.
func checkCart(t *testing.T, userID int, wantItems []store.CartItem, wantTotal int) {
	t.Helper()
	rec := sendAsUser(userID, http.MethodGet, "/api/cart", "")

	var cart store.Cart
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("body %q is not a JSON cart: %v", rec.Body, err)
	}
	wantItems = slices.Clone(wantItems)
	for i := range wantItems {
		if id := wantItems[i].ProductID; id <= 3 {
			wantItems[i].PhotoURL = wantProducts[id-1].PhotoURL
		}
	}
	if !slices.Equal(cart.Items, wantItems) {
		t.Errorf("items = %v, want %v", cart.Items, wantItems)
	}
	if cart.Total != wantTotal {
		t.Errorf("total = %d, want %d", cart.Total, wantTotal)
	}
}

func TestCartItemPOSTReturnsUpdatedCart(t *testing.T) {
	id := newUser(t)
	rec := addItem(id, `{"product_id": 2, "quantity": 2}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	want := `{"items":[{"product_id":2,"name":"Kupa","price":8990,"price_text":"89,90 TL","quantity":2,"subtotal":17980,"subtotal_text":"179,80 TL","photo_url":"` + string(wantProducts[1].PhotoURL) + `"}],"total":17980,"total_text":"179,80 TL"}` + "\n"
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
}

func TestCartItemPOSTSameProductAddsQuantities(t *testing.T) {
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 2}`)
	addItem(id, `{"product_id": 2, "quantity": 1}`)

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 3, Subtotal: 26970, SubtotalText: "269,70 TL"}}, 26970)
}

func TestCartItemsAreOrderedByProductAndKeptPerUser(t *testing.T) {
	id, other := newUser(t), newUser(t)
	addItem(id, `{"product_id": 3, "quantity": 2}`)
	addItem(id, `{"product_id": 1, "quantity": 1}`)
	addItem(other, `{"product_id": 2, "quantity": 1}`)

	checkCart(t, id, []store.CartItem{
		{ProductID: 1, Name: "Tişört", Price: 19999, PriceText: "199,99 TL", Quantity: 1, Subtotal: 19999, SubtotalText: "199,99 TL"},
		{ProductID: 3, Name: "Defter", Price: 4500, PriceText: "45,00 TL", Quantity: 2, Subtotal: 9000, SubtotalText: "90,00 TL"},
	}, 28999)
}

func TestCartItemPOSTAtTheSameTimeLosesNothing(t *testing.T) {
	id := newUser(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { addItem(id, `{"product_id": 2, "quantity": 1}`) })
	}
	wg.Wait()

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 20, Subtotal: 179800, SubtotalText: "1.798,00 TL"}}, 179800)
}

func TestCartItemPOSTAllowsUpTo100(t *testing.T) {
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 99}`)

	if rec := addItem(id, `{"product_id": 2, "quantity": 2}`); rec.Code != http.StatusBadRequest {
		t.Errorf("99 + 2: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 99, Subtotal: 890010, SubtotalText: "8.900,10 TL"}}, 890010)

	if rec := addItem(id, `{"product_id": 2, "quantity": 1}`); rec.Code != http.StatusOK {
		t.Errorf("99 + 1: status = %d, want %d", rec.Code, http.StatusOK)
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 100, Subtotal: 899000, SubtotalText: "8.990,00 TL"}}, 899000)
}

func TestCartItemPOSTErrorsLeaveCartUnchanged(t *testing.T) {
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 1}`)

	tests := []struct {
		body string
		want int
	}{
		{`not json`, http.StatusBadRequest},
		{``, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 1} extra`, http.StatusBadRequest},
		{`{"product_id": 2}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 0}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": -1}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 101}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 1.5}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": "1"}`, http.StatusBadRequest},
		{`{"quantity": 1}`, http.StatusBadRequest},
		{`{"product_id": 0, "quantity": 1}`, http.StatusBadRequest},
		{`{"product_id": -1, "quantity": 1}`, http.StatusBadRequest},
		{`{"product_id": 2, "quantity": 1, "note": "` + strings.Repeat("a", 1<<20) + `"}`, http.StatusBadRequest}, // over 1 MB
		{`{"product_id": 999, "quantity": 1}`, http.StatusNotFound},
	}
	for _, tt := range tests {
		if rec := addItem(id, tt.body); rec.Code != tt.want {
			t.Errorf("%.60q: status = %d, want %d", tt.body, rec.Code, tt.want)
		}
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
}

// setPrice changes a product's price directly in the test database, since the API cannot.
func setPrice(t *testing.T, productID, price int) error {
	t.Helper()
	db, err := gorm.Open(postgres.Open(testDSN), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := db.DB(); err == nil {
		defer conn.Close()
	}
	return db.Exec("UPDATE products SET price = ? WHERE id = ?", price, productID).Error
}

func TestCartShowsNewPriceAfterPriceChange(t *testing.T) {
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 2}`)

	t.Cleanup(func() { setPrice(t, 2, 8990) })
	if err := setPrice(t, 2, 9990); err != nil {
		t.Fatal(err)
	}

	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 9990, PriceText: "99,90 TL", Quantity: 2, Subtotal: 19980, SubtotalText: "199,80 TL"}}, 19980)
}

func TestDatabaseRejectsNegativePrice(t *testing.T) {
	t.Cleanup(func() { setPrice(t, 3, 4500) })
	if err := setPrice(t, 3, -1); err == nil {
		t.Error("price -1 was accepted")
	}
}

// changeItem sends a PUT or DELETE for one product in the user's cart and returns the response.
func changeItem(method string, userID int, productID, body string) *httptest.ResponseRecorder {
	return sendAsUser(userID, method, "/api/cart/items/"+productID, body)
}

func TestCartItemPUTSetsQuantity(t *testing.T) {
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 3}`)

	for _, quantity := range []int{1, 100} {
		rec := changeItem(http.MethodPut, id, "2", fmt.Sprintf(`{"quantity": %d}`, quantity))
		if rec.Code != http.StatusOK {
			t.Fatalf("quantity %d: status = %d, want %d, body %q", quantity, rec.Code, http.StatusOK, rec.Body)
		}
		var cart store.Cart
		if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
			t.Fatalf("body %q is not a JSON cart: %v", rec.Body, err)
		}
		if cart.Total != 8990*quantity {
			t.Errorf("quantity %d: returned total = %d, want %d", quantity, cart.Total, 8990*quantity)
		}
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 100, Subtotal: 899000, SubtotalText: "8.990,00 TL"}}, 899000)
}

func TestCartItemDELETERemovesOnlyThatProduct(t *testing.T) {
	id, other := newUser(t), newUser(t)
	addItem(id, `{"product_id": 1, "quantity": 1}`)
	addItem(id, `{"product_id": 2, "quantity": 3}`)
	addItem(other, `{"product_id": 2, "quantity": 1}`)

	rec := changeItem(http.MethodDelete, id, "2", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	want := `{"items":[{"product_id":1,"name":"Tişört","price":19999,"price_text":"199,99 TL","quantity":1,"subtotal":19999,"subtotal_text":"199,99 TL","photo_url":"` + string(wantProducts[0].PhotoURL) + `"}],"total":19999,"total_text":"199,99 TL"}` + "\n"
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
	checkCart(t, other, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
}

func TestCartItemChangeErrorsLeaveCartUnchanged(t *testing.T) {
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 3}`)

	tests := []struct {
		method, product, body string
		want                  int
	}{
		{http.MethodPut, "abc", `{"quantity": 1}`, http.StatusBadRequest},
		{http.MethodPut, "2", `not json`, http.StatusBadRequest},
		{http.MethodPut, "2", `{}`, http.StatusBadRequest},
		{http.MethodPut, "2", `{"quantity": 0}`, http.StatusBadRequest},
		{http.MethodPut, "2", `{"quantity": -1}`, http.StatusBadRequest},
		{http.MethodPut, "2", `{"quantity": 101}`, http.StatusBadRequest},
		{http.MethodPut, "2", `{"quantity": 1, "note": "` + strings.Repeat("a", 1<<20) + `"}`, http.StatusBadRequest}, // over 1 MB
		{http.MethodPut, "1", `{"quantity": 1}`, http.StatusNotFound},
		{http.MethodPut, "999", `{"quantity": 1}`, http.StatusNotFound},
		{http.MethodDelete, "abc", "", http.StatusBadRequest},
		{http.MethodDelete, "1", "", http.StatusNotFound},
		{http.MethodPatch, "2", `{"quantity": 1}`, http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		if rec := changeItem(tt.method, id, tt.product, tt.body); rec.Code != tt.want {
			t.Errorf("%s product %s %.40q: status = %d, want %d", tt.method, tt.product, tt.body, rec.Code, tt.want)
		}
	}
	checkCart(t, id, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 3, Subtotal: 26970, SubtotalText: "269,70 TL"}}, 26970)
}

// kalemItem is the cart line of quantity Kalem pens at 15,00 TL.
func kalemItem(productID, quantity int) []store.CartItem {
	return []store.CartItem{{ProductID: productID, Name: "Kalem", Price: 1500, PriceText: "15,00 TL", Quantity: quantity,
		Subtotal: 1500 * quantity, SubtotalText: fmt.Sprintf("%d,00 TL", 15*quantity)}}
}

// checkOutOfStock fails the test unless rec is the 409 that names the product and says nothing of the count.
func checkOutOfStock(t *testing.T, what string, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusConflict || rec.Body.String() != "not enough stock: Kalem\n" {
		t.Errorf("%s: %d %q, want %d %q", what, rec.Code, rec.Body, http.StatusConflict, "not enough stock: Kalem\n")
	}
}

func TestCartCannotHoldMoreThanTheStock(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 2}`)
	id := newUser(t)

	if rec := addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, kalem.ID)); rec.Code != http.StatusOK {
		t.Fatalf("2 of 2: status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	checkOutOfStock(t, "2 + 1 of 2", addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, kalem.ID)))
	checkOutOfStock(t, "PUT 3 of 2", changeItem(http.MethodPut, id, fmt.Sprint(kalem.ID), `{"quantity": 3}`))
	checkCart(t, id, kalemItem(kalem.ID, 2), 3000)

	if rec := changeItem(http.MethodPut, id, fmt.Sprint(kalem.ID), `{"quantity": 1}`); rec.Code != http.StatusOK {
		t.Errorf("PUT 1 of 2: status = %d, want %d", rec.Code, http.StatusOK)
	}
	// Another customer is not held back by what is in someone else's cart.
	other := newUser(t)
	if rec := addItem(other, fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, kalem.ID)); rec.Code != http.StatusOK {
		t.Errorf("another cart, 2 of 2: status = %d, want %d", rec.Code, http.StatusOK)
	}

	// The admin may lower the stock below what a cart holds; the cart stays, but cannot grow.
	if rec := putProduct(fmt.Sprint(kalem.ID), `{"name": "Kalem", "price": 1500, "stock": 0}`); rec.Code != http.StatusOK {
		t.Fatalf("stock 0: status = %d, want %d", rec.Code, http.StatusOK)
	}
	checkCart(t, id, kalemItem(kalem.ID, 1), 1500)
	checkOutOfStock(t, "PUT 1 of 0", changeItem(http.MethodPut, id, fmt.Sprint(kalem.ID), `{"quantity": 1}`))
	checkOutOfStock(t, "a new cart, 1 of 0", addItem(newUser(t), fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, kalem.ID)))
	if rec := changeItem(http.MethodDelete, id, fmt.Sprint(kalem.ID), ""); rec.Code != http.StatusOK {
		t.Errorf("DELETE with stock 0: status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestCartStockIsCheckedAfterOtherErrors(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 5}`)
	plenty := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 1000000}`)
	id := newUser(t)
	addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 5}`, kalem.ID))
	addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 99}`, plenty.ID))

	for _, tt := range []struct {
		what string
		rec  *httptest.ResponseRecorder
		want int
	}{
		{"101 at once", addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 101}`, kalem.ID)), http.StatusBadRequest},
		{"5 + 96 is over 100 and over the stock", addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 96}`, kalem.ID)), http.StatusBadRequest},
		{"99 + 2 with plenty of stock", addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, plenty.ID)), http.StatusBadRequest},
		{"PUT 101", changeItem(http.MethodPut, id, fmt.Sprint(kalem.ID), `{"quantity": 101}`), http.StatusBadRequest},
		{"PUT, not in the cart", changeItem(http.MethodPut, id, "1", `{"quantity": 1}`), http.StatusNotFound},
		{"no such product", addItem(id, `{"product_id": 999999, "quantity": 1}`), http.StatusNotFound},
	} {
		if tt.rec.Code != tt.want {
			t.Errorf("%s: status = %d, want %d", tt.what, tt.rec.Code, tt.want)
		}
	}
}

func TestCartItemPOSTAtTheSameTimeStaysWithinStock(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 5}`)
	id := newUser(t)
	codes := make(chan int, 20)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { codes <- addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, kalem.ID)).Code })
	}
	wg.Wait()
	close(codes)

	count := map[int]int{}
	for code := range codes {
		count[code]++
	}
	if count[http.StatusOK] != 5 || count[http.StatusConflict] != 15 {
		t.Errorf("codes = %v, want 5 × 200 and 15 × 409", count)
	}
	checkCart(t, id, kalemItem(kalem.ID, 5), 7500)
}
