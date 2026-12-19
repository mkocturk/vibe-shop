package handlers

import (
	"encoding/json"
	"errors"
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

const (
	testSecret        = "only-for-tests-only-for-tests-123"
	testAdminPassword = "test-admin-parola"
)

// signToken makes a token for a user. With other arguments than tokenFor uses, it makes a bad one.
func signToken(method jwt.SigningMethod, key any, id, username string, expires *jwt.NumericDate) string {
	token, err := jwt.NewWithClaims(method, tokenClaims{Username: username,
		RegisteredClaims: jwt.RegisteredClaims{Subject: id, ExpiresAt: expires}}).SignedString(key)
	if err != nil {
		panic(err)
	}
	return token
}

func tokenFor(id, username string) string {
	return signToken(jwt.SigningMethodHS256, []byte(testSecret), id, username, jwt.NewNumericDate(time.Now().Add(time.Hour)))
}

// adminToken works in every test database, because the admin is always the first user.
func adminToken() string { return tokenFor("1", "admin") }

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

// postUser sends a username and password to /api/register or /api/login and returns the response.
func postUser(path, username, password string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"username": username, "password": password})
	return postBody(path, string(body))
}

func postBody(path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

// userColumn reads one column of a user directly from the test database, or "" if there is no such user.
func userColumn(t *testing.T, username, column string) string {
	t.Helper()
	db, err := gorm.Open(postgres.Open(testDSN), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := db.DB(); err == nil {
		defer conn.Close()
	}
	var value string
	if err := db.Raw("SELECT "+column+"::text FROM users WHERE username = ?", username).Scan(&value).Error; err != nil {
		t.Fatal(err)
	}
	return value
}

func TestRegisterPOSTAddsCustomer(t *testing.T) {
	rec := postUser("/api/register", "Ayse_1", "gizli-parola")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusCreated, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	// The raw text is compared, so nothing else (such as the password hash) can be in the response.
	if want := fmt.Sprintf(`{"id":%s,"username":"ayse_1"}`+"\n", userColumn(t, "ayse_1", "id")); rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body, want)
	}
	if got := userColumn(t, "ayse_1", "is_admin"); got != "false" {
		t.Errorf("is_admin = %q, want false", got)
	}
}

func TestRegisterPOSTStoresOnlyASaltedHash(t *testing.T) {
	const password = "ayni-parola"
	for _, name := range []string{"salt-one", "salt-two"} {
		if rec := postUser("/api/register", name, password); rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
		}
	}
	if row := userColumn(t, "salt-one", "users"); strings.Contains(row, password) { // the whole row as text
		t.Errorf("the row holds the password: %s", row)
	}
	first, second := userColumn(t, "salt-one", "password_hash"), userColumn(t, "salt-two", "password_hash")
	if !strings.HasPrefix(first, "pbkdf2-sha256$600000$") {
		t.Errorf("password_hash = %q, want pbkdf2-sha256 with 600000 rounds", first)
	}
	if first == second {
		t.Errorf("the same password gave the same hash: %s", first)
	}
}

func TestRegisterPOSTAcceptsLimits(t *testing.T) {
	for _, tt := range []struct{ username, password string }{
		{"abc", "12345678"},
		{strings.Repeat("a", 30), strings.Repeat("p", 72)},
		{"a-_9", "şşşşşşşş"}, // characters are counted, not bytes
		{"long-turkish", strings.Repeat("ş", 72)},
	} {
		if rec := postUser("/api/register", tt.username, tt.password); rec.Code != http.StatusCreated {
			t.Errorf("%q, %q: status = %d, want %d, body %q", tt.username, tt.password, rec.Code, http.StatusCreated, rec.Body)
		}
	}
}

func TestRegisterPOSTErrors(t *testing.T) {
	for _, body := range []string{
		`not json`,
		`{}`,
		`{"username": "eksik-parola"}`,
		`{"password": "12345678"}`,
		`{"username": "ab", "password": "12345678"}`,
		`{"username": "` + strings.Repeat("a", 31) + `", "password": "12345678"}`,
		`{"username": "ayşe", "password": "12345678"}`,
		`{"username": "a b c", "password": "12345678"}`,
		`{"username": "abc\n", "password": "12345678"}`,
		`{"username": "abc\u0000", "password": "12345678"}`,
		`{"username": "kisa-parola", "password": "1234567"}`,
		`{"username": "kisa-parola", "password": "şşşşşşş"}`,
		`{"username": "uzun-parola", "password": "` + strings.Repeat("p", 73) + `"}`,
	} {
		if rec := postBody("/api/register", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
		}
	}
	if got := userColumn(t, "kisa-parola", "id"); got != "" {
		t.Errorf("a refused registration added user %s", got)
	}
}

