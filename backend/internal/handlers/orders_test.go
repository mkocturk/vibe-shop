package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"vibe-shop/internal/store"
)

const (
	deliveryJSON = `{"name":"Ayşe Yılmaz","phone":"05550000000","city":"İstanbul","district":"Kadıköy","address":"Örnek Sokak No: 1\nDaire: 2"}`
	orderBody    = `{"delivery":` + deliveryJSON + `}`
)

// placeOrder orders the user's cart and returns the response.
func placeOrder(userID int) *httptest.ResponseRecorder {
	return sendAsUser(userID, http.MethodPost, "/api/orders", orderBody)
}

// orderCart orders the user's cart, fails the test unless that works, and returns the order.
func orderCart(t *testing.T, userID int) store.Order {
	t.Helper()
	rec := placeOrder(userID)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusCreated, rec.Body)
	}
	var order store.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatalf("body %q is not a JSON order: %v", rec.Body, err)
	}
	return order
}

// execSQL runs a statement directly in the test database, for changes the API cannot make.
func execSQL(t *testing.T, sql string) {
	t.Helper()
	execSQLIn(t, testDSN, sql)
}

func execSQLIn(t *testing.T, dsn, sql string) {
	t.Helper()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := db.DB(); err == nil {
		defer conn.Close()
	}
	if err := db.Exec(sql).Error; err != nil {
		t.Fatal(err)
	}
}

func TestOrderPOSTReturnsOrderAndEmptiesCart(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 3, "quantity": 1}`)
	addItem(userID, `{"product_id": 2, "quantity": 2}`)

	rec := placeOrder(userID)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusCreated, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	var order struct {
		ID        int    `json:"id"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatalf("body %q is not a JSON order: %v", rec.Body, err)
	}
	if order.ID < 1 {
		t.Errorf("id = %d, want a positive number", order.ID)
	}
	// Whole seconds in UTC, as in the spec.
	createdAt, err := time.Parse("2006-01-02T15:04:05Z", order.CreatedAt)
	if err != nil || len(order.CreatedAt) != len("2006-01-02T15:04:05Z") || time.Since(createdAt).Abs() > time.Minute {
		t.Errorf("created_at = %q, want the current UTC time in whole seconds", order.CreatedAt)
	}
	want := fmt.Sprintf(`{"id":%d,"created_at":"%s","items":[`+
		`{"product_id":2,"name":"Kupa","price":8990,"price_text":"89,90 TL","quantity":2,"subtotal":17980,"subtotal_text":"179,80 TL","photo_url":"%s"},`+
		`{"product_id":3,"name":"Defter","price":4500,"price_text":"45,00 TL","quantity":1,"subtotal":4500,"subtotal_text":"45,00 TL","photo_url":"%s"}`+
		`],"total":22480,"total_text":"224,80 TL","status":"received","shipped_at":null,"delivered_at":null,"cancelled_at":null,"cancelled_by":null,"delivery":%s}`+"\n", order.ID, order.CreatedAt, wantProducts[1].PhotoURL, wantProducts[2].PhotoURL, deliveryJSON)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
	checkCart(t, userID, nil, 0)
}

func TestOrderPOSTLeavesOtherCartsAlone(t *testing.T) {
	userID, other := newUser(t), newUser(t)
	addItem(userID, `{"product_id": 2, "quantity": 1}`)
	addItem(other, `{"product_id": 2, "quantity": 1}`)

	orderCart(t, userID)
	checkCart(t, other, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
}

func TestOrderPOSTTwiceMakesOneOrder(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 2, "quantity": 1}`)
	orderCart(t, userID)

	rec := placeOrder(userID)
	if rec.Code != http.StatusBadRequest || rec.Body.String() != "cart is empty\n" {
		t.Errorf("second order: %d %q, want %d %q", rec.Code, rec.Body, http.StatusBadRequest, "cart is empty\n")
	}
}

func TestOrderPOSTAtTheSameTimeMakesOneOrder(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 2, "quantity": 2}`)
	addItem(userID, `{"product_id": 3, "quantity": 1}`)

	codes := make([]int, 20)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i] = placeOrder(userID).Code })
	}
	wg.Wait()

	counts := map[int]int{}
	for _, code := range codes {
		counts[code]++
	}
	if counts[http.StatusCreated] != 1 || counts[http.StatusBadRequest] != 19 {
		t.Errorf("status counts = %v, want one 201 and nineteen 400", counts)
	}
}

