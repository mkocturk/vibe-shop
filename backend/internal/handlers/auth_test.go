package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"vibe-shop/internal/store"
)

// tokenFor makes a token for the person with this id in Keycloak, who has these roles.
func tokenFor(keycloakID string, roles ...string) string {
	return keycloakToken(jwt.SigningMethodRS256, "one", testKey, jwt.MapClaims{
		"sub": keycloakID, "realm_access": map[string]any{"roles": append(roles, "default-roles-vibe-shop")}})
}

func adminToken() string { return tokenFor("the-admin", "admin") }

// sendAs sends a request with a token, or without one if it is empty, and returns the response.
func sendAs(token, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)
	return rec
}

// queryText reads one value directly from the test database.
func queryText(t *testing.T, sql string, args ...any) string {
	t.Helper()
	db, err := gorm.Open(postgres.Open(testDSN), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := db.DB(); err == nil {
		defer conn.Close()
	}
	var value string
	if err := db.Raw(sql, args...).Scan(&value).Error; err != nil {
		t.Fatal(err)
	}
	return value
}

// Every request that changes products, once valid and once with other mistakes in it: permission is checked first.
var productChanges = []struct{ method, path, body string }{
	{http.MethodPost, "/api/products", `{"name": "Kalem", "price": 1500, "stock": 40}`},
	{http.MethodPut, "/api/products/2", `{"name": "Kalem", "price": 1500, "stock": 40}`},
	{http.MethodDelete, "/api/products/2", ""},
	{http.MethodPost, "/api/products", "not json"},
	{http.MethodPut, "/api/products/abc", "not json"},
	{http.MethodDelete, "/api/products/999999", ""},
}

func checkProductsUnchanged(t *testing.T) {
	t.Helper()
	if got, err := allProducts(); err != nil || !sameProducts(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

func TestProductChangesNeedAdmin(t *testing.T) {
	// "admin" counts only as a role of the realm, not as a role in another application.
	elsewhere := keycloakToken(jwt.SigningMethodRS256, "one", testKey, jwt.MapClaims{"realm_access": nil,
		"resource_access": map[string]any{"account": map[string]any{"roles": []string{"admin"}}}})
	for _, c := range productChanges {
		if rec := sendAs("", c.method, c.path, c.body); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a token: status = %d, want %d", c.method, c.path, rec.Code, http.StatusUnauthorized)
		}
		for name, token := range map[string]string{"customer": tokenFor("a-customer", "Admin", "administrator"), "admin elsewhere": elsewhere} {
			if rec := sendAs(token, c.method, c.path, c.body); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s as %s: status = %d, want %d", c.method, c.path, name, rec.Code, http.StatusForbidden)
			}
		}
	}
	checkProductsUnchanged(t)
}

func TestBadTokensGetUnauthorized(t *testing.T) {
	good := adminToken()
	headers := map[string]string{"no scheme": good, "other scheme": "Basic " + good}
	for name, token := range badTokens() {
		headers[name] = "Bearer " + token
	}
	for name, header := range headers {
		req := httptest.NewRequest(http.MethodDelete, "/api/products/2", nil)
		req.Header.Set("Authorization", header)
		rec := httptest.NewRecorder()
		newMux().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, http.StatusUnauthorized)
		}
	}
	checkProductsUnchanged(t)
}

func TestWithoutKeycloakKeys(t *testing.T) {
	fake := useFakeKeycloak(t, jwk("one", "sig", "RS256", testKey))
	fake.down.Store(true)
	customer := tokenFor("no-keys")
	for _, tt := range []struct {
		token, method, path string
		want                int
	}{
		{customer, http.MethodGet, "/api/cart", http.StatusServiceUnavailable},
		{customer, http.MethodPost, "/api/orders", http.StatusServiceUnavailable},
		{customer, http.MethodGet, "/api/orders", http.StatusServiceUnavailable},
		{customer, http.MethodPost, "/api/products", http.StatusServiceUnavailable},
		{"", http.MethodGet, "/api/cart", http.StatusUnauthorized},
		{"", http.MethodGet, "/api/products", http.StatusOK},
		{customer, http.MethodGet, "/api/products", http.StatusServiceUnavailable},
		{customer, http.MethodGet, "/api/products/1", http.StatusServiceUnavailable},
		{"", http.MethodGet, "/health", http.StatusOK},
	} {
		if rec := sendAs(tt.token, tt.method, tt.path, ""); rec.Code != tt.want {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, rec.Code, tt.want)
		}
	}

	fake.down.Store(false)
	letKeysBeFetchedAgain()
	if rec := sendAs(customer, http.MethodGet, "/api/cart", ""); rec.Code != http.StatusOK {
		t.Errorf("Keycloak up again: status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestOldLoginPathsAreGone(t *testing.T) {
	for _, path := range []string{"/api/register", "/api/login"} {
		if rec := sendAs("", http.MethodPost, path, `{"username": "ayse", "password": "gizli-parola"}`); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}

func TestUsersHoldOnlyTheKeycloakIDAndUsername(t *testing.T) {
	got := queryText(t, `SELECT string_agg(column_name, ',' ORDER BY column_name) FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'users'`)
	if want := "id,keycloak_id,username"; got != want {
		t.Errorf("columns = %q, want %q", got, want)
	}
}

func TestFirstRequestsAtTheSameTimeAddOneUser(t *testing.T) {
	keycloakID := fmt.Sprintf("same-%d", time.Now().UnixNano()) // new each time, so the test can be repeated with -count
	token := tokenFor(keycloakID)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if rec := sendAs(token, http.MethodPost, "/api/cart/items", `{"product_id": 2, "quantity": 1}`); rec.Code != http.StatusOK {
				t.Errorf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
			}
		})
	}
	wg.Wait()
	if got := queryText(t, "SELECT count(*)::text FROM users WHERE keycloak_id = ?", keycloakID); got != "1" {
		t.Errorf("%s users, want 1", got)
	}
	if rec := sendAs(token, http.MethodGet, "/api/cart", ""); !strings.Contains(rec.Body.String(), `"quantity":8`) {
		t.Errorf("cart = %s, want 8 of product 2", rec.Body)
	}
}

