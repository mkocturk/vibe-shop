package handlers

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"vibe-shop/internal/store"
)

// userHandler is a handler that gets the user who sent the request.
type userHandler func(w http.ResponseWriter, r *http.Request, user store.User)

// WithUser lets only requests with a valid Keycloak token through to next. Others get 401,
// or 503 while the token cannot be checked.
func WithUser(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if user, ok := readUser(w, r); ok {
			next(w, r, user)
		}
	}
}

// WithAdmin lets only an admin through to next. Customers get 403, and requests without a valid token 401.
func WithAdmin(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if user, ok := readAdmin(w, r); ok {
			next(w, r, user)
		}
	}
}

// readAdmin is readUser for requests that only an admin may send.
func readAdmin(w http.ResponseWriter, r *http.Request) (store.User, bool) {
	user, ok := readUser(w, r)
	if ok && !user.IsAdmin {
		http.Error(w, "only an admin can do this", http.StatusForbidden)
		return store.User{}, false
	}
	return user, ok
}

// readOptionalUser is readUser for requests that anyone may send. Without an Authorization header,
// it returns ok and no user. With one, whatever it holds, the token must be valid.
func readOptionalUser(w http.ResponseWriter, r *http.Request) (user store.User, ok bool) {
	if _, sent := r.Header["Authorization"]; !sent {
		return store.User{}, true
	}
	return readUser(w, r)
}

// readUser returns the user the token belongs to. It writes the error response and returns false when there is none.
func readUser(w http.ResponseWriter, r *http.Request) (store.User, bool) {
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		token = ""
	}
	claims, err := parseKeycloakToken(token)
	if errors.Is(err, errNoKeys) {
		http.Error(w, "logins cannot be checked right now, try again in a few seconds", http.StatusServiceUnavailable)
		return store.User{}, false
	}
	if err != nil {
		http.Error(w, "log in first: the token is missing, invalid or expired", http.StatusUnauthorized)
		return store.User{}, false
	}
	user, err := store.UserByKeycloakID(claims.Subject, claims.Username)
	if err != nil {
		respond(w, 0, nil, err)
		return store.User{}, false
	}
	user.IsAdmin = slices.Contains(claims.RealmAccess.Roles, "admin")
	return user, true
}