func TestOrderedCartCanBeUsedAgain(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 2, "quantity": 1}`)
	first := orderCart(t, userID)
	addItem(userID, `{"product_id": 3, "quantity": 2}`)
	second := orderCart(t, userID)

	if first.ID == second.ID {
		t.Errorf("both orders have id %d", first.ID)
	}
	if second.Total != 9000 {
		t.Errorf("second total = %d, want 9000", second.Total)
	}
}

func TestOrderPOSTWithEmptyCart(t *testing.T) {
	if rec := placeOrder(newUser(t)); rec.Code != http.StatusBadRequest || rec.Body.String() != "cart is empty\n" {
		t.Errorf("response = %d %q, want %d %q", rec.Code, rec.Body, http.StatusBadRequest, "cart is empty\n")
	}
}

func TestOrderPOSTKeepsCartWhenOrderCannotBeSaved(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 2, "quantity": 77}`)
	execSQL(t, "ALTER TABLE order_items ADD CONSTRAINT test_reject_77 CHECK (quantity <> 77)")
	t.Cleanup(func() { execSQL(t, "ALTER TABLE order_items DROP CONSTRAINT test_reject_77") })

	rec := placeOrder(userID)
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != "internal server error\n" {
		t.Errorf("response = %d %q, want %d %q", rec.Code, rec.Body, http.StatusInternalServerError, "internal server error\n")
	}
	checkCart(t, userID, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 77, Subtotal: 692230, SubtotalText: "6.922,30 TL"}}, 692230)
}

func TestOrdersDELETEReturnsMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/orders", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestOrdersGETReturnsOwnOrdersNewestFirst(t *testing.T) {
	userID, other := newUser(t), newUser(t)
	addItem(userID, `{"product_id": 3, "quantity": 1}`)
	addItem(userID, `{"product_id": 2, "quantity": 2}`)
	first := strings.TrimSpace(placeOrder(userID).Body.String())
	addItem(other, `{"product_id": 2, "quantity": 1}`)
	orderCart(t, other)
	addItem(userID, `{"product_id": 1, "quantity": 1}`)
	second := strings.TrimSpace(placeOrder(userID).Body.String())

	rec := sendAsUser(userID, http.MethodGet, "/api/orders", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	// Each order is exactly what placing it returned.
	if want := "[" + second + "," + first + "]\n"; rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
}

func TestOrdersGETWithoutOrdersIsAnEmptyList(t *testing.T) {
	rec := sendAsUser(newUser(t), http.MethodGet, "/api/orders", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
		t.Errorf("%d %q, want %d %q", rec.Code, rec.Body, http.StatusOK, "[]\n")
	}
}

func TestOrdersGETShowsAdminOnlyTheirOwn(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 2, "quantity": 1}`)
	order := orderCart(t, userID)

	admin := tokenFor(fmt.Sprintf("admin-without-orders-%d", userID), "admin")
	if rec := sendAs(admin, http.MethodGet, fmt.Sprintf("/api/orders/%d", order.ID), ""); rec.Code != http.StatusOK {
		t.Fatalf("admin reading the order by number: status = %d, want %d", rec.Code, http.StatusOK)
	}
	rec := sendAs(admin, http.MethodGet, "/api/orders", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
		t.Errorf("%d %q, want %d %q", rec.Code, rec.Body, http.StatusOK, "[]\n")
	}
}

// getOrder, as the admin, sends GET /api/orders/{id} and returns the response.
func getOrder(id int) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodGet, fmt.Sprintf("/api/orders/%d", id), "")
}

func TestOrderGETOnlyForOwnerAndAdmin(t *testing.T) {
	owner, other := newUser(t), newUser(t)
	addItem(owner, `{"product_id": 2, "quantity": 1}`)
	placed := placeOrder(owner)
	var order store.Order
	if err := json.Unmarshal(placed.Body.Bytes(), &order); err != nil {
		t.Fatalf("body %q is not a JSON order: %v", placed.Body, err)
	}
	path := fmt.Sprintf("/api/orders/%d", order.ID)

	if rec := sendAsUser(owner, http.MethodGet, path, ""); rec.Code != http.StatusOK || rec.Body.String() != placed.Body.String() {
		t.Errorf("owner: %d %q, want %d %q", rec.Code, rec.Body, http.StatusOK, placed.Body)
	}
	if rec := getOrder(order.ID); rec.Code != http.StatusOK || rec.Body.String() != placed.Body.String() {
		t.Errorf("admin: %d %q, want %d %q", rec.Code, rec.Body, http.StatusOK, placed.Body)
	}
	// The response is the same as for an order that does not exist, so it does not tell that this one does.
	missing := sendAsUser(other, http.MethodGet, "/api/orders/999999", "")
	if rec := sendAsUser(other, http.MethodGet, path, ""); rec.Code != http.StatusNotFound || rec.Body.String() != missing.Body.String() {
		t.Errorf("other customer: %d %q, want %d %q", rec.Code, rec.Body, http.StatusNotFound, missing.Body)
	}
	for _, path := range []string{path, "/api/orders/999999", "/api/orders/abc"} {
		if rec := sendAs("", http.MethodGet, path, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s without a token: status = %d, want %d", path, rec.Code, http.StatusUnauthorized)
		}
	}
}

func TestOrderGETReturnsTheSameBodyAsPOST(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 3, "quantity": 1}`)
	addItem(userID, `{"product_id": 2, "quantity": 2}`)
	placed := placeOrder(userID)
	var order store.Order
	if err := json.Unmarshal(placed.Body.Bytes(), &order); err != nil {
		t.Fatalf("body %q is not a JSON order: %v", placed.Body, err)
	}
	// A second order, to see that its items are not mixed in.
	addItem(userID, `{"product_id": 1, "quantity": 1}`)
	orderCart(t, userID)

	rec := getOrder(order.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	if rec.Body.String() != placed.Body.String() {
		t.Errorf("body = %q, want %q", rec.Body, placed.Body)
	}
}