// GORM writes failed statements to standard output with their values, unless its logger is off.
func TestDatabaseErrorIsLoggedWithoutTheToken(t *testing.T) {
	out, err := os.Create(t.TempDir() + "/log")
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	log.SetOutput(out)
	t.Cleanup(func() { os.Stdout = stdout; log.SetOutput(os.Stderr) })

	dsn := useNewDatabase(t, "log_test")
	reopen(t, dsn)
	execSQLIn(t, dsn, "ALTER TABLE users DROP COLUMN keycloak_id")
	token := tokenFor("log-user")
	if rec := sendAs(token, http.MethodGet, "/api/cart", ""); rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	out.Seek(0, io.SeekStart)
	logged, _ := io.ReadAll(out)
	if !strings.Contains(string(logged), "keycloak_id") {
		t.Errorf("the error itself is not in the log: %q", logged)
	}
	if strings.Contains(string(logged), token) || strings.Contains(string(logged), "log-user") {
		t.Errorf("the log holds the token or the user: %s", logged)
	}
}

// withStock returns the products as an admin sees them.
func withStock(products []store.Product) []store.Product {
	products = slices.Clone(products) // the caller's slice may be wantProducts
	for i := range products {
		products[i] = products[i].WithStock()
	}
	return products
}

func TestProductReadsShowStockOnlyToAdmin(t *testing.T) {
	forAdmin := pageOf(withStock(wantProducts))
	forAdmin.StockCounts = &store.StockCounts{All: 3, In: 3, Out: 0}
	for _, tt := range []struct{ name, token, list, one string }{
		{"admin", adminToken(), publicJSON(t, forAdmin), publicJSON(t, wantProducts[1].WithStock())},
		{"customer", tokenFor("a-customer"), publicJSON(t, pageOf(wantProducts)), publicJSON(t, wantProducts[1])},
		{"no token", "", publicJSON(t, pageOf(wantProducts)), publicJSON(t, wantProducts[1])},
	} {
		if rec := sendAs(tt.token, http.MethodGet, "/api/products", ""); rec.Code != http.StatusOK || rec.Body.String() != tt.list {
			t.Errorf("list as %s: %d %q, want %d %q", tt.name, rec.Code, rec.Body, http.StatusOK, tt.list)
		}
		if rec := sendAs(tt.token, http.MethodGet, "/api/products/2", ""); rec.Code != http.StatusOK || rec.Body.String() != tt.one {
			t.Errorf("product as %s: %d %q, want %d %q", tt.name, rec.Code, rec.Body, http.StatusOK, tt.one)
		}
	}
	if got := publicJSON(t, wantProducts[1].WithStock()); !strings.Contains(got, `"stock":100`) {
		t.Errorf("admin JSON %q has no stock count", got)
	}
}

func TestProductReadsWithBadTokenGetUnauthorized(t *testing.T) {
	headers := map[string]string{"empty": "", "other scheme": "Basic " + adminToken()}
	for name, token := range badTokens() {
		headers[name] = "Bearer " + token
	}
	// The token is checked before the id, like every other error.
	for _, path := range []string{"/api/products", "/api/products/2", "/api/products/abc", "/api/products/999999"} {
		for name, header := range headers {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Authorization", header)
			rec := httptest.NewRecorder()
			newMux().ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s with %s: status = %d, want %d", path, name, rec.Code, http.StatusUnauthorized)
			}
		}
	}
}
