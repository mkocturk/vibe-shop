package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"vibe-shop/internal/store"
)

// placeOrder sends POST /api/orders with the given body and returns the response.
func placeOrder(body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/orders", strings.NewReader(body)))
	return rec
}

// orderCart orders the cart, fails the test unless that works, and returns the order.
func orderCart(t *testing.T, cartID int) store.Order {
	t.Helper()
	rec := placeOrder(fmt.Sprintf(`{"cart_id": %d}`, cartID))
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
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 3, "quantity": 1}`)
	addItem(cartID, `{"product_id": 2, "quantity": 2}`)

	rec := placeOrder(fmt.Sprintf(`{"cart_id": %d}`, cartID))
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
		`{"product_id":2,"name":"Kupa","price":8990,"price_text":"89,90 TL","quantity":2,"subtotal":17980,"subtotal_text":"179,80 TL"},`+
		`{"product_id":3,"name":"Defter","price":4500,"price_text":"45,00 TL","quantity":1,"subtotal":4500,"subtotal_text":"45,00 TL"}`+
		`],"total":22480,"total_text":"224,80 TL"}`+"\n", order.ID, order.CreatedAt)
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
	checkCart(t, cartID, nil, 0)
}

func TestOrderPOSTLeavesOtherCartsAlone(t *testing.T) {
	cartID, other := openCart(t), openCart(t)
	addItem(cartID, `{"product_id": 2, "quantity": 1}`)
	addItem(other, `{"product_id": 2, "quantity": 1}`)

	orderCart(t, cartID)
	checkCart(t, other, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
}

func TestOrderPOSTTwiceMakesOneOrder(t *testing.T) {
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 2, "quantity": 1}`)
	orderCart(t, cartID)

	rec := placeOrder(fmt.Sprintf(`{"cart_id": %d}`, cartID))
	if rec.Code != http.StatusBadRequest || rec.Body.String() != "cart is empty\n" {
		t.Errorf("second order: %d %q, want %d %q", rec.Code, rec.Body, http.StatusBadRequest, "cart is empty\n")
	}
}

func TestOrderPOSTAtTheSameTimeMakesOneOrder(t *testing.T) {
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 2, "quantity": 2}`)
	addItem(cartID, `{"product_id": 3, "quantity": 1}`)

	codes := make([]int, 20)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i] = placeOrder(fmt.Sprintf(`{"cart_id": %d}`, cartID)).Code })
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
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 2, "quantity": 1}`)
	first := orderCart(t, cartID)
	addItem(cartID, `{"product_id": 3, "quantity": 2}`)
	second := orderCart(t, cartID)

	if first.ID == second.ID {
		t.Errorf("both orders have id %d", first.ID)
	}
	if second.Total != 9000 {
		t.Errorf("second total = %d, want 9000", second.Total)
	}
}

func TestOrderPOSTErrorsLeaveCartUnchanged(t *testing.T) {
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 2, "quantity": 1}`)

	tests := []struct {
		body string
		want int
	}{
		{`not json`, http.StatusBadRequest},
		{``, http.StatusBadRequest},
		{`{}`, http.StatusBadRequest},
		{`{"cart_id": 0}`, http.StatusBadRequest},
		{`{"cart_id": -1}`, http.StatusBadRequest},
		{fmt.Sprintf(`{"cart_id": "%d"}`, cartID), http.StatusBadRequest},
		{fmt.Sprintf(`{"cart_id": %d, "note": "%s"}`, cartID, strings.Repeat("a", 1<<20)), http.StatusBadRequest}, // over 1 MB
		{fmt.Sprintf(`{"cart_id": %d}`, openCart(t)), http.StatusBadRequest},                                      // empty cart
		{`{"cart_id": 999999}`, http.StatusNotFound},
	}
	for _, tt := range tests {
		if rec := placeOrder(tt.body); rec.Code != tt.want {
			t.Errorf("%.60q: status = %d, want %d", tt.body, rec.Code, tt.want)
		}
	}
	checkCart(t, cartID, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 1, Subtotal: 8990, SubtotalText: "89,90 TL"}}, 8990)
}

func TestOrderPOSTKeepsCartWhenOrderCannotBeSaved(t *testing.T) {
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 2, "quantity": 77}`)
	execSQL(t, "ALTER TABLE order_items ADD CONSTRAINT test_reject_77 CHECK (quantity <> 77)")
	t.Cleanup(func() { execSQL(t, "ALTER TABLE order_items DROP CONSTRAINT test_reject_77") })

	rec := placeOrder(fmt.Sprintf(`{"cart_id": %d}`, cartID))
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != "internal server error\n" {
		t.Errorf("response = %d %q, want %d %q", rec.Code, rec.Body, http.StatusInternalServerError, "internal server error\n")
	}
	checkCart(t, cartID, []store.CartItem{{ProductID: 2, Name: "Kupa", Price: 8990, PriceText: "89,90 TL", Quantity: 77, Subtotal: 692230, SubtotalText: "6.922,30 TL"}}, 692230)
}

func TestOrdersGETReturnsMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/orders", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

// getOrder sends GET /api/orders/{id} and returns the response.
func getOrder(id int) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/orders/%d", id), nil))
	return rec
}

func TestOrderGETReturnsTheSameBodyAsPOST(t *testing.T) {
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 3, "quantity": 1}`)
	addItem(cartID, `{"product_id": 2, "quantity": 2}`)
	placed := placeOrder(fmt.Sprintf(`{"cart_id": %d}`, cartID))
	var order store.Order
	if err := json.Unmarshal(placed.Body.Bytes(), &order); err != nil {
		t.Fatalf("body %q is not a JSON order: %v", placed.Body, err)
	}
	// A second order, to see that its items are not mixed in.
	addItem(cartID, `{"product_id": 1, "quantity": 1}`)
	orderCart(t, cartID)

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
	cartID := openCart(t)
	addItem(cartID, `{"product_id": 2, "quantity": 2}`)
	order := orderCart(t, cartID)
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
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		newMux().ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))

		if rec.Code != tt.want || rec.Body.String() != tt.body {
			t.Errorf("%s %s: %d %q, want %d %q", tt.method, tt.path, rec.Code, rec.Body, tt.want, tt.body)
		}
	}
}
