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

// placeOrder orders the user's cart and returns the response.
func placeOrder(userID int) *httptest.ResponseRecorder {
	return sendAsUser(userID, http.MethodPost, "/api/orders", "")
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
		`{"product_id":2,"name":"Kupa","price":8990,"price_text":"89,90 TL","quantity":2,"subtotal":17980,"subtotal_text":"179,80 TL"},`+
		`{"product_id":3,"name":"Defter","price":4500,"price_text":"45,00 TL","quantity":1,"subtotal":4500,"subtotal_text":"45,00 TL"}`+
		`],"total":22480,"total_text":"224,80 TL"}`+"\n", order.ID, order.CreatedAt)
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

func TestOrdersGETReturnsMethodNotAllowed(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/orders", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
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