func TestOrderStaysTheSameWhenProductChanges(t *testing.T) {
	userID := newUser(t)
	addItem(userID, `{"product_id": 2, "quantity": 2}`)
	order := orderCart(t, userID)
	before := getOrder(order.ID).Body.String()

	t.Cleanup(func() { execSQL(t, "UPDATE products SET name = 'Kupa', price = 8990 WHERE id = 2") })
	execSQL(t, "UPDATE products SET name = 'Bardak', price = 9990 WHERE id = 2")

	after := getOrder(order.ID).Body.String()
	if after != before || !strings.Contains(after, `"name":"Kupa","price":8990`) {
		t.Errorf("order after the change = %q, want %q", after, before)
	}
}

func TestOrderGETErrors(t *testing.T) {
	tests := []struct {
		method, path string
		want         int
		body         string
	}{
		{http.MethodGet, "/api/orders/abc", http.StatusBadRequest, "invalid id in URL\n"},
		{http.MethodGet, "/api/orders/999999", http.StatusNotFound, "order not found\n"},
		{http.MethodGet, "/api/orders/0", http.StatusNotFound, "order not found\n"},
		{http.MethodPut, "/api/orders/1", http.StatusMethodNotAllowed, "Method Not Allowed\n"},
		{http.MethodDelete, "/api/orders/1", http.StatusMethodNotAllowed, "Method Not Allowed\n"},
	}
	id := newUser(t)
	for _, tt := range tests {
		rec := sendAsUser(id, tt.method, tt.path, "")
		if rec.Code != tt.want || rec.Body.String() != tt.body {
			t.Errorf("%s %s: %d %q, want %d %q", tt.method, tt.path, rec.Code, rec.Body, tt.want, tt.body)
		}
	}
}

// stockOf reads a product's stock directly from the test database.
func stockOf(t *testing.T, productID int) string {
	t.Helper()
	return queryText(t, "SELECT stock FROM products WHERE id = ?", productID)
}

func TestOrderPOSTLowersTheStock(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 5}`)
	id := newUser(t)
	addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 3}`, kalem.ID))

	orderCart(t, id)
	if got := stockOf(t, kalem.ID); got != "2" {
		t.Errorf("stock = %s, want 2", got)
	}
}