func TestRegisterPOSTTakenUsername(t *testing.T) {
	postUser("/api/register", "taken", "ilk-parola")
	if rec := postUser("/api/register", "TAKEN", "ikinci-parola"); rec.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusConflict)
	}
	if rec := postUser("/api/login", "taken", "ilk-parola"); rec.Code != http.StatusOK {
		t.Errorf("first user's login: status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRegisterPOSTAtTheSameTimeAddsOneUser(t *testing.T) {
	name := fmt.Sprintf("same-%d", time.Now().UnixNano()) // new each time, so the test can be repeated with -count
	codes := make([]int, 5)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i] = postUser("/api/register", name, "gizli-parola").Code })
	}
	wg.Wait()
	count := map[int]int{}
	for _, code := range codes {
		count[code]++
	}
	if count[http.StatusCreated] != 1 || count[http.StatusConflict] != 4 {
		t.Errorf("statuses = %v, want one 201 and four 409", codes)
	}
}

func TestLoginPOSTReturnsTokenFor24Hours(t *testing.T) {
	postUser("/api/register", "login-user", "gizli-parola")
	before := time.Now().Truncate(time.Second)
	rec := postUser("/api/login", "Login-User", "gizli-parola")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %q", rec.Code, http.StatusOK, rec.Body)
	}
	var body struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q is not JSON: %v", rec.Body, err)
	}
	if want := before.Add(24 * time.Hour); body.ExpiresAt.Before(want) || body.ExpiresAt.After(want.Add(time.Minute)) {
		t.Errorf("expires_at = %v, want about %v", body.ExpiresAt, want)
	}
	if !strings.HasSuffix(strings.TrimSpace(rec.Body.String()), `Z"}`) {
		t.Errorf("expires_at is not UTC in %q", rec.Body)
	}
	got := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(body.Token, got, func(*jwt.Token) (any, error) { return []byte(testSecret), nil },
		jwt.WithValidMethods([]string{"HS256"})); err != nil {
		t.Fatalf("token is not valid: %v", err)
	}
	want := jwt.MapClaims{"sub": userColumn(t, "login-user", "id"), "username": "login-user", "exp": float64(body.ExpiresAt.Unix())}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("claims = %v, want %v", got, want)
	}
}

