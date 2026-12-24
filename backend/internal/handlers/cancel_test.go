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

	"vibe-shop/internal/store"
)

// cancelOrder, as the user, sends POST /api/orders/{id}/cancel and returns the response.
func cancelOrder(userID, orderID int, body string) *httptest.ResponseRecorder {
	return sendAsUser(userID, http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", orderID), body)
}

// orderOf makes a new customer order these quantities of the products and returns the customer and the order.
func orderOf(t *testing.T, quantities map[int]int) (userID int, order store.Order) {
	t.Helper()
	userID = newUser(t)
	for productID, quantity := range quantities {
		if rec := addItem(userID, fmt.Sprintf(`{"product_id": %d, "quantity": %d}`, productID, quantity)); rec.Code != http.StatusOK {
			t.Fatalf("add: %d %q", rec.Code, rec.Body)
		}
	}
	return userID, orderCart(t, userID)
}

// cancellationJSON is what an admin sees of a cancelled order; the fields that are null are nil.
type cancellationJSON struct {
	ID           int
	Status       string
	CancelledAt  *string `json:"cancelled_at"`
	CancelledBy  *string `json:"cancelled_by"`
	CancelReason *string `json:"cancel_reason"`
	CancelNote   *string `json:"cancel_note"`
	Items        []struct {
		ProductID     int `json:"product_id"`
		Quantity      int
		Restocked     *int
		RestockReason *string `json:"restock_reason"`
		RestockNote   *string `json:"restock_note"`
	}
}

// text writes a cancellation in one line: who, why, note, and for each item its restocked quantity, reason and note.
func (c cancellationJSON) text() string {
	or := func(s *string) string {
		if s == nil {
			return "-"
		}
		return *s
	}
	parts := []string{c.Status, or(c.CancelledBy), or(c.CancelReason), or(c.CancelNote)}
	for _, item := range c.Items {
		restocked := "-"
		if item.Restocked != nil {
			restocked = fmt.Sprint(*item.Restocked)
		}
		parts = append(parts, restocked+"/"+fmt.Sprint(item.Quantity)+" "+or(item.RestockReason)+" "+or(item.RestockNote))
	}
	return strings.Join(parts, "|")
}

// cancellationOf returns the order as the list of an admin has it.
func cancellationOf(t *testing.T, orderID int) cancellationJSON {
	t.Helper()
	var list struct{ Items []cancellationJSON }
	rec := getAdminOrders("")
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("orders: %d %.200s", rec.Code, rec.Body)
	}
	for _, order := range list.Items {
		if order.ID == orderID {
			return order
		}
	}
	t.Fatalf("order %d is not on the first page", orderID)
	return cancellationJSON{}
}

