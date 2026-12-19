package handlers

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"vibe-shop/internal/store"
)

const tokenLifetime = 24 * time.Hour

var jwtSecret []byte

// SetJWTSecret sets the key that signs tokens. An empty secret is replaced by a random one,
// so tokens stop working when the server restarts.
func SetJWTSecret(secret string) error {
	if secret == "" {
		secret = rand.Text() + rand.Text()
	}
	if len(secret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	jwtSecret = []byte(secret)
	return nil
}

// tokenClaims is what a token says: the user's id (Subject) and name, and when it expires.
type tokenClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// Register adds a new customer.
func Register(w http.ResponseWriter, r *http.Request) {
	username, password, ok := readLogin(w, r)
	if !ok {
		return
	}
	user, err := store.CreateUser(username, password)
	respond(w, http.StatusCreated, user, err)
}

// Login checks the username and password and returns a token.
func Login(w http.ResponseWriter, r *http.Request) {
	username, password, ok := readLogin(w, r)
	if !ok {
		return
	}
	var body struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	user, err := store.CheckLogin(username, password)
	if err == nil {
		body.ExpiresAt = time.Now().UTC().Truncate(time.Second).Add(tokenLifetime)
		body.Token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims{
			Username: user.Username,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   strconv.Itoa(user.ID),
				ExpiresAt: jwt.NewNumericDate(body.ExpiresAt),
			},
		}).SignedString(jwtSecret)
	}
	respond(w, http.StatusOK, body, err)
}

// readLogin reads a username and password from the body. It writes a 400 response and returns false when it is not JSON.
func readLogin(w http.ResponseWriter, r *http.Request) (username, password string, ok bool) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	ok = readJSON(w, r, &body)
	return body.Username, body.Password, ok
}

// WithAdmin lets only an admin through to next, which gets the user: 401 without a valid token, 403 for a customer.
func WithAdmin(next func(http.ResponseWriter, *http.Request, store.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := readUser(w, r)
		if !ok {
			return
		}
		if !user.IsAdmin {
			http.Error(w, "only an admin can do this", http.StatusForbidden)
			return
		}
		next(w, r, user)
	}
}

// readUser returns the user the token belongs to. It writes the error response and returns false when there is none.
// The user is read from the database, so a token from before a reset does not open someone else's account.
func readUser(w http.ResponseWriter, r *http.Request) (store.User, bool) {
	var user store.User
	var found bool
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	var claims tokenClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return jwtSecret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if id, idErr := strconv.Atoi(claims.Subject); err == nil && idErr == nil && strings.EqualFold(scheme, "Bearer") {
		user, found, err = store.FindUser(id, claims.Username)
		if err != nil {
			respond(w, 0, nil, err)
			return store.User{}, false
		}
	}
	if !found {
		http.Error(w, "log in first: the token is missing, invalid or expired", http.StatusUnauthorized)
		return store.User{}, false
	}
	return user, true
}
