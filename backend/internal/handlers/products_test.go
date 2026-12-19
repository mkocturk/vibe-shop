package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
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
	if err := store.EnsureAdmin("admin", testAdminPassword); err != nil {
		log.Panic(err)
	}
	if err := SetJWTSecret(testSecret); err != nil {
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

func TestProductsDELETEReturnsMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/products", nil))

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

// postProduct, as the admin, sends POST /api/products with the given body and returns the response.
func postProduct(body string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodPost, "/api/products", body)
}

// createProduct adds a product, fails the test unless that works, and returns the product.
func createProduct(t *testing.T, body string) store.Product {
	t.Helper()
	rec := postProduct(body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%.60q: status = %d, want %d, body %q", body, rec.Code, http.StatusCreated, rec.Body)
	}
	var product store.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatalf("body %q is not a JSON product: %v", rec.Body, err)
	}
	return product
}

// removeAddedProducts leaves only the sample products when the test ends, since other tests compare the whole list.
func removeAddedProducts(t *testing.T) {
	t.Cleanup(func() {
		execSQL(t, "DELETE FROM cart_items WHERE product_id > 3")
		execSQL(t, "DELETE FROM products WHERE id > 3")
	})
}

func TestProductPOSTAddsProduct(t *testing.T) {
	removeAddedProducts(t)
	rec := postProduct(`{"name": "  Kalem ", "price": 1500}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusCreated, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	var product store.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatalf("body %q is not a JSON product: %v", rec.Body, err)
	}
	if product.ID <= 3 {
		t.Errorf("id = %d, want a new number", product.ID)
	}
	want := fmt.Sprintf(`{"id":%d,"name":"Kalem","price":1500,"price_text":"15,00 TL"}`+"\n", product.ID)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}

	got := httptest.NewRecorder()
	newMux().ServeHTTP(got, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/products/%d", product.ID), nil))
	if got.Body.String() != want {
		t.Errorf("GET body = %q, want %q", got.Body, want)
	}
	cartID := openCart(t)
	addItem(cartID, fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, product.ID))
	checkCart(t, cartID, []store.CartItem{{ProductID: product.ID, Name: "Kalem", Price: 1500, PriceText: "15,00 TL", Quantity: 2, Subtotal: 3000, SubtotalText: "30,00 TL"}}, 3000)
}

func TestProductPOSTAcceptsLimitsAndRepeatedNames(t *testing.T) {
	removeAddedProducts(t)
	long := strings.Repeat("ş", 100) // 100 characters, 200 bytes

	first := createProduct(t, `{"name": "K", "price": 1}`)
	second := createProduct(t, `{"name": "K", "price": 100000000}`)
	if first.ID == second.ID {
		t.Errorf("both products have id %d", first.ID)
	}
	if second.PriceText != "1.000.000,00 TL" {
		t.Errorf("price_text = %q, want %q", second.PriceText, "1.000.000,00 TL")
	}
	if got := createProduct(t, `{"name": " `+long+` ", "price": 1}`); got.Name != long {
		t.Errorf("name = %q, want %q", got.Name, long)
	}
}

// badProductBodies are the bodies that adding and updating a product must reject with 400.
var badProductBodies = []string{
	`not json`,
	``,
	`{}`,
	`{"price": 1500}`,
	`{"name": "Kalem"}`,
	`{"name": "", "price": 1500}`,
	`{"name": "   ", "price": 1500}`,
	`{"name": "` + strings.Repeat("ş", 101) + `", "price": 1500}`,
	`{"name": "Ka\u0000lem", "price": 1500}`,
	`{"name": 5, "price": 1500}`,
	`{"name": "Kalem", "price": 0}`,
	`{"name": "Kalem", "price": -1}`,
	`{"name": "Kalem", "price": 100000001}`,
	`{"name": "Kalem", "price": 1.5}`,
	`{"name": "Kalem", "price": "1500"}`,
	`{"name": "Kalem", "price": 1500, "note": "` + strings.Repeat("a", 1<<20) + `"}`, // over 1 MB
}

func TestProductPOSTErrorsAddNothing(t *testing.T) {
	removeAddedProducts(t)
	for _, body := range badProductBodies {
		if rec := postProduct(body); rec.Code != http.StatusBadRequest {
			t.Errorf("%.60q: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
		}
	}
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

// useNewDatabase creates an empty database on the test server and returns its address.
// When the test ends, the store goes back to the shared one.
func useNewDatabase(t *testing.T, name string) string {
	t.Helper()
	execSQL(t, "CREATE DATABASE "+name)
	address, err := url.Parse(testDSN)
	if err != nil {
		t.Fatal(err)
	}
	address.Path = "/" + name
	t.Cleanup(func() { reopen(t, testDSN) })
	return address.String()
}

// reopen does what restarting the server does.
func reopen(t *testing.T, dsn string) {
	t.Helper()
	if err := store.Open(dsn); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureAdmin("admin", testAdminPassword); err != nil {
		t.Fatal(err)
	}
}

func TestOpenNumbersProductsInDatabaseFromV5(t *testing.T) {
	dsn := useNewDatabase(t, "from_v5")
	// The products table as V5 created it: numbers are not given by the database.
	execSQLIn(t, dsn, `CREATE TABLE products (id bigint PRIMARY KEY, name text NOT NULL, price bigint NOT NULL,
		CONSTRAINT chk_products_price CHECK (price >= 0))`)
	execSQLIn(t, dsn, "INSERT INTO products VALUES (1, 'Tişört', 19999), (2, 'Kupa', 8990), (3, 'Defter', 4500)")

	reopen(t, dsn)
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
	if got := createProduct(t, `{"name": "Kalem", "price": 1500}`); got.ID != 4 {
		t.Errorf("first new id = %d, want 4", got.ID)
	}

	execSQLIn(t, dsn, "DELETE FROM products WHERE id = 4")
	reopen(t, dsn)
	if got := createProduct(t, `{"name": "Kalem", "price": 1500}`); got.ID != 5 {
		t.Errorf("id after deleting 4 = %d, want 5", got.ID)
	}
}

func TestOpenAddsSamplesOnlyWhenThereAreNoProducts(t *testing.T) {
	dsn := useNewDatabase(t, "samples")
	reopen(t, dsn)
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantProducts) {
		t.Errorf("new database: products = %v, %v, want %v", got, err, wantProducts)
	}

	execSQLIn(t, dsn, "DELETE FROM products WHERE id = 2")
	reopen(t, dsn)
	if got, err := store.Products(); err != nil || !slices.Equal(got, []store.Product{wantProducts[0], wantProducts[2]}) {
		t.Errorf("after deleting one: products = %v, %v", got, err)
	}

	execSQLIn(t, dsn, "DELETE FROM products")
	reopen(t, dsn)
	got, err := store.Products()
	if err != nil || len(got) != 3 || got[0].ID <= 3 || got[0].Name != "Tişört" || got[1].Name != "Kupa" || got[2].Name != "Defter" {
		t.Errorf("after deleting all: products = %v, %v, want the three samples with new numbers", got, err)
	}
}

// putProduct, as the admin, sends PUT /api/products/{id} with the given body and returns the response.
func putProduct(id, body string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodPut, "/api/products/"+id, body)
}

func TestProductPUTChangesOnlyThatProduct(t *testing.T) {
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500}`)

	rec := putProduct(fmt.Sprint(product.ID), `{"name": " Dolma Kalem ", "price": 2500}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	want := fmt.Sprintf(`{"id":%d,"name":"Dolma Kalem","price":2500,"price_text":"25,00 TL"}`+"\n", product.ID)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
	wantAll := append(slices.Clone(wantProducts), store.Product{ID: product.ID, Name: "Dolma Kalem", Price: 2500, PriceText: "25,00 TL"})
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantAll) {
		t.Errorf("products = %v, %v, want %v", got, err, wantAll)
	}
}

func TestProductPUTChangesCartsButNotOrders(t *testing.T) {
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500}`)
	item := fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, product.ID)
	ordered, open := openCart(t), openCart(t)
	addItem(ordered, item)
	addItem(open, item)
	order := orderCart(t, ordered)
	before := getOrder(order.ID).Body.String()

	if rec := putProduct(fmt.Sprint(product.ID), `{"name": "Dolma Kalem", "price": 2500}`); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	checkCart(t, open, []store.CartItem{{ProductID: product.ID, Name: "Dolma Kalem", Price: 2500, PriceText: "25,00 TL", Quantity: 2, Subtotal: 5000, SubtotalText: "50,00 TL"}}, 5000)
	if after := getOrder(order.ID).Body.String(); after != before {
		t.Errorf("order after the change = %q, want %q", after, before)
	}
}