func TestOrderPOSTWithoutEnoughStockChangesNothing(t *testing.T) {
	removeAddedProducts(t)
	silgi := createProduct(t, `{"name": "Silgi", "price": 500, "stock": 5}`)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 3}`)
	id := newUser(t)
	addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 2}`, silgi.ID))
	addItem(id, fmt.Sprintf(`{"product_id": %d, "quantity": 3}`, kalem.ID))
	cart := sendAsUser(id, http.MethodGet, "/api/cart", "").Body.String()
	// The admin lowers the stock after the pens went into the cart.
	if rec := putProduct(fmt.Sprint(kalem.ID), `{"name": "Kalem", "price": 1500, "stock": 2}`); rec.Code != http.StatusOK {
		t.Fatalf("stock 2: status = %d, want %d", rec.Code, http.StatusOK)
	}

	checkOutOfStock(t, "order", placeOrder(id))
	if got := sendAsUser(id, http.MethodGet, "/api/cart", "").Body.String(); got != cart {
		t.Errorf("cart = %q, want %q", got, cart)
	}
	if got := stockOf(t, silgi.ID) + " " + stockOf(t, kalem.ID); got != "5 2" {
		t.Errorf("stocks = %s, want 5 2", got)
	}
	if got := queryText(t, "SELECT count(*) FROM orders WHERE user_id = ?", id); got != "0" {
		t.Errorf("orders = %s, want 0", got)
	}
}

func TestOrderPOSTForTheLastOneAtTheSameTime(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 1}`)
	users := make([]int, 20)
	for i := range users {
		users[i] = newUser(t)
		addItem(users[i], fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, kalem.ID))
	}
	codes := make([]int, len(users))
	var wg sync.WaitGroup
	for i, id := range users {
		wg.Go(func() { codes[i] = placeOrder(id).Code })
	}
	wg.Wait()

	won := 0
	for i, code := range codes {
		switch code {
		case http.StatusCreated:
			won++
			checkCart(t, users[i], []store.CartItem{}, 0)
		case http.StatusConflict:
			checkCart(t, users[i], kalemItem(kalem.ID, 1), 1500)
		default:
			t.Errorf("user %d: status = %d, want %d or %d", i, code, http.StatusCreated, http.StatusConflict)
		}
	}
	if won != 1 || stockOf(t, kalem.ID) != "0" {
		t.Errorf("%d orders went through and the stock is %s, want 1 and 0", won, stockOf(t, kalem.ID))
	}
}

func TestOrderPOSTOfTheSameProductsAtTheSameTime(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 10}`)
	silgi := createProduct(t, `{"name": "Silgi", "price": 500, "stock": 10}`)
	users := make([]int, 10)
	for i := range users {
		users[i] = newUser(t)
		// Half the carts got the products in the other order; the order is locked by product number either way.
		first, second := kalem.ID, silgi.ID
		if i%2 == 1 {
			first, second = second, first
		}
		addItem(users[i], fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, first))
		addItem(users[i], fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, second))
	}
	var wg sync.WaitGroup
	for _, id := range users {
		wg.Go(func() {
			if code := placeOrder(id).Code; code != http.StatusCreated {
				t.Errorf("status = %d, want %d", code, http.StatusCreated)
			}
		})
	}
	wg.Wait()
	if got := stockOf(t, kalem.ID) + " " + stockOf(t, silgi.ID); got != "0 0" {
		t.Errorf("stocks = %s, want 0 0", got)
	}
}

