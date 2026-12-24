package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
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
	var stop func()
	sharedKeycloak, stop = startFakeKeycloak(jwk("enc", "enc", "RSA-OAEP", otherKey), jwk("one", "sig", "RS256", testKey))
	defer stop()
	SetKeycloak(testIssuer, sharedKeycloak.url)
	m.Run()
}

// sameProducts compares what an admin sees of the products.
func sameProducts(a, b []store.Product) bool {
	return slices.EqualFunc(a, b, func(a, b store.Product) bool {
		aJSON, _ := json.Marshal(a.WithStock())
		bJSON, _ := json.Marshal(b.WithStock())
		return string(aJSON) == string(bJSON)
	})
}

var wantProducts = []store.Product{
	{ID: 1, Name: "Tişört", Price: 19999, Stock: 100, PriceText: "199,99 TL", InStock: true, Category: &store.Category{ID: 1, Name: "Giyim"}, PhotoURL: samplePhotoURL(1, "tisort")},
	{ID: 2, Name: "Kupa", Price: 8990, Stock: 100, PriceText: "89,90 TL", InStock: true, Category: &store.Category{ID: 2, Name: "Mutfak"}, PhotoURL: samplePhotoURL(2, "kupa")},
	{ID: 3, Name: "Defter", Price: 4500, Stock: 100, PriceText: "45,00 TL", InStock: true, Category: &store.Category{ID: 3, Name: "Kırtasiye"}, PhotoURL: samplePhotoURL(3, "defter")},
}

// samplePhotoURL is the address of a product's photo when it is the sample photo with this name.
func samplePhotoURL(productID int, name string) store.PhotoURL {
	content, err := os.ReadFile("../store/photos/" + name + ".webp")
	if err != nil {
		log.Panic(err)
	}
	return store.PhotoURL(fmt.Sprintf("/api/products/%d/photo?v=%.12s", productID, fmt.Sprintf("%x", sha256.Sum256(content))))
}

// allProducts returns the products of the shop, the oldest first. The tests that use it have at most one page.
func allProducts() ([]store.Product, error) {
	list, err := store.Products(store.ProductQuery{Page: 1})
	slices.Reverse(list.Items)
	return list.Items, err
}

// pageOf is the answer to a list request when these, the oldest first, are all the products.
func pageOf(products []store.Product) store.ProductPage {
	products = slices.Clone(products)
	slices.Reverse(products)
	return store.ProductPage{Items: products, Total: int64(len(products)), Page: 1, PageCount: 1}
}

// publicJSON is what everyone but an admin gets for v: no stock count.
func publicJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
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
	if want := publicJSON(t, pageOf(wantProducts)); rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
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
	got, err := allProducts()
	if err != nil {
		t.Fatal(err)
	}
	if !sameProducts(got, wantProducts) {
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
	if want := `{"id":1,"name":"Tişört","price":19999,"price_text":"199,99 TL","in_stock":true,"category":{"id":1,"name":"Giyim"},"photo_url":"` + string(samplePhotoURL(1, "tisort")) + `"}` + "\n"; rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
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
	rec := postProduct(`{"name": "  Kalem ", "price": 1500, "stock": 40}`)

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
	want := fmt.Sprintf(`{"id":%d,"name":"Kalem","price":1500,"price_text":"15,00 TL","in_stock":true,"category":null,"photo_url":null,"stock":40}`+"\n", product.ID)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}

	got := httptest.NewRecorder()
	newMux().ServeHTTP(got, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/products/%d", product.ID), nil))
	wantPublic := fmt.Sprintf(`{"id":%d,"name":"Kalem","price":1500,"price_text":"15,00 TL","in_stock":true,"category":null,"photo_url":null}`+"\n", product.ID)
	if got.Body.String() != wantPublic {
		t.Errorf("GET body = %q, want %q", got.Body, wantPublic)
	}
	userID := newUser(t)
	addItem(userID, fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, product.ID))
	checkCart(t, userID, []store.CartItem{{ProductID: product.ID, Name: "Kalem", Price: 1500, PriceText: "15,00 TL", Quantity: 2, Subtotal: 3000, SubtotalText: "30,00 TL"}}, 3000)
}

