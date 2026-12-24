package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	"vibe-shop/internal/store"
)

// namedToken makes a token like tokenFor, with the username in it.
func namedToken(keycloakID, username string) string {
	return keycloakToken(jwt.SigningMethodRS256, "one", testKey, jwt.MapClaims{
		"sub": keycloakID, "preferred_username": username, "realm_access": map[string]any{"roles": []string{"default-roles-vibe-shop"}}})
}

// getAdminOrders, as the admin, asks for the orders of everyone; query is what comes after the ?.
func getAdminOrders(query string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), http.MethodGet, "/api/admin/orders?"+query, "")
}

// orderListJSON is the answer of GET /api/admin/orders. The items are only counted on by their numbers.
type orderListJSON struct {
	Items     []struct{ ID int }
	Total     int
	Page      int
	PageCount int `json:"page_count"`
}

func readAdminOrders(t *testing.T, query string) orderListJSON {
	t.Helper()
	rec := getAdminOrders(query)
	var list orderListJSON
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &list) != nil {
		t.Fatalf("?%s: %d %.200s, want 200 with a page", query, rec.Code, rec.Body)
	}
	return list
}

// orderAs orders one Kupa with this token and returns the order.
func orderAs(t *testing.T, token string) store.Order {
	t.Helper()
	if rec := sendAs(token, http.MethodPost, "/api/cart/items", `{"product_id": 2, "quantity": 1}`); rec.Code != http.StatusOK {
		t.Fatalf("add: %d %q", rec.Code, rec.Body)
	}
	rec := sendAs(token, http.MethodPost, "/api/orders", orderBody)
	var order store.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("order: %d %q", rec.Code, rec.Body)
	}
	return order
}

func TestAdminOrdersPages(t *testing.T) {
	dsn := useNewDatabase(t, "admin_order_pages")
	reopen(t, dsn)
	if got := getAdminOrders("").Body.String(); got != `{"items":[],"total":0,"page":1,"page_count":0}`+"\n" {
		t.Errorf("without orders: %q", got)
	}
	execSQLIn(t, dsn, "INSERT INTO users (keycloak_id) VALUES ('customer')")
	for _, tt := range []struct{ count, pages, last int }{{12, 1, 12}, {13, 2, 1}, {25, 3, 1}} {
		execSQLIn(t, dsn, fmt.Sprintf("INSERT INTO orders (user_id, created_at) SELECT id, now() FROM users, generate_series((SELECT count(*) FROM orders) + 1, %d) WHERE keycloak_id = 'customer'", tt.count))
		var got []int
		for page := 1; page <= tt.pages; page++ {
			list := readAdminOrders(t, fmt.Sprintf("page=%d", page))
			want := 12
			if page == tt.pages {
				want = tt.last
			}
			if len(list.Items) != want || list.Total != tt.count || list.Page != page || list.PageCount != tt.pages {
				t.Errorf("%d orders, page %d: %d items, %+v", tt.count, page, len(list.Items), list)
			}
			for _, item := range list.Items {
				got = append(got, item.ID)
			}
		}
		// All of them, each once, the newest first.
		want := make([]int, tt.count)
		for i := range want {
			want[i] = tt.count - i
		}
		if !slices.Equal(got, want) {
			t.Errorf("%d orders: %v, want %v", tt.count, got, want)
		}
	}
	for _, page := range []int{4, 9223372036854775807} {
		if list := readAdminOrders(t, fmt.Sprintf("page=%d", page)); list.Items == nil || len(list.Items) != 0 || list.Total != 25 || list.PageCount != 3 {
			t.Errorf("page %d = %+v, want no items of 25", page, list)
		}
	}

	execSQLIn(t, dsn, "UPDATE orders SET status = 'shipped' WHERE id <= 13")
	execSQLIn(t, dsn, "UPDATE orders SET status = 'delivered' WHERE id = 20")
	execSQLIn(t, dsn, "UPDATE orders SET status = 'cancelled' WHERE id IN (15, 25)")
	for _, tt := range []struct {
		query               string
		total, pages, first int
	}{
		{"status=received", 9, 1, 24},
		{"status=cancelled", 2, 1, 25},
		{"status=shipped", 13, 2, 13},
		{"status=shipped&page=2", 13, 2, 1},
		{"status=delivered", 1, 1, 20},
	} {
		if list := readAdminOrders(t, tt.query); list.Total != tt.total || list.PageCount != tt.pages || len(list.Items) == 0 || list.Items[0].ID != tt.first {
			t.Errorf("?%s = %+v, want %+v", tt.query, list, tt)
		}
	}
}

