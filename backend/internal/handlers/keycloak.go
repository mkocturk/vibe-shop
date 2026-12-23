package handlers

import (
	"cmp"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// tokenAudience is added to tokens by the vibe-shop-cli client, see keycloak/vibe-shop-realm.json.
	tokenAudience = "vibe-shop-api"
	// keysInterval is the shortest time between two downloads, so made-up tokens cannot keep Keycloak busy.
	keysInterval = 10 * time.Second
)

var (
	errNoKeys     = errors.New("tokens cannot be checked yet: Keycloak is not reachable")
	errUnknownKey = errors.New("token is signed with an unknown key")
)

// keycloakClaims is what the API reads from a Keycloak token. Subject is the user's id in Keycloak.
type keycloakClaims struct {
	Username    string `json:"preferred_username"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	jwt.RegisteredClaims
}

var (
	keycloakIssuer, keycloakKeysURL string

	// keycloakKeys holds the public keys by id. It is nil until the first successful download.
	keycloakKeys atomic.Pointer[map[string]*rsa.PublicKey]
	fetchMu      sync.Mutex // held during a download; also guards lastFetch
	lastFetch    time.Time

	keycloakClient = http.Client{Timeout: 5 * time.Second}
)

// SetKeycloak sets the issuer that tokens must name and the address of its public keys.
// An empty keysURL means the usual address under the issuer. Call it before serving requests.
func SetKeycloak(issuer, keysURL string) {
	keycloakIssuer = issuer
	keycloakKeysURL = cmp.Or(keysURL, issuer+"/protocol/openid-connect/certs")
	keycloakKeys.Store(nil)
	lastFetch = time.Time{}
}

// parseKeycloakToken returns what a valid token says. The error is errNoKeys when no token can be checked yet,
// and anything else means the token itself is bad.
func parseKeycloakToken(token string) (keycloakClaims, error) {
	var claims keycloakClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return keycloakKey(kid)
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}), jwt.WithExpirationRequired(),
		jwt.WithIssuer(keycloakIssuer), jwt.WithAudience(tokenAudience))
	if err == nil && claims.Subject == "" {
		err = errors.New("token has no subject")
	}
	if err != nil {
		return keycloakClaims{}, err
	}
	return claims, nil
}

// keycloakKey returns the public key with this id. If it is unknown, the keys are downloaded again,
// at most once every keysInterval. Requests with a known key never wait for a download.
func keycloakKey(kid string) (*rsa.PublicKey, error) {
	if key := knownKey(kid); key != nil {
		return key, nil
	}
	fetchMu.Lock()
	defer fetchMu.Unlock()
	// Another request may have downloaded the key while this one waited.
	if key := knownKey(kid); key != nil {
		return key, nil
	}
	if time.Since(lastFetch) >= keysInterval {
		keys, err := fetchKeys()
		lastFetch = time.Now()
		if err != nil {
			log.Printf("download Keycloak's keys: %v", err)
		} else {
			keycloakKeys.Store(&keys)
		}
	}
	if key := knownKey(kid); key != nil {
		return key, nil
	}
	if keycloakKeys.Load() == nil {
		return nil, errNoKeys
	}
	return nil, errUnknownKey
}

func knownKey(kid string) *rsa.PublicKey {
	if keys := keycloakKeys.Load(); keys != nil {
		return (*keys)[kid]
	}
	return nil
}

// fetchKeys downloads the keys that sign tokens. Keycloak lists its encryption key too, which is left out.
func fetchKeys() (map[string]*rsa.PublicKey, error) {
	resp, err := keycloakClient.Get(keycloakKeysURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", keycloakKeysURL, resp.Status)
	}
	var body struct {
		Keys []struct{ Kid, Kty, Use, Alg, N, E string }
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("%s: %w", keycloakKeysURL, err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range body.Keys {
		if k.Kid == "" || k.Kty != "RSA" || k.Use != "sig" || k.Alg != jwt.SigningMethodRS256.Alg() {
			continue
		}
		n, nErr := base64.RawURLEncoding.DecodeString(k.N)
		e, eErr := base64.RawURLEncoding.DecodeString(k.E)
		if err := errors.Join(nErr, eErr); err != nil {
			return nil, fmt.Errorf("key %q: %w", k.Kid, err)
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("%s lists no RS256 signing key", keycloakKeysURL)
	}
	return keys, nil
}