func TestProductPOSTAcceptsLimitsAndRepeatedNames(t *testing.T) {
	removeAddedProducts(t)
	long := strings.Repeat("ş", 100) // 100 characters, 200 bytes

	first := createProduct(t, `{"name": "K", "price": 1, "stock": 40}`)
	second := createProduct(t, `{"name": "K", "price": 100000000, "stock": 40}`)
	if first.ID == second.ID {
		t.Errorf("both products have id %d", first.ID)
	}
	if second.PriceText != "1.000.000,00 TL" {
		t.Errorf("price_text = %q, want %q", second.PriceText, "1.000.000,00 TL")
	}
	if got := createProduct(t, `{"name": " `+long+` ", "price": 1, "stock": 40}`); got.Name != long {
		t.Errorf("name = %q, want %q", got.Name, long)
	}

	for _, stock := range []int{0, 1, 1000000} {
		rec := postProduct(fmt.Sprintf(`{"name": "Kalem", "price": 1500, "stock": %d}`, stock))
		var product store.Product
		json.Unmarshal(rec.Body.Bytes(), &product)
		want := fmt.Sprintf(`{"id":%d,"name":"Kalem","price":1500,"price_text":"15,00 TL","in_stock":%t,"category":null,"photo_url":null,"stock":%d}`+"\n", product.ID, stock > 0, stock)
		if rec.Code != http.StatusCreated || rec.Body.String() != want {
			t.Errorf("stock %d: %d %q, want %d %q", stock, rec.Code, rec.Body, http.StatusCreated, want)
		}
	}
}

// badProductBodies are the bodies that adding and updating a product must reject with 400.
var badProductBodies = []string{
	`not json`,
	``,
	`{}`,
	`{"price": 1500, "stock": 40}`,
	`{"name": "Kalem"}`,
	`{"name": "", "price": 1500, "stock": 40}`,
	`{"name": "   ", "price": 1500, "stock": 40}`,
	`{"name": "` + strings.Repeat("ş", 101) + `", "price": 1500, "stock": 40}`,
	`{"name": "Ka\u0000lem", "price": 1500, "stock": 40}`,
	`{"name": 5, "price": 1500, "stock": 40}`,
	`{"name": "Kalem", "price": 0, "stock": 40}`,
	`{"name": "Kalem", "price": -1, "stock": 40}`,
	`{"name": "Kalem", "price": 100000001, "stock": 40}`,
	`{"name": "Kalem", "price": 1.5, "stock": 40}`,
	`{"name": "Kalem", "price": "1500", "stock": 40}`,
	`{"name": "Kalem", "price": 1500}`,
	`{"name": "Kalem", "price": 1500, "stock": null}`,
	`{"name": "Kalem", "price": 1500, "stock": -1}`,
	`{"name": "Kalem", "price": 1500, "stock": 1000001}`,
	`{"name": "Kalem", "price": 1500, "stock": 1.5}`,
	`{"name": "Kalem", "price": 1500, "stock": "40"}`,
	`{"name": "Kalem", "price": 1500, "stock": 40, "category_id": "1"}`,
	`{"name": "Kalem", "price": 1500, "stock": 40, "category_id": 1.5}`,
	`{"name": "Kalem", "price": 1500, "stock": 40, "category_id": {}}`,
	`{"name": "Kalem", "price": 1500, "note": "` + strings.Repeat("a", 1<<20) + `"}`, // over 1 MB
}