// deliveryWith returns an order body in which one field of the delivery has another value; nil leaves the field out.
func deliveryWith(t *testing.T, field string, value any) string {
	t.Helper()
	var body struct {
		Delivery map[string]any `json:"delivery"`
	}
	if err := json.Unmarshal([]byte(orderBody), &body); err != nil {
		t.Fatal(err)
	}
	if body.Delivery[field] = value; value == nil {
		delete(body.Delivery, field)
	}
	text, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestOrderPOSTWithWrongDeliveryChangesNothing(t *testing.T) {
	const phoneMessage = "phone must be 10 to 15 digits, with an optional + in front"
	length := func(field string, max int) string {
		return fmt.Sprintf(`%s must be between 1 and %d characters, without \u0000`, field, max)
	}
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 2}`)
	cart := sendAsUser(id, http.MethodGet, "/api/cart", "").Body.String()

	type test struct{ what, body, message string }
	tests := []test{
		{"no body", "", "invalid or too large JSON body"},
		{"not JSON", "ad: Ayşe", "invalid or too large JSON body"},
		{"no delivery", `{}`, length("name", 100)},
		{"null delivery", `{"delivery": null}`, length("name", 100)},
		{"phone as a number", deliveryWith(t, "phone", 5550000000), "invalid or too large JSON body"},
		{"no phone", deliveryWith(t, "phone", nil), phoneMessage},
	}
	for field, max := range map[string]int{"name": 100, "city": 50, "district": 50, "address": 300} {
		tests = append(tests,
			test{"no " + field, deliveryWith(t, field, nil), length(field, max)},
			test{"empty " + field, deliveryWith(t, field, ""), length(field, max)},
			test{"spaces as " + field, deliveryWith(t, field, " \n "), length(field, max)},
			test{"zero byte in " + field, deliveryWith(t, field, "a\x00b"), length(field, max)},
			test{"too long " + field, deliveryWith(t, field, strings.Repeat("ş", max+1)), length(field, max)})
	}
	for _, phone := range []string{"", " ", "055500000", "1234567890123456", "0555-000-00-00", "++905550000000", "90+5550000000", "+", "telefon yok", "٠٥٥٥٠٠٠٠٠٠٠", "05550000000\x00"} {
		tests = append(tests, test{fmt.Sprintf("phone %q", phone), deliveryWith(t, "phone", phone), phoneMessage})
	}
	for _, tt := range tests {
		checkError(t, tt.what, sendAsUser(id, http.MethodPost, "/api/orders", tt.body), http.StatusBadRequest, tt.message)
	}

	if got := sendAsUser(id, http.MethodGet, "/api/cart", "").Body.String(); got != cart {
		t.Errorf("cart = %q, want %q", got, cart)
	}
	if got := stockOf(t, 2); got != "100" {
		t.Errorf("stock = %s, want 100", got)
	}
	// The delivery is checked before the cart.
	checkError(t, "wrong delivery and empty cart", sendAsUser(newUser(t), http.MethodPost, "/api/orders", `{}`), http.StatusBadRequest, length("name", 100))
}

func TestOrderPOSTStoresTheDelivery(t *testing.T) {
	id := newUser(t)
	for _, tt := range []struct{ field, value, want string }{
		{"name", " Ayşe Yılmaz\n", "Ayşe Yılmaz"},
		{"name", strings.Repeat("ş", 100), strings.Repeat("ş", 100)},
		{"city", strings.Repeat("ş", 50), strings.Repeat("ş", 50)},
		{"district", strings.Repeat("ş", 50), strings.Repeat("ş", 50)},
		{"address", strings.Repeat("ş", 300), strings.Repeat("ş", 300)},
		{"address", " Örnek Sokak\nNo: 1 ", "Örnek Sokak\nNo: 1"},
		{"phone", " 0555 000 00 00 ", "05550000000"},
		{"phone", "+90 555 000 00 00", "+905550000000"},
		{"phone", "0555000000", "0555000000"},
		{"phone", "123456789012345", "123456789012345"},
	} {
		addItem(id, `{"product_id": 2, "quantity": 1}`)
		rec := sendAsUser(id, http.MethodPost, "/api/orders", deliveryWith(t, tt.field, tt.value))
		var order struct {
			ID       int               `json:"id"`
			Delivery map[string]string `json:"delivery"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil || rec.Code != http.StatusCreated {
			t.Fatalf("%s %q: %d %q", tt.field, tt.value, rec.Code, rec.Body)
		}
		if got := order.Delivery[tt.field]; got != tt.want {
			t.Errorf("%s %q: stored as %q, want %q", tt.field, tt.value, got, tt.want)
		}
		if got := getOrder(order.ID).Body.String(); got != rec.Body.String() {
			t.Errorf("read again = %q, want %q", got, rec.Body)
		}
	}
}

