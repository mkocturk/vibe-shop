package handlers

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testIssuer = "http://keycloak.test/realms/vibe-shop"

var testKey, otherKey = newRSAKey(), newRSAKey()

func newRSAKey() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
}

// fakeKeycloak publishes public keys the way Keycloak does. It only answers while it is up.
type fakeKeycloak struct {
	url     string
	down    atomic.Bool
	fetches atomic.Int32
	keys    atomic.Value // []map[string]string
}

func jwk(kid, use, alg string, key *rsa.PrivateKey) map[string]string {
	encode := base64.RawURLEncoding.EncodeToString
	return map[string]string{"kid": kid, "kty": "RSA", "use": use, "alg": alg,
		"n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes())}
}

// sharedKeycloak is what tests use unless they call useFakeKeycloak. TestMain starts it.
var sharedKeycloak *fakeKeycloak

// useFakeKeycloak makes the API read its keys from a new fake Keycloak, with nothing downloaded yet.
// When the test ends, the API goes back to the shared one.
func useFakeKeycloak(t *testing.T, keys ...map[string]string) *fakeKeycloak {
	fake, stop := startFakeKeycloak(keys...)
	t.Cleanup(func() { stop(); SetKeycloak(testIssuer, sharedKeycloak.url) })
	SetKeycloak(testIssuer, fake.url)
	return fake
}

func startFakeKeycloak(keys ...map[string]string) (fake *fakeKeycloak, stop func()) {
	fake = &fakeKeycloak{}
	fake.keys.Store(keys)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fake.fetches.Add(1)
		if fake.down.Load() {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"keys": fake.keys.Load()})
	}))
	fake.url = server.URL
	return fake, server.Close
}

// letKeysBeFetchedAgain stands for waiting keysInterval.
func letKeysBeFetchedAgain() {
	fetchMu.Lock()
	defer fetchMu.Unlock()
	lastFetch = time.Now().Add(-keysInterval)
}

// keycloakToken signs a token with the claims of a real one. changes replaces claims; a nil value removes one.
func keycloakToken(method jwt.SigningMethod, kid string, key any, changes jwt.MapClaims) string {
	claims := jwt.MapClaims{
		"iss": testIssuer, "aud": []string{"vibe-shop-api", "account"}, "sub": "b2a5694b-3080-4513-b7a5-0a864228ecee",
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "azp": "vibe-shop-cli", "typ": "Bearer",
		"realm_access": map[string]any{"roles": []string{"default-roles-vibe-shop", "admin"}},
	}
	for name, value := range changes {
		if claims[name] = value; value == nil {
			delete(claims, name)
		}
	}
	token := jwt.NewWithClaims(method, claims)
	if token.Header["kid"] = kid; kid == "" {
		delete(token.Header, "kid")
	}
	signed, err := token.SignedString(key)
	if err != nil {
		panic(err)
	}
	return signed
}

func goodToken(kid string, key *rsa.PrivateKey) string {
	return keycloakToken(jwt.SigningMethodRS256, kid, key, nil)
}

func TestKeycloakTokenIsAccepted(t *testing.T) {
	useFakeKeycloak(t, jwk("enc", "enc", "RSA-OAEP", otherKey), jwk("one", "sig", "RS256", testKey))
	claims, err := parseKeycloakToken(goodToken("one", testKey))
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "b2a5694b-3080-4513-b7a5-0a864228ecee" || !slices.Contains(claims.RealmAccess.Roles, "admin") {
		t.Errorf("claims = %+v, want the subject and the admin role", claims)
	}
}

// badTokens returns one token for every way a token can be wrong, when Keycloak signs with testKey as "one".
func badTokens() map[string]string {
	rs256 := jwt.SigningMethodRS256
	publicKey := []byte(base64.RawURLEncoding.EncodeToString(testKey.N.Bytes()))
	good := goodToken("one", testKey)
	return map[string]string{
		"empty":               "",
		"not a token":         "abc",
		"changed":             good[:len(good)-5] + "AAAAA",
		"expired":             keycloakToken(rs256, "one", testKey, jwt.MapClaims{"exp": time.Now().Add(-time.Second).Unix()}),
		"never expires":       keycloakToken(rs256, "one", testKey, jwt.MapClaims{"exp": nil}),
		"other key":           goodToken("one", otherKey),
		"unknown key":         goodToken("two", otherKey),
		"encryption key":      goodToken("enc", otherKey),
		"no key id":           goodToken("", testKey),
		"other issuer":        keycloakToken(rs256, "one", testKey, jwt.MapClaims{"iss": "http://keycloak.test/realms/master"}),
		"no issuer":           keycloakToken(rs256, "one", testKey, jwt.MapClaims{"iss": nil}),
		"other audience":      keycloakToken(rs256, "one", testKey, jwt.MapClaims{"aud": "account"}),
		"no audience":         keycloakToken(rs256, "one", testKey, jwt.MapClaims{"aud": nil}),
		"no subject":          keycloakToken(rs256, "one", testKey, jwt.MapClaims{"sub": nil}),
		"RS512":               keycloakToken(jwt.SigningMethodRS512, "one", testKey, nil),
		"HS256 by public key": keycloakToken(jwt.SigningMethodHS256, "one", publicKey, nil),
		"not signed":          keycloakToken(jwt.SigningMethodNone, "one", jwt.UnsafeAllowNoneSignatureType, nil),
	}
}