func TestProductPOSTErrorsAddNothing(t *testing.T) {
	removeAddedProducts(t)
	for _, body := range badProductBodies {
		if rec := postProduct(body); rec.Code != http.StatusBadRequest {
			t.Errorf("%.60q: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
		}
	}
	if got, err := allProducts(); err != nil || !sameProducts(got, wantProducts) {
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
}

func TestOpenRefusesDatabaseFromBeforeV8(t *testing.T) {
	for name, table := range map[string]string{
		"from_v6": "CREATE TABLE cart_items (cart_id bigint, product_id bigint, quantity bigint NOT NULL, PRIMARY KEY (cart_id, product_id))",
		"from_v7": "CREATE TABLE users (id bigserial PRIMARY KEY, username text NOT NULL UNIQUE, password_hash text NOT NULL, is_admin boolean NOT NULL)",
	} {
		dsn := useNewDatabase(t, name)
		execSQLIn(t, dsn, table)

		if err := store.Open(dsn); err == nil || !strings.Contains(err.Error(), "docker compose down -v") {
			t.Errorf("%s: error = %v, want one that says how to reset", name, err)
		}
		// Nothing was added: creating the table would fail if it were already there.
		execSQLIn(t, dsn, "CREATE TABLE products (id bigint)")
	}
}

func TestOpenGivesProductsFromV8AHundredInStock(t *testing.T) {
	dsn := useNewDatabase(t, "from_v8")
	execSQLIn(t, dsn, "CREATE TABLE products (id bigserial PRIMARY KEY, name text NOT NULL, price bigint NOT NULL CHECK (price >= 0))")
	execSQLIn(t, dsn, "INSERT INTO products (name, price) VALUES ('Eski', 500)")
	reopen(t, dsn)

	got, err := allProducts()
	want := []store.Product{{ID: 1, Name: "Eski", Price: 500, Stock: 100, PriceText: "5,00 TL", InStock: true, PhotoURL: samplePhotoURL(1, "tisort")}}
	if err != nil || !sameProducts(got, want) {
		t.Errorf("products = %v, %v, want %v", got, err, want)
	}
	// The limits hold in the database too, not only in the handler.
	for _, stock := range []int{-1, 1000001} {
		if _, err := store.CreateProduct("Kalem", 1500, stock, nil); err == nil {
			t.Errorf("stock %d was stored", stock)
		}
	}
}

func TestOpenAddsCategoriesToProductsFromV10(t *testing.T) {
	dsn := useNewDatabase(t, "from_v10")
	execSQLIn(t, dsn, `CREATE TABLE products (id bigserial PRIMARY KEY, name text NOT NULL, price bigint NOT NULL CHECK (price >= 0),
		stock bigint NOT NULL DEFAULT 100 CHECK (stock BETWEEN 0 AND 1000000))`)
	execSQLIn(t, dsn, "INSERT INTO products (name, price, stock) VALUES ('Eski', 500, 7)")
	reopen(t, dsn)

	got, err := allProducts()
	if want := []store.Product{{ID: 1, Name: "Eski", Price: 500, Stock: 7, PriceText: "5,00 TL", InStock: true, PhotoURL: samplePhotoURL(1, "tisort")}}; err != nil || !sameProducts(got, want) {
		t.Errorf("products = %v, %v, want %v", got, err, want)
	}
	// The old table has the foreign key and the index too.
	missing := 999
	if _, err := store.CreateProduct("Kalem", 1500, 1, &missing); err != store.ErrCategoryNotFound {
		t.Errorf("a missing category: error = %v, want %v", err, store.ErrCategoryNotFound)
	}
	execSQLIn(t, dsn, "DROP INDEX idx_products_category_id")
}

func TestOpenAddsIndexesToAnOldDatabase(t *testing.T) {
	dsn := useNewDatabase(t, "indexes")
	reopen(t, dsn)
	for range 2 {
		// Dropping an index that is not there fails. The first time makes the database an old one.
		execSQLIn(t, dsn, "DROP INDEX idx_orders_user_id")
		execSQLIn(t, dsn, "DROP INDEX idx_cart_items_product_id")
		reopen(t, dsn)
	}
}

func TestOpenAddsSamplesOnlyWhenThereAreNoProducts(t *testing.T) {
	dsn := useNewDatabase(t, "samples")
	reopen(t, dsn)
	if got, err := allProducts(); err != nil || !sameProducts(got, wantProducts) {
		t.Errorf("new database: products = %v, %v, want %v", got, err, wantProducts)
	}

	execSQLIn(t, dsn, "DELETE FROM products WHERE id = 2")
	reopen(t, dsn)
	if got, err := allProducts(); err != nil || !sameProducts(got, []store.Product{wantProducts[0], wantProducts[2]}) {
		t.Errorf("after deleting one: products = %v, %v", got, err)
	}

	execSQLIn(t, dsn, "DELETE FROM products")
	reopen(t, dsn)
	got, err := allProducts()
	if err != nil || len(got) != 3 || got[0].ID <= 3 || got[0].Name != "Tişört" || got[1].Name != "Kupa" || got[2].Name != "Defter" {
		t.Errorf("after deleting all: products = %v, %v, want the three samples with new numbers", got, err)
	} else if want := samplePhotoURL(got[1].ID, "kupa"); got[1].PhotoURL != want {
		t.Errorf("after deleting all: photo = %q, want %q", got[1].PhotoURL, want)
	}
}

// putProduct, as the admin, sends PUT /api/products/{id} with the given body and returns the response.
func TestOpenAddsTheSampleCategoriesOnce(t *testing.T) {
	dsn := useNewDatabase(t, "sample_categories")
	reopen(t, dsn)
	want := `[{"id":1,"name":"Giyim","product_count":1},{"id":2,"name":"Mutfak","product_count":1},{"id":3,"name":"Kırtasiye","product_count":1}]`
	if got := listCategories(t); got != want {
		t.Errorf("new database: categories = %s, want %s", got, want)
	}

	// All products are gone, but the categories are still there, one of them written differently.
	execSQLIn(t, dsn, "DELETE FROM products")
	if _, err := store.RenameCategory(3, "KIRTASİYE"); err != nil {
		t.Fatal(err)
	}
	reopen(t, dsn)
	if got, want := listCategories(t), strings.Replace(want, "Kırtasiye", "KIRTASİYE", 1); got != want {
		t.Errorf("opened again: categories = %s, want %s", got, want)
	}
	got, err := allProducts()
	if err != nil || len(got) != 3 || got[2].Category == nil || got[2].Category.ID != 3 {
		t.Errorf("opened again: products = %+v, %v, want the samples in the old categories", got, err)
	}
}

func putProduct(id, body string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodPut, "/api/products/"+id, body)
}

func TestProductPUTChangesOnlyThatProduct(t *testing.T) {
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`)

	rec := putProduct(fmt.Sprint(product.ID), `{"name": " Dolma Kalem ", "price": 2500, "stock": 0}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	want := fmt.Sprintf(`{"id":%d,"name":"Dolma Kalem","price":2500,"price_text":"25,00 TL","in_stock":false,"category":null,"photo_url":null,"stock":0}`+"\n", product.ID)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
	wantAll := append(slices.Clone(wantProducts), store.Product{ID: product.ID, Name: "Dolma Kalem", Price: 2500, Stock: 0, PriceText: "25,00 TL", InStock: false})
	if got, err := allProducts(); err != nil || !sameProducts(got, wantAll) {
		t.Errorf("products = %v, %v, want %v", got, err, wantAll)
	}
}

func TestProductPUTChangesCartsButNotOrders(t *testing.T) {
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`)
	item := fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, product.ID)
	ordered, open := newUser(t), newUser(t)
	addItem(ordered, item)
	addItem(open, item)
	order := orderCart(t, ordered)
	before := getOrder(order.ID).Body.String()

	if rec := putProduct(fmt.Sprint(product.ID), `{"name": "Dolma Kalem", "price": 2500, "stock": 40}`); rec.Code != http.StatusOK {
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
	valid := `{"name": "Kalem", "price": 1500, "stock": 40}`
	if rec := putProduct("abc", valid); rec.Code != http.StatusBadRequest {
		t.Errorf("id abc: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	for _, id := range []string{"0", "999999"} {
		if rec := putProduct(id, valid); rec.Code != http.StatusNotFound || rec.Body.String() != "product not found\n" {
			t.Errorf("id %s: %d %q, want %d %q", id, rec.Code, rec.Body, http.StatusNotFound, "product not found\n")
		}
	}
	if got, err := allProducts(); err != nil || !sameProducts(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

func TestProductPUTWithExpectedStock(t *testing.T) {
	pens := createCategory(t, "Kalemler")
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`)
	id := fmt.Sprint(product.ID)
	buyer := newUser(t)
	addItem(buyer, fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, product.ID))
	orderCart(t, buyer)

	before := sendProduct(http.MethodGet, id).Body.String()
	changed := fmt.Sprintf(`{"name": "Dolma Kalem", "price": 2500, "stock": 40, "category_id": %d, "expected_stock": 40}`, pens.ID)
	checkError(t, "stock sold meanwhile", putProduct(id, changed), http.StatusConflict, "stock has changed")
	if after := sendProduct(http.MethodGet, id).Body.String(); after != before {
		t.Errorf("product after the refused change = %s, want %s", after, before)
	}

	changed = strings.Replace(changed, `"expected_stock": 40`, `"expected_stock": 38`, 1)
	want := fmt.Sprintf(`{"id":%s,"name":"Dolma Kalem","price":2500,"price_text":"25,00 TL","in_stock":true,"category":{"id":%d,"name":"Kalemler"},"photo_url":null,"stock":40}`+"\n", id, pens.ID)
	if rec := putProduct(id, changed); rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("the right stock: %d %q, want 200 %q", rec.Code, rec.Body, want)
	}

	// Zero is a stock like any other, and null is the same as no field.
	for _, body := range []string{
		`{"name": "Kalem", "price": 1500, "stock": 0, "expected_stock": 40}`,
		`{"name": "Kalem", "price": 1500, "stock": 5, "expected_stock": 0}`,
		`{"name": "Kalem", "price": 1500, "stock": 6, "expected_stock": null}`,
	} {
		if rec := putProduct(id, body); rec.Code != http.StatusOK {
			t.Errorf("%s: %d %q, want 200", body, rec.Code, rec.Body)
		}
	}
}