func TestDeliveryIsNeverLogged(t *testing.T) {
	out, err := os.Create(t.TempDir() + "/log")
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out // where GORM would write
	log.SetOutput(out)
	t.Cleanup(func() { os.Stdout = stdout; log.SetOutput(os.Stderr) })
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 1}`)
	execSQL(t, "ALTER TABLE orders ADD CONSTRAINT test_reject_city CHECK (delivery_city <> 'Bursa') NOT VALID")
	t.Cleanup(func() { execSQL(t, "ALTER TABLE orders DROP CONSTRAINT test_reject_city") })

	if rec := sendAsUser(id, http.MethodPost, "/api/orders", deliveryWith(t, "city", "Bursa")); rec.Code != http.StatusInternalServerError {
		t.Fatalf("rejected by the database: status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	sendAsUser(id, http.MethodPost, "/api/orders", deliveryWith(t, "phone", "0555-000"))
	orderCart(t, id)

	logged, err := os.ReadFile(out.Name())
	if err != nil || !strings.Contains(string(logged), "store: ") {
		t.Errorf("log = %q, %v, want the database error", logged, err)
	}
	for _, secret := range []string{"Ayşe", "0555", "Bursa", "Kadıköy", "Örnek"} {
		if strings.Contains(string(logged), secret) {
			t.Errorf("log has %q: %q", secret, logged)
		}
	}
}

func TestOpenKeepsOrdersFromV12(t *testing.T) {
	dsn := useNewDatabase(t, "from_v12")
	for _, sql := range []string{
		"CREATE TABLE users (id bigserial PRIMARY KEY, keycloak_id text NOT NULL UNIQUE)",
		"CREATE TABLE orders (id bigserial PRIMARY KEY, user_id bigint NOT NULL REFERENCES users (id), created_at timestamptz NOT NULL)",
		`CREATE TABLE order_items (order_id bigint REFERENCES orders (id), product_id bigint, name text NOT NULL, price bigint NOT NULL,
			quantity bigint NOT NULL, PRIMARY KEY (order_id, product_id))`,
		"INSERT INTO users (keycloak_id) VALUES ('old-customer')",
		"INSERT INTO orders (user_id, created_at) VALUES (1, '2026-12-01T10:00:00Z')",
		"INSERT INTO order_items VALUES (1, 2, 'Kupa', 8990, 1)",
	} {
		execSQLIn(t, dsn, sql)
	}
	reopen(t, dsn)

	rec := sendAs(tokenFor("old-customer"), http.MethodGet, "/api/orders", "")
	want := `[{"id":1,"created_at":"2026-12-01T10:00:00Z","items":[` +
		`{"product_id":2,"name":"Kupa","price":8990,"price_text":"89,90 TL","quantity":1,"subtotal":8990,"subtotal_text":"89,90 TL","photo_url":"` + string(wantProducts[1].PhotoURL) + `"}` +
		`],"total":8990,"total_text":"89,90 TL","status":"received","shipped_at":null,"delivered_at":null,"cancelled_at":null,"cancelled_by":null,"delivery":null}]` + "\n"
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("orders = %d %q, want %d %q", rec.Code, rec.Body, http.StatusOK, want)
	}
	if rec := putStatus("1", `{"status": "shipped"}`); rec.Code != http.StatusOK {
		t.Errorf("ship an old order: %d %q, want %d", rec.Code, rec.Body, http.StatusOK)
	}
}

// putStatus, as the admin, sends PUT /api/admin/orders/{id}/status and returns the response.
func putStatus(id, body string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodPut, "/api/admin/orders/"+id+"/status", body)
}

func TestStatusPUTSetsTheTimes(t *testing.T) {
	const shipped, delivered = "2026-12-02T09:00:00Z", "2026-12-03T09:00:00Z"
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 1}`)
	order := orderCart(t, id)
	number := fmt.Sprint(order.ID)

	// The times are written as they are in SQL and JSON; "now" is the time of the request.
	for _, tt := range []struct{ from, shippedAt, deliveredAt, to, wantShipped, wantDelivered string }{
		{"received", "", "", "received", "", ""},
		{"received", "", "", "shipped", "now", ""},
		{"received", "", "", "delivered", "", "now"},
		{"shipped", shipped, "", "received", "", ""},
		{"shipped", shipped, "", "shipped", shipped, ""},
		{"shipped", shipped, "", "delivered", shipped, "now"},
		{"delivered", shipped, delivered, "received", "", ""},
		{"delivered", shipped, delivered, "shipped", shipped, ""},
		{"delivered", shipped, delivered, "delivered", shipped, delivered},
		// Shipping was skipped.
		{"delivered", "", delivered, "received", "", ""},
		{"delivered", "", delivered, "shipped", "now", ""},
		{"delivered", "", delivered, "delivered", "", delivered},
	} {
		what := fmt.Sprintf("%s (%s, %s) to %s", tt.from, tt.shippedAt, tt.deliveredAt, tt.to)
		execSQL(t, fmt.Sprintf("UPDATE orders SET status = '%s', shipped_at = NULLIF('%s', '')::timestamptz, delivered_at = NULLIF('%s', '')::timestamptz WHERE id = %s",
			tt.from, tt.shippedAt, tt.deliveredAt, number))

		rec := putStatus(number, `{"status": "`+tt.to+`"}`)
		var got struct {
			Status      string  `json:"status"`
			ShippedAt   *string `json:"shipped_at"`
			DeliveredAt *string `json:"delivered_at"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %q", what, rec.Code, rec.Body)
		}
		if got.Status != tt.to {
			t.Errorf("%s: status = %q", what, got.Status)
		}
		checkTime(t, what+": shipped_at", got.ShippedAt, tt.wantShipped)
		checkTime(t, what+": delivered_at", got.DeliveredAt, tt.wantDelivered)

		// The customer sees the same, and nothing else has changed.
		var seen store.Order
		body := sendAsUser(id, http.MethodGet, "/api/orders/"+number, "").Body
		if err := json.Unmarshal(body.Bytes(), &seen); err != nil || seen.Status != tt.to {
			t.Errorf("%s: the customer sees %q", what, body)
		}
		if seen.Total != order.Total || !seen.CreatedAt.Equal(order.CreatedAt) || *seen.Delivery != *order.Delivery || len(seen.Items) != 1 {
			t.Errorf("%s: order = %+v, want %+v with only another status", what, seen, order)
		}
	}
	if got := stockOf(t, 2); got != "99" {
		t.Errorf("stock = %s, want 99", got)
	}
}

// checkTime compares a time in JSON with want: "" for null, "now", or the time itself.
func checkTime(t *testing.T, what string, got *string, want string) {
	t.Helper()
	text := ""
	if got != nil {
		text = *got
	}
	if want == "now" {
		at, err := time.Parse("2006-01-02T15:04:05Z", text)
		if err != nil || len(text) != len("2006-01-02T15:04:05Z") || time.Since(at).Abs() > time.Minute {
			t.Errorf("%s = %q, want the current UTC time in whole seconds", what, text)
		}
	} else if text != want {
		t.Errorf("%s = %q, want %q", what, text, want)
	}
}

func TestStatusPUTChangesOnlyThatOrder(t *testing.T) {
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 1}`)
	first := orderCart(t, id)
	addItem(id, `{"product_id": 2, "quantity": 1}`)
	second := orderCart(t, id)
	before := getOrder(second.ID).Body.String()

	if rec := putStatus(fmt.Sprint(first.ID), `{"status": "delivered"}`); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	if got := getOrder(second.ID).Body.String(); got != before {
		t.Errorf("the other order = %q, want %q", got, before)
	}
}