func TestAdminOrdersShowWhoOrdered(t *testing.T) {
	reopen(t, useNewDatabase(t, "admin_order_customers"))
	ayse := namedToken("ayse-id", "ayse")
	first := orderAs(t, ayse)
	orderAs(t, tokenFor("nameless-id"))

	mine := strings.TrimSpace(sendAs(ayse, http.MethodGet, fmt.Sprintf("/api/orders/%d", first.ID), "").Body.String())
	nameless := strings.TrimSpace(sendAs(tokenFor("nameless-id"), http.MethodGet, "/api/orders/2", "").Body.String())
	// The admin gets what the customer gets, the customer, and why it was cancelled.
	withCustomer := func(order, customer string) string {
		start, rest, _ := strings.Cut(order, `"items":[`)
		items, end, _ := strings.Cut(rest, "}],")
		return start + strings.TrimSuffix(end, "}") +
			`,"items":[` + items + `,"restocked":null,"restock_reason":null,"restock_note":null}],"cancel_reason":null,"cancel_note":null,"customer":` + customer + "}"
	}
	want := `{"items":[` + withCustomer(nameless, `{"id":2,"username":null}`) + "," + withCustomer(mine, `{"id":1,"username":"ayse"}`) + `],"total":2,"page":1,"page_count":1}` + "\n"
	if got := getAdminOrders("").Body.String(); got != want {
		t.Errorf("orders = %s, want %s", got, want)
	}

	rec := putStatus("1", `{"status": "delivered"}`)
	changed := strings.TrimSpace(sendAs(ayse, http.MethodGet, "/api/orders/1", "").Body.String())
	if want := withCustomer(changed, `{"id":1,"username":"ayse"}`); strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("after the change = %s, want %s", rec.Body, want)
	}
	for what, rec := range map[string]*httptest.ResponseRecorder{
		"own orders":           sendAs(ayse, http.MethodGet, "/api/orders", ""),
		"own order":            sendAs(ayse, http.MethodGet, "/api/orders/1", ""),
		"one order, the admin": getOrder(1),
	} {
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "customer") {
			t.Errorf("%s: %d %s, want an order without the customer", what, rec.Code, rec.Body)
		}
	}
}

func TestUsernameFollowsTheToken(t *testing.T) {
	reopen(t, useNewDatabase(t, "usernames"))
	orderAs(t, tokenFor("some-id")) // someone from before V13, whose name is not known
	for _, tt := range []struct{ token, want string }{
		{tokenFor("some-id"), "null"},
		{namedToken("some-id", "ayse"), `"ayse"`},
		{namedToken("some-id", "ayse"), `"ayse"`},
		{namedToken("some-id", "ayse-yilmaz"), `"ayse-yilmaz"`},
		{tokenFor("some-id"), `"ayse-yilmaz"`}, // a token without a name does not remove it
	} {
		if rec := sendAs(tt.token, http.MethodGet, "/api/cart", ""); rec.Code != http.StatusOK {
			t.Fatalf("cart: %d %q", rec.Code, rec.Body)
		}
		if got := getAdminOrders("").Body.String(); !strings.Contains(got, `"customer":{"id":1,"username":`+tt.want+"}") {
			t.Errorf("orders = %s, want the username %s", got, tt.want)
		}
	}
	// After Keycloak is reset, the same name comes with another id.
	if rec := sendAs(namedToken("new-id", "ayse-yilmaz"), http.MethodGet, "/api/cart", ""); rec.Code != http.StatusOK {
		t.Errorf("the same name again: %d %q", rec.Code, rec.Body)
	}
}

func TestAdminOrdersErrors(t *testing.T) {
	const status, page = "status must be received, shipped, delivered or cancelled", "page must be a whole number, at least 1"
	for query, want := range map[string]string{
		"status=": status, "status=paid": status, "status=Shipped": status, "status=shipped%00": status,
		"page=": page, "page=0": page, "page=-1": page, "page=abc": page, "page=1.5": page,
	} {
		checkError(t, query, getAdminOrders(query), http.StatusBadRequest, want)
	}
	for _, query := range []string{"", "?page=abc"} {
		checkError(t, "a customer", sendAsUser(newUser(t), http.MethodGet, "/api/admin/orders"+query, ""), http.StatusForbidden, "only an admin can do this")
		if rec := sendAs("", http.MethodGet, "/api/admin/orders"+query, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("without a token: status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	}
}
