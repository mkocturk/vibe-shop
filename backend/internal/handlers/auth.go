package handlers

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strconv"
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