func TestProductPUTErrorsChangeNothing(t *testing.T) {
	for _, body := range badProductBodies {
		if rec := putProduct("2", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%.60q: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
		}
	}
	valid := `{"name": "Kalem", "price": 1500}`
	if rec := putProduct("abc", valid); rec.Code != http.StatusBadRequest {
		t.Errorf("id abc: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	for _, id := range []string{"0", "999999"} {
		if rec := putProduct(id, valid); rec.Code != http.StatusNotFound || rec.Body.String() != "product not found\n" {
			t.Errorf("id %s: %d %q, want %d %q", id, rec.Code, rec.Body, http.StatusNotFound, "product not found\n")
		}
	}
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

// sendProduct, as the admin, sends a request without a body to /api/products/{id} and returns the response.
func sendProduct(method, id string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), method, "/api/products/"+id, "")
}

func TestProductDELETERemovesProduct(t *testing.T) {
	removeAddedProducts(t)
	id := fmt.Sprint(createProduct(t, `{"name": "Kalem", "price": 1500}`).ID)

	rec := sendProduct(http.MethodDelete, id)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("response = %d %q, want %d and no body", rec.Code, rec.Body, http.StatusNoContent)
	}
	if rec := sendProduct(http.MethodGet, id); rec.Code != http.StatusNotFound {
		t.Errorf("GET after deleting: status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if rec := sendProduct(http.MethodDelete, id); rec.Code != http.StatusNotFound || rec.Body.String() != "product not found\n" {
		t.Errorf("deleting again: %d %q, want %d %q", rec.Code, rec.Body, http.StatusNotFound, "product not found\n")
	}
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

func TestProductDELETEEmptiesCartsButKeepsOrders(t *testing.T) {
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500}`)
	item := fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, product.ID)
	ordered, only, mixed := openCart(t), openCart(t), openCart(t)
	for _, cartID := range []int{ordered, only, mixed} {
		addItem(cartID, item)
	}
	addItem(mixed, `{"product_id": 2, "quantity": 1}`)
	order := orderCart(t, ordered)
	before := getOrder(order.ID).Body.String()

	if rec := sendProduct(http.MethodDelete, fmt.Sprint(product.ID)); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusNoContent, rec.Body)
	}
	checkCart(t, only, nil, 0)
	checkCart(t, mixed, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
	if after := getOrder(order.ID).Body.String(); after != before || !strings.Contains(after, `"name":"Kalem","price":1500`) {
		t.Errorf("order after deleting = %q, want %q", after, before)
	}
}

func TestProductDELETEErrors(t *testing.T) {
	tests := []struct {
		method, id string
		want       int
	}{
		{http.MethodDelete, "abc", http.StatusBadRequest},
		{http.MethodDelete, "0", http.StatusNotFound},
		{http.MethodDelete, "999999", http.StatusNotFound},
		{http.MethodPatch, "1", http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		if rec := sendProduct(tt.method, tt.id); rec.Code != tt.want {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.id, rec.Code, tt.want)
		}
	}
}

// A product is deleted while other requests add it to carts and order those carts.
func TestProductDELETEAtTheSameTimeAsCartsAndOrders(t *testing.T) {
	removeAddedProducts(t)
	carts := make([]int, 8)
	for i := range carts {
		carts[i] = openCart(t)
	}
	for range 30 {
		product := createProduct(t, `{"name": "Kalem", "price": 1500}`)
		item := fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, product.ID)

		var wg sync.WaitGroup
		for _, cartID := range carts {
			wg.Go(func() {
				if rec := addItem(cartID, item); rec.Code != http.StatusOK && rec.Code != http.StatusNotFound {
					t.Errorf("add: %d %q, want 200 or 404", rec.Code, rec.Body)
				}
				rec := placeOrder(fmt.Sprintf(`{"cart_id": %d}`, cartID))
				if rec.Code != http.StatusCreated && rec.Code != http.StatusBadRequest {
					t.Errorf("order: %d %q, want 201 or 400", rec.Code, rec.Body)
				}
			})
		}
		wg.Go(func() {
			if rec := sendProduct(http.MethodDelete, fmt.Sprint(product.ID)); rec.Code != http.StatusNoContent {
				t.Errorf("delete: %d %q, want 204", rec.Code, rec.Body)
			}
		})
		wg.Wait()
		for _, cartID := range carts {
			checkCart(t, cartID, nil, 0)
		}
	}
}