func TestStatusPUTErrors(t *testing.T) {
	const wrong = "status must be received, shipped or delivered"
	id := newUser(t)
	addItem(id, `{"product_id": 2, "quantity": 1}`)
	number := fmt.Sprint(orderCart(t, id).ID)
	before := sendAsUser(id, http.MethodGet, "/api/orders/"+number, "").Body.String()

	for _, tt := range []struct {
		id, body string
		want     int
		message  string
	}{
		{number, "", http.StatusBadRequest, "invalid or too large JSON body"},
		{number, `{"status": 2}`, http.StatusBadRequest, "invalid or too large JSON body"},
		{number, `{}`, http.StatusBadRequest, wrong},
		{number, `{"status": null}`, http.StatusBadRequest, wrong},
		{number, `{"status": ""}`, http.StatusBadRequest, wrong},
		{number, `{"status": "Shipped"}`, http.StatusBadRequest, wrong},
		{number, `{"status": "paid"}`, http.StatusBadRequest, wrong},
		{number, `{"status": "cancelled"}`, http.StatusBadRequest, wrong},
		{"abc", `{"status": "shipped"}`, http.StatusBadRequest, "invalid id in URL"},
		{"999999", `{"status": "shipped"}`, http.StatusNotFound, "order not found"},
		{"0", `{"status": "shipped"}`, http.StatusNotFound, "order not found"},
	} {
		checkError(t, tt.id+" "+tt.body, putStatus(tt.id, tt.body), tt.want, tt.message)
	}
	path := "/api/admin/orders/" + number + "/status"
	checkError(t, "the customer", sendAsUser(id, http.MethodPut, path, `{"status": "shipped"}`), http.StatusForbidden, "only an admin can do this")
	if rec := sendAs("", http.MethodPut, path, `{"status": "shipped"}`); rec.Code != http.StatusUnauthorized {
		t.Errorf("without a token: status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := sendAsUser(id, http.MethodGet, "/api/orders/"+number, "").Body.String(); got != before {
		t.Errorf("order = %q, want %q", got, before)
	}
}
