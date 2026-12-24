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

// adminCancel, as the admin, sends POST /api/admin/orders/{id}/cancel with these items and returns the response.
func adminCancel(orderID int, items string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodPost, fmt.Sprintf("/api/admin/orders/%d/cancel", orderID), `{"items": [`+items+`]}`)
}

func TestAdminCancelRestocksWhatIsFit(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 10}`)
	silgi := createProduct(t, `{"name": "Silgi", "price": 500, "stock": 10}`)
	stocks := func() string { return stockOf(t, kalem.ID) + " " + stockOf(t, silgi.ID) }
	for _, tt := range []struct{ status, kalem, silgi, want, stocks string }{
		{"received", `"restock": 3`, `"restock": 1`, "3/3 - -|1/1 - -", "10 10"},
		{"shipped", `"restock": 0, "reason": "missing"`, `"restock": 1, "reason": null, "note": ""`, "0/3 missing -|1/1 - -", "7 10"},
		{"delivered", `"restock": 2, "reason": "damaged"`, `"restock": 0, "reason": "used"`, "2/3 damaged -|0/1 used -", "9 9"},
		{"delivered", `"restock": 1, "reason": "other", "note": " Kapağı lekeli "`, `"restock": 1`, "1/3 other Kapağı lekeli|1/1 - -", "8 10"},
	} {
		putProduct(fmt.Sprint(kalem.ID), `{"name": "Kalem", "price": 1500, "stock": 10}`)
		putProduct(fmt.Sprint(silgi.ID), `{"name": "Silgi", "price": 500, "stock": 10}`)
		id, order := orderOf(t, map[int]int{kalem.ID: 3, silgi.ID: 1})
		putStatus(fmt.Sprint(order.ID), `{"status": "`+tt.status+`"}`)
		path := fmt.Sprintf("/api/orders/%d", order.ID)
		before := sendAsUser(id, http.MethodGet, path, "").Body.String()

		// The order of the items does not matter.
		rec := adminCancel(order.ID, fmt.Sprintf(`{"product_id": %d, %s}, {"product_id": %d, %s}`, silgi.ID, tt.silgi, kalem.ID, tt.kalem))
		var got cancellationJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %q", tt.status, rec.Code, rec.Body)
		}
		checkTime(t, "cancelled_at", got.CancelledAt, "now")
		want := "cancelled|admin|-|-|" + tt.want
		if got.text() != want || stocks() != tt.stocks {
			t.Errorf("%s: %s with stocks %s, want %s with %s", tt.status, got.text(), stocks(), want, tt.stocks)
		}
		if listed := cancellationOf(t, order.ID).text(); listed != want {
			t.Errorf("%s: the list has %s, want %s", tt.status, listed, want)
		}
		if !strings.Contains(rec.Body.String(), fmt.Sprintf(`"customer":{"id":%d,`, id)) {
			t.Errorf("%s: %s, want the customer in it", tt.status, rec.Body)
		}

		// The customer sees who cancelled it and when, not why. The dates of the steps stay.
		wantSeen := strings.Replace(before, `"status":"`+tt.status+`"`, `"status":"cancelled"`, 1)
		wantSeen = strings.Replace(wantSeen, `"cancelled_at":null,"cancelled_by":null`, `"cancelled_at":"`+*got.CancelledAt+`","cancelled_by":"admin"`, 1)
		if seen := sendAsUser(id, http.MethodGet, path, "").Body.String(); seen != wantSeen {
			t.Errorf("%s: the customer sees %s, want %s", tt.status, seen, wantSeen)
		}
		if list := sendAsUser(id, http.MethodGet, "/api/orders", "").Body.String(); strings.TrimSpace(list) != "["+strings.TrimSpace(wantSeen)+"]" {
			t.Errorf("%s: the list of the customer = %s, want %s", tt.status, list, wantSeen)
		}
	}
}

func TestAdminCancelErrors(t *testing.T) {
	const (
		every  = "items must have every product of the order exactly once"
		number = "restock must be between 0 and the ordered quantity"
		reason = "reason must be one of damaged, missing, used, other"
		needed = "reason is required when restock is less than the ordered quantity"
		extra  = "reason is only allowed when restock is less than the ordered quantity"
		empty  = "note is required with the reason other"
		alone  = "note is only allowed with the reason other"
		long   = "note must be at most 200 characters, without \\u0000"
		mug    = `{"product_id": 2, "restock": 2}`
		book   = `{"product_id": 3, "restock": 1}`
	)
	id, order := orderOf(t, map[int]int{2: 2, 3: 1})
	before := cancellationOf(t, order.ID).text()

	for _, tt := range []struct{ items, message string }{
		{``, every},
		{mug, every},
		{mug + "," + book + "," + mug, every},
		{mug + "," + mug, every},
		{mug + `, {"product_id": 1, "restock": 1}`, every},
		{mug + "," + book + `, {"product_id": 1, "restock": 1}`, every},
		{mug + `, {"restock": 1}`, every},
		{book + `, {"product_id": 2}`, number},
		{book + `, {"product_id": 2, "restock": null}`, number},
		{book + `, {"product_id": 2, "restock": -1, "reason": "damaged"}`, number},
		{book + `, {"product_id": 2, "restock": 3}`, number},
		{book + `, {"product_id": 2, "restock": 1.5, "reason": "damaged"}`, "invalid or too large JSON body"},
		{book + `, {"product_id": 2, "restock": 1}`, needed},
		{book + `, {"product_id": 2, "restock": 0, "reason": null}`, needed},
		{book + `, {"product_id": 2, "restock": 2, "reason": "damaged"}`, extra},
		{book + `, {"product_id": 2, "restock": 1, "reason": ""}`, reason},
		{book + `, {"product_id": 2, "restock": 1, "reason": "changed_mind"}`, reason}, // only a customer's
		{book + `, {"product_id": 2, "restock": 1, "reason": "other"}`, empty},
		{book + `, {"product_id": 2, "restock": 1, "reason": "other", "note": "  "}`, empty},
		{book + `, {"product_id": 2, "restock": 1, "reason": "damaged", "note": "a"}`, alone},
		{book + `, {"product_id": 2, "restock": 2, "note": "a"}`, alone},
		{book + `, {"product_id": 2, "restock": 1, "reason": "other", "note": "a\u0000"}`, long},
		{book + `, {"product_id": 2, "restock": 1, "reason": "other", "note": "` + strings.Repeat("ş", 201) + `"}`, long},
	} {
		checkError(t, tt.items, adminCancel(order.ID, tt.items), http.StatusBadRequest, tt.message)
	}
	good := `{"items": [` + mug + "," + book + `]}`
	path := fmt.Sprintf("/api/admin/orders/%d/cancel", order.ID)
	for body, message := range map[string]string{"": "invalid or too large JSON body", `{}`: every, `{"items": null}`: every} {
		checkError(t, "body "+body, sendAs(adminToken(), http.MethodPost, path, body), http.StatusBadRequest, message)
	}
	checkError(t, "abc", sendAs(adminToken(), http.MethodPost, "/api/admin/orders/abc/cancel", good), http.StatusBadRequest, "invalid id in URL")
	checkError(t, "no such order", adminCancel(999999, mug+","+book), http.StatusNotFound, "order not found")
	checkError(t, "the customer", sendAsUser(id, http.MethodPost, path, good), http.StatusForbidden, "only an admin can do this")
	if rec := sendAs("", http.MethodPost, path, good); rec.Code != http.StatusUnauthorized {
		t.Errorf("without a token: status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := cancellationOf(t, order.ID).text(); got != before || stockOf(t, 2) != "98" || stockOf(t, 3) != "99" {
		t.Errorf("order = %s with stocks %s %s, want %s with 98 99", got, stockOf(t, 2), stockOf(t, 3), before)
	}

	if rec := adminCancel(order.ID, mug+","+book); rec.Code != http.StatusOK {
		t.Fatalf("cancel: %d %q", rec.Code, rec.Body)
	}
	checkError(t, "again", adminCancel(order.ID, mug+","+book), http.StatusConflict, "order is cancelled")
	checkError(t, "again, with nothing", adminCancel(order.ID, ""), http.StatusConflict, "order is cancelled")
	checkError(t, "again, the customer", cancelOrder(id, order.ID, `{}`), http.StatusConflict, "order is cancelled")
}

func TestAdminCancelWithDeletedProduct(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 5}`)
	silgi := createProduct(t, `{"name": "Silgi", "price": 500, "stock": 5}`)
	_, order := orderOf(t, map[int]int{kalem.ID: 3, silgi.ID: 2})
	if rec := sendProduct(http.MethodDelete, fmt.Sprint(kalem.ID)); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %q", rec.Code, rec.Body)
	}
	rec := adminCancel(order.ID, fmt.Sprintf(`{"product_id": %d, "restock": 1, "reason": "other", "note": "a"}, {"product_id": %d, "restock": 1, "reason": "used"}`, kalem.ID, silgi.ID))
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel: %d %q", rec.Code, rec.Body)
	}
	if got, want := cancellationOf(t, order.ID).text(), "cancelled|admin|-|-|0/3 - -|1/2 used -"; got != want || stockOf(t, silgi.ID) != "4" {
		t.Errorf("order = %s with stock %s, want %s with 4", got, stockOf(t, silgi.ID), want)
	}
}

func TestCancelByCustomerAndAdminAtTheSameTime(t *testing.T) {
	removeAddedProducts(t)
	kalem := createProduct(t, `{"name": "Kalem", "price": 1500, "stock": 100}`)
	for i := range 20 {
		id, order := orderOf(t, map[int]int{kalem.ID: 2})
		var mine, theirs int
		var wg sync.WaitGroup
		wg.Go(func() { mine = cancelOrder(id, order.ID, `{}`).Code })
		wg.Go(func() { theirs = adminCancel(order.ID, fmt.Sprintf(`{"product_id": %d, "restock": 2}`, kalem.ID)).Code })
		wg.Wait()
		if min(mine, theirs) != http.StatusOK || max(mine, theirs) != http.StatusConflict || stockOf(t, kalem.ID) != "100" {
			t.Errorf("%d: customer = %d, admin = %d, stock = %s, want one 200, one 409 and 100", i, mine, theirs, stockOf(t, kalem.ID))
		}
	}
}