func TestLoginPOSTErrors(t *testing.T) {
	postUser("/api/register", "login-errors", "gizli-parola")
	wrongPassword := postUser("/api/login", "login-errors", "yanlis-parola")
	if wrongPassword.Code != http.StatusUnauthorized {
		t.Errorf("wrong password: status = %d, want %d", wrongPassword.Code, http.StatusUnauthorized)
	}
	for _, username := range []string{"nobody", "", "a b", "abc\x00"} {
		rec := postUser("/api/login", username, "gizli-parola")
		if rec.Code != wrongPassword.Code || rec.Body.String() != wrongPassword.Body.String() {
			t.Errorf("%q: response = %d %q, want the same as for a wrong password", username, rec.Code, rec.Body)
		}
	}
	if rec := postBody("/api/login", "not json"); rec.Code != http.StatusBadRequest {
		t.Errorf("not JSON: status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// GORM writes failed statements to standard output with their values, unless its logger is off.
func TestRegisterPOSTKeepsPasswordAndHashOutOfTheLog(t *testing.T) {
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
	execSQLIn(t, dsn, "ALTER TABLE users DROP COLUMN is_admin")
	if rec := postUser("/api/register", "log-user", "gizli-parola"); rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	out.Seek(0, io.SeekStart)
	logged, _ := io.ReadAll(out)
	if !strings.Contains(string(logged), "is_admin") {
		t.Errorf("the error itself is not in the log: %q", logged)
	}
	if strings.Contains(string(logged), "gizli-parola") || strings.Contains(string(logged), "pbkdf2") {
		t.Errorf("the log holds a password or its hash: %s", logged)
	}
}

func TestSetJWTSecret(t *testing.T) {
	t.Cleanup(func() { SetJWTSecret(testSecret) })
	if err := SetJWTSecret(strings.Repeat("x", 31)); err == nil {
		t.Error("a 31-character secret was accepted")
	}
	if err := SetJWTSecret(strings.Repeat("x", 32)); err != nil {
		t.Errorf("a 32-character secret was refused: %v", err)
	}
	SetJWTSecret("")
	first := string(jwtSecret)
	SetJWTSecret("")
	if len(first) < 32 || first == string(jwtSecret) {
		t.Error("an empty secret must be replaced by a new random one each time")
	}
}

// Every request that changes products, once valid and once with other mistakes in it: permission is checked first.
var productChanges = []struct{ method, path, body string }{
	{http.MethodPost, "/api/products", `{"name": "Kalem", "price": 1500}`},
	{http.MethodPut, "/api/products/2", `{"name": "Kalem", "price": 1500}`},
	{http.MethodDelete, "/api/products/2", ""},
	{http.MethodPost, "/api/products", "not json"},
	{http.MethodPut, "/api/products/abc", "not json"},
	{http.MethodDelete, "/api/products/999999", ""},
}

func TestProductChangesNeedAdmin(t *testing.T) {
	postUser("/api/register", "customer", "gizli-parola")
	customer := tokenFor(userColumn(t, "customer", "id"), "customer")
	for _, c := range productChanges {
		if rec := sendAs("", c.method, c.path, c.body); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a token: status = %d, want %d", c.method, c.path, rec.Code, http.StatusUnauthorized)
		}
		if rec := sendAs(customer, c.method, c.path, c.body); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s as a customer: status = %d, want %d", c.method, c.path, rec.Code, http.StatusForbidden)
		}
	}
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

func TestBadTokensAreRefused(t *testing.T) {
	later := jwt.NewNumericDate(time.Now().Add(time.Hour))
	key := []byte(testSecret)
	good := adminToken()
	headers := map[string]string{
		"not a token":     "Bearer abc",
		"empty":           "Bearer ",
		"no scheme":       good,
		"other scheme":    "Basic " + good,
		"changed":         "Bearer " + good[:len(good)-5] + "AAAAA",
		"expired":         "Bearer " + signToken(jwt.SigningMethodHS256, key, "1", "admin", jwt.NewNumericDate(time.Now().Add(-time.Second))),
		"never expires":   "Bearer " + signToken(jwt.SigningMethodHS256, key, "1", "admin", nil),
		"other secret":    "Bearer " + signToken(jwt.SigningMethodHS256, []byte("another-secret-another-secret-12"), "1", "admin", later),
		"other algorithm": "Bearer " + signToken(jwt.SigningMethodHS512, key, "1", "admin", later),
		"not signed":      "Bearer " + signToken(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, "1", "admin", later),
		"no such user":    "Bearer " + tokenFor("999999", "admin"),
		"other name":      "Bearer " + tokenFor("1", "someone"),
		"id not a number": "Bearer " + tokenFor("abc", "admin"),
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
	if got, err := store.Products(); err != nil || !slices.Equal(got, wantProducts) {
		t.Errorf("products = %v, %v, want %v", got, err, wantProducts)
	}
}

func TestEnsureAdmin(t *testing.T) {
	if err := store.Open(useNewDatabase(t, "ensure_admin")); err != nil {
		t.Fatal(err)
	}
	postUser("/api/register", "customer", "gizli-parola")
	for _, tt := range []struct{ username, password string }{{"customer", "gizli-parola"}, {"a b", "gizli-parola"}, {"boss", "kisa"}} {
		if err := store.EnsureAdmin(tt.username, tt.password); err == nil {
			t.Errorf("%q, %q: no error", tt.username, tt.password)
		}
	}
	if err := store.EnsureAdmin("Boss", "ilk-parola"); err != nil {
		t.Fatal(err)
	}
	if user, err := store.CheckLogin("boss", "ilk-parola"); err != nil || !user.IsAdmin {
		t.Errorf("admin's login = %v, %v, want an admin", user, err)
	}
	if user, err := store.CheckLogin("customer", "gizli-parola"); err != nil || user.IsAdmin {
		t.Errorf("customer's login = %v, %v, want a customer", user, err)
	}

	// There is an admin now, so other settings change nothing.
	for _, tt := range []struct{ username, password string }{{"second", "gizli-parola"}, {"boss", "yeni-parola"}} {
		if err := store.EnsureAdmin(tt.username, tt.password); err != nil {
			t.Errorf("%q: %v", tt.username, err)
		}
		if _, err := store.CheckLogin(tt.username, tt.password); !errors.Is(err, store.ErrWrongLogin) {
			t.Errorf("%q: login = %v, want %v", tt.username, err, store.ErrWrongLogin)
		}
	}
}