func TestCancelReturnsEverythingToStock(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 5}`)
	silgi := createProduct(t, `{"name": "Silgi", "price": 500, "stock": 7}`)
	for body, want := range map[string]string{
		`{}`:                                               "-|-",
		`{"reason": null, "note": null}`:                   "-|-",
		`{"reason": "changed_mind"}`:                       "changed_mind|-",
		`{"reason": "wrong_product"}`:                      "wrong_product|-",
		`{"reason": "wrong_address", "note":""}`:           "wrong_address|-",
		`{"reason": "other"}`:                              "other|-",
		`{"reason": "other", "note": "  "}`:                "other|-",
		`{"reason": "other", "note": " Hediye olacaktı "}`: "other|Hediye olacaktı",
		`{"reason": "other", "note": "` + strings.Repeat("ş", 200) + `"}`: "other|" + strings.Repeat("ş", 200),
	} {
		id, order := orderOf(t, map[int]int{kalem.ID: 3, silgi.ID: 1})
		if got := stockOf(t, kalem.ID) + " " + stockOf(t, silgi.ID); got != "2 6" {
			t.Fatalf("stocks after ordering = %s, want 2 6", got)
		}
		before := sendAsUser(id, http.MethodGet, fmt.Sprintf("/api/orders/%d", order.ID), "").Body.String()

		rec := cancelOrder(id, order.ID, body)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %q", body, rec.Code, rec.Body)
		}
		var got cancellationJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		checkTime(t, "cancelled_at", got.CancelledAt, "now")
		// Nothing but the status and the two new fields has changed, and the reason is not in there.
		if got.CancelledAt != nil {
			want := strings.Replace(before, `"status":"received"`, `"status":"cancelled"`, 1)
			want = strings.Replace(want, `"cancelled_at":null,"cancelled_by":null`, `"cancelled_at":"`+*got.CancelledAt+`","cancelled_by":"customer"`, 1)
			if rec.Body.String() != want {
				t.Errorf("%s: order = %s, want %s", body, rec.Body, want)
			}
		}
		if got := stockOf(t, kalem.ID) + " " + stockOf(t, silgi.ID); got != "5 7" {
			t.Errorf("%s: stocks = %s, want 5 7", body, got)
		}
		if got, want := cancellationOf(t, order.ID).text(), "cancelled|customer|"+want+"|3/3 - -|1/1 - -"; got != want {
			t.Errorf("%s: the admin sees %s, want %s", body, got, want)
		}
		// The customer never sees the reason.
		for _, path := range []string{"/api/orders", fmt.Sprintf("/api/orders/%d", order.ID)} {
			if seen := sendAsUser(id, http.MethodGet, path, "").Body.String(); strings.Contains(seen, "reason") || strings.Contains(seen, "note") || strings.Contains(seen, "restock") {
				t.Errorf("%s: the customer sees %s", path, seen)
			}
		}
	}
}

func TestCancelErrors(t *testing.T) {
	const (
		reason = "reason must be one of changed_mind, wrong_product, wrong_address, other"
		note   = "note must be at most 200 characters, without \\u0000"
		alone  = "note is only allowed with the reason other"
	)
	id, order := orderOf(t, map[int]int{2: 2})
	path := func(number string) string { return "/api/orders/" + number + "/cancel" }
	number := fmt.Sprint(order.ID)
	before := cancellationOf(t, order.ID).text()

	for _, tt := range []struct {
		id, body string
		want     int
		message  string
	}{
		{number, "", http.StatusBadRequest, "invalid or too large JSON body"},
		{number, `{"reason": 1}`, http.StatusBadRequest, "invalid or too large JSON body"},
		{number, `{"reason": ""}`, http.StatusBadRequest, reason},
		{number, `{"reason": "damaged"}`, http.StatusBadRequest, reason}, // only an admin's
		{number, `{"reason": "Other"}`, http.StatusBadRequest, reason},
		{number, `{"reason": "other", "note": "` + strings.Repeat("ş", 201) + `"}`, http.StatusBadRequest, note},
		{number, `{"reason": "other", "note": "a\u0000b"}`, http.StatusBadRequest, note},
		{number, `{"reason": "changed_mind", "note": "a"}`, http.StatusBadRequest, alone},
		{number, `{"note": "a"}`, http.StatusBadRequest, alone},
		{"abc", `{}`, http.StatusBadRequest, "invalid id in URL"},
		{"999999", `{}`, http.StatusNotFound, "order not found"},
	} {
		checkError(t, tt.id+" "+tt.body, sendAsUser(id, http.MethodPost, path(tt.id), tt.body), tt.want, tt.message)
	}
	checkError(t, "someone else", cancelOrder(newUser(t), order.ID, `{}`), http.StatusNotFound, "order not found")
	checkError(t, "an admin, here a customer like any other", sendAs(adminToken(), http.MethodPost, path(number), `{}`), http.StatusNotFound, "order not found")
	if rec := sendAs("", http.MethodPost, path(number), `{}`); rec.Code != http.StatusUnauthorized {
		t.Errorf("without a token: status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	for _, status := range []string{"shipped", "delivered"} {
		putStatus(number, `{"status": "`+status+`"}`)
		checkError(t, status, cancelOrder(id, order.ID, `{}`), http.StatusConflict, "order has already been shipped")
	}
	putStatus(number, `{"status": "received"}`)
	if got := cancellationOf(t, order.ID).text(); got != before || stockOf(t, 2) != "98" {
		t.Errorf("order = %s with stock %s, want %s with 98", got, stockOf(t, 2), before)
	}
}

func TestCancelIsFinal(t *testing.T) {
	id, order := orderOf(t, map[int]int{2: 2})
	if rec := cancelOrder(id, order.ID, `{"reason": "changed_mind"}`); rec.Code != http.StatusOK {
		t.Fatalf("cancel: %d %q", rec.Code, rec.Body)
	}
	before := cancellationOf(t, order.ID)
	checkError(t, "again", cancelOrder(id, order.ID, `{}`), http.StatusConflict, "order is cancelled")
	// To someone else it still does not exist.
	checkError(t, "someone else", cancelOrder(newUser(t), order.ID, `{}`), http.StatusNotFound, "order not found")
	for _, status := range []string{"received", "shipped", "delivered"} {
		checkError(t, status, putStatus(fmt.Sprint(order.ID), `{"status": "`+status+`"}`), http.StatusConflict, "order is cancelled")
	}
	if after := cancellationOf(t, order.ID); after.text() != before.text() || *after.CancelledAt != *before.CancelledAt || stockOf(t, 2) != "100" {
		t.Errorf("order = %s with stock %s, want %s with 100", after.text(), stockOf(t, 2), before.text())
	}
}

func TestCancelByAdminOfTheirOwnOrder(t *testing.T) {
	newUser(t) // puts the stock back at the end
	order := orderAs(t, adminToken())
	if rec := sendAs(adminToken(), http.MethodPost, fmt.Sprintf("/api/orders/%d/cancel", order.ID), `{}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"cancelled_by":"customer"`) {
		t.Errorf("own order: %d %s, want it cancelled by the customer", rec.Code, rec.Body)
	}
}

func TestCancelAtTheSameTimeRestocksOnce(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 10}`)
	id, order := orderOf(t, map[int]int{kalem.ID: 4})
	codes := make([]int, 20)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i] = cancelOrder(id, order.ID, `{}`).Code })
	}
	wg.Wait()
	count := map[int]int{}
	for _, code := range codes {
		count[code]++
	}
	if count[http.StatusOK] != 1 || count[http.StatusConflict] != 19 || stockOf(t, kalem.ID) != "10" {
		t.Errorf("answers = %v and stock = %s, want one 200, the rest 409, and 10", count, stockOf(t, kalem.ID))
	}
}