func TestProductPUTWithExpectedStockErrors(t *testing.T) {
	body := func(expected, category string) string {
		return fmt.Sprintf(`{"name": "Kalem", "price": 1500, "stock": 40, "expected_stock": %s, "category_id": %s}`, expected, category)
	}
	for _, expected := range []string{"-1", "1000001"} {
		checkError(t, expected, putProduct("2", body(expected, "null")), http.StatusBadRequest, "expected_stock must be between 0 and 1000000")
	}
	for _, expected := range []string{"1.5", `"100"`, "true"} {
		checkError(t, expected, putProduct("2", body(expected, "null")), http.StatusBadRequest, "invalid or too large JSON body")
	}
	// 400 comes before 404, and 404 before 409.
	checkError(t, "wrong value, missing product", putProduct("999999", body("-1", "null")), http.StatusBadRequest, "expected_stock must be between 0 and 1000000")
	checkError(t, "missing product", putProduct("999999", body("7", "null")), http.StatusNotFound, "product not found")
	checkError(t, "missing category", putProduct("2", body("7", "999999")), http.StatusNotFound, "category not found")
	checkError(t, "other stock", putProduct("2", body("7", "2")), http.StatusConflict, "stock has changed")
	checkProductsUnchanged(t)
}

// The admin saves another price again and again while customers buy. No sale may be lost.
func TestProductPUTWithExpectedStockAtTheSameTimeAsOrders(t *testing.T) {
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 1000}`)
	id := fmt.Sprint(product.ID)
	users := make([]int, 20)
	for i := range users {
		users[i] = newUser(t)
		addItem(users[i], fmt.Sprintf(`{"product_id": %d, "quantity": 3}`, product.ID))
	}

	var wg sync.WaitGroup
	for _, userID := range users {
		wg.Go(func() {
			if rec := placeOrder(userID); rec.Code != http.StatusCreated {
				t.Errorf("order: %d %q, want 201", rec.Code, rec.Body)
			}
		})
	}
	saved := make(chan bool, 5*20)
	for i := range 5 {
		wg.Go(func() {
			for n := range 20 {
				stock := stockOf(t, product.ID)
				rec := putProduct(id, fmt.Sprintf(`{"name": "Kalem", "price": %d, "stock": %s, "expected_stock": %s}`, 1000+100*i+n, stock, stock))
				if rec.Code != http.StatusOK && rec.Code != http.StatusConflict {
					t.Errorf("save: %d %q, want 200 or 409", rec.Code, rec.Body)
				}
				saved <- rec.Code == http.StatusOK
			}
		})
	}
	wg.Wait()
	close(saved)
	count := 0
	for ok := range saved {
		if ok {
			count++
		}
	}
	if got := stockOf(t, product.ID); got != "940" || count == 0 {
		t.Errorf("stock = %s after selling 60 of 1000 with %d saves meanwhile, want 940 and some saves", got, count)
	}
}

// sendProduct, as the admin, sends a request without a body to /api/products/{id} and returns the response.
func sendProduct(method, id string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), method, "/api/products/"+id, "")
}

func TestProductDELETERemovesProduct(t *testing.T) {
	removeAddedProducts(t)
	id := fmt.Sprint(createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`).ID)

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
	if got, err := allProducts(); err != nil || !sameProducts(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

func TestProductDELETEEmptiesCartsButKeepsOrders(t *testing.T) {
	removeAddedProducts(t)
	product := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`)
	item := fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, product.ID)
	ordered, only, mixed := newUser(t), newUser(t), newUser(t)
	for _, userID := range []int{ordered, only, mixed} {
		addItem(userID, item)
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
	users := make([]int, 8)
	for i := range users {
		users[i] = newUser(t)
	}
	for range 30 {
		product := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 40}`)
		item := fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, product.ID)

		var wg sync.WaitGroup
		for _, userID := range users {
			wg.Go(func() {
				if rec := addItem(userID, item); rec.Code != http.StatusOK && rec.Code != http.StatusNotFound {
					t.Errorf("add: %d %q, want 200 or 404", rec.Code, rec.Body)
				}
				rec := placeOrder(userID)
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
		for _, userID := range users {
			checkCart(t, userID, nil, 0)
		}
	}
}

// More requests at once than PostgreSQL accepts connections (100): the rest must wait for their turn, not fail.
func TestManyRequestsAtTheSameTime(t *testing.T) {
	mux := newMux()
	start := make(chan struct{})
	codes := make(chan int, 300)
	for range cap(codes) {
		go func() {
			<-start
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products", nil))
			codes <- rec.Code
		}()
	}
	close(start)
	failed := 0
	for range cap(codes) {
		if <-codes != http.StatusOK {
			failed++
		}
	}
	if failed > 0 {
		t.Errorf("%d of %d requests failed", failed, cap(codes))
	}
}