func TestKeycloakBadTokensAreRefused(t *testing.T) {
	useFakeKeycloak(t, jwk("enc", "enc", "RSA-OAEP", otherKey), jwk("one", "sig", "RS256", testKey))
	for name, token := range badTokens() {
		if _, err := parseKeycloakToken(token); err == nil || errors.Is(err, errNoKeys) {
			t.Errorf("%s: error = %v, want a refused token", name, err)
		}
	}
}

func TestKeycloakComesUpLater(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	fake := useFakeKeycloak(t, jwk("one", "sig", "RS256", testKey))
	fake.down.Store(true)
	token := goodToken("one", testKey)
	for range 3 {
		if _, err := parseKeycloakToken(token); !errors.Is(err, errNoKeys) {
			t.Errorf("Keycloak down: error = %v, want %v", err, errNoKeys)
		}
	}
	if got := fake.fetches.Load(); got != 1 {
		t.Errorf("%d downloads, want 1 in %v", got, keysInterval)
	}
	if !strings.Contains(logged.String(), "502") || strings.Contains(logged.String(), token) {
		t.Errorf("log = %q, want the reason and no token", &logged)
	}

	fake.down.Store(false)
	letKeysBeFetchedAgain()
	if _, err := parseKeycloakToken(token); err != nil {
		t.Errorf("Keycloak up again: %v", err)
	}
}

func TestKeycloakKeysStayWhenItGoesDown(t *testing.T) {
	fake := useFakeKeycloak(t, jwk("one", "sig", "RS256", testKey))
	parseKeycloakToken(goodToken("one", testKey))
	fake.down.Store(true)
	letKeysBeFetchedAgain()
	if _, err := parseKeycloakToken(goodToken("two", otherKey)); err == nil || errors.Is(err, errNoKeys) {
		t.Errorf("unknown key: error = %v, want a refused token", err)
	}
	if _, err := parseKeycloakToken(goodToken("one", testKey)); err != nil {
		t.Errorf("known key: %v", err)
	}
}

func TestKeycloakChangesItsKey(t *testing.T) {
	fake := useFakeKeycloak(t, jwk("one", "sig", "RS256", testKey))
	parseKeycloakToken(goodToken("one", testKey))
	fake.keys.Store([]map[string]string{jwk("two", "sig", "RS256", otherKey)})
	letKeysBeFetchedAgain()
	if _, err := parseKeycloakToken(goodToken("two", otherKey)); err != nil {
		t.Errorf("new key: %v", err)
	}
	if _, err := parseKeycloakToken(goodToken("one", testKey)); err == nil {
		t.Error("a token signed with the removed key was accepted")
	}
}

func TestKeycloakKeysAreFetchedOnce(t *testing.T) {
	fake := useFakeKeycloak(t, jwk("one", "sig", "RS256", testKey))
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := parseKeycloakToken(goodToken("one", testKey)); err != nil {
				t.Errorf("good token: %v", err)
			}
		})
		wg.Go(func() { parseKeycloakToken(goodToken("made-up", otherKey)) })
	}
	wg.Wait()
	if got := fake.fetches.Load(); got != 1 {
		t.Errorf("%d downloads, want 1", got)
	}
}

func TestSetKeycloakFindsTheKeysAddress(t *testing.T) {
	t.Cleanup(func() { SetKeycloak(testIssuer, sharedKeycloak.url) })
	SetKeycloak(testIssuer, "")
	if want := testIssuer + "/protocol/openid-connect/certs"; keycloakKeysURL != want {
		t.Errorf("keys address = %q, want %q", keycloakKeysURL, want)
	}
}