func TestCancelAndShipAtTheSameTimeOnlyOneWins(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 100}`)
	stock := 100
	for i := range 20 {
		id, order := orderOf(t, map[int]int{kalem.ID: 1})
		var cancelled, shipped int
		var wg sync.WaitGroup
		wg.Go(func() { cancelled = cancelOrder(id, order.ID, `{}`).Code })
		wg.Go(func() { shipped = putStatus(fmt.Sprint(order.ID), `{"status": "shipped"}`).Code })
		wg.Wait()
		want := "cancelled"
		if shipped == http.StatusOK {
			want = "shipped"
			stock--
		}
		if min(cancelled, shipped) != http.StatusOK || max(cancelled, shipped) != http.StatusConflict {
			t.Errorf("%d: cancel = %d and ship = %d, want one 200 and one 409", i, cancelled, shipped)
		}
		if got := cancellationOf(t, order.ID).Status; got != want || stockOf(t, kalem.ID) != fmt.Sprint(stock) {
			t.Errorf("%d: %s with stock %s, want %s with %d", i, got, stockOf(t, kalem.ID), want, stock)
		}
	}
}

func TestCancelAndOrderOfTheSameProductsAtTheSameTime(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 20}`)
	silgi := createProduct(t, `{"name": "Silgi", "price": 500, "stock": 20}`)
	both := map[int]int{kalem.ID: 1, silgi.ID: 1}
	var wg sync.WaitGroup
	for range 10 {
		id, order := orderOf(t, both)
		other := newUser(t)
		addItem(other, fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, silgi.ID))
		addItem(other, fmt.Sprintf(`{"product_id": %d, "quantity": 1}`, kalem.ID))
		wg.Go(func() {
			if rec := cancelOrder(id, order.ID, `{}`); rec.Code != http.StatusOK {
				t.Errorf("cancel: %d %q", rec.Code, rec.Body)
			}
		})
		wg.Go(func() {
			if rec := placeOrder(other); rec.Code != http.StatusCreated {
				t.Errorf("order: %d %q", rec.Code, rec.Body)
			}
		})
	}
	wg.Wait()
	if got := stockOf(t, kalem.ID) + " " + stockOf(t, silgi.ID); got != "10 10" {
		t.Errorf("stocks = %s, want 10 10", got)
	}
}

func TestCancelWithDeletedProductAndFullStock(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 5}`)
	silgi := createProduct(t, `{"name": "Silgi", "price": 500, "stock": 5}`)
	id, order := orderOf(t, map[int]int{kalem.ID: 2, silgi.ID: 3})
	if rec := sendProduct(http.MethodDelete, fmt.Sprint(kalem.ID)); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %q", rec.Code, rec.Body)
	}
	execSQL(t, fmt.Sprintf("UPDATE products SET stock = 999999 WHERE id = %d", silgi.ID))

	if rec := cancelOrder(id, order.ID, `{}`); rec.Code != http.StatusOK {
		t.Fatalf("cancel: %d %q", rec.Code, rec.Body)
	}
	if got := stockOf(t, silgi.ID); got != "1000000" {
		t.Errorf("stock = %s, want 1000000", got)
	}
	if got, want := cancellationOf(t, order.ID).text(), "cancelled|customer|-|-|0/2 - -|3/3 - -"; got != want {
		t.Errorf("order = %s, want %s", got, want)
	}
}

func TestCancelNoteIsNeverLogged(t *testing.T) {
	out, err := os.Create(t.TempDir() + "/log")
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out // where GORM would write
	log.SetOutput(out)
	t.Cleanup(func() { os.Stdout = stdout; log.SetOutput(os.Stderr) })
	id, order := orderOf(t, map[int]int{2: 2})
	execSQL(t, "ALTER TABLE orders ADD CONSTRAINT test_reject_note CHECK (cancel_note <> 'gizli not') NOT VALID")
	t.Cleanup(func() { execSQL(t, "ALTER TABLE orders DROP CONSTRAINT test_reject_note") })

	if rec := cancelOrder(id, order.ID, `{"reason": "other", "note": "gizli not"}`); rec.Code != http.StatusInternalServerError {
		t.Fatalf("rejected by the database: %d %q, want 500", rec.Code, rec.Body)
	}
	// Neither the order nor the stock has changed.
	if got := cancellationOf(t, order.ID); got.Status != "received" || stockOf(t, 2) != "98" {
		t.Errorf("order = %s with stock %s, want received with 98", got.text(), stockOf(t, 2))
	}
	logged, err := os.ReadFile(out.Name())
	if err != nil || !strings.Contains(string(logged), "store: ") || strings.Contains(string(logged), "gizli") {
		t.Errorf("log = %q, %v, want the database error without the note", logged, err)
	}
}
