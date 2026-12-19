package store

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	ErrBadUsername   = errors.New("username must be 3 to 30 characters: a-z, 0-9, - and _")
	ErrBadPassword   = errors.New("password must be 8 to 72 characters")
	ErrUsernameTaken = errors.New("username is taken")
	ErrWrongLogin    = errors.New("wrong username or password")
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_-]{3,30}$`)

// User is one row of the users table. The password itself is never stored.
type User struct {
	ID           int    `json:"id" gorm:"primaryKey"`
	Username     string `json:"username" gorm:"not null;unique"`
	PasswordHash string `json:"-" gorm:"not null"`
	IsAdmin      bool   `json:"-" gorm:"not null"`
}

// CreateUser adds a customer. It returns ErrBadUsername, ErrBadPassword or ErrUsernameTaken when it cannot.
func CreateUser(username, password string) (User, error) {
	return createUser(username, password, false)
}

// EnsureAdmin adds an admin if there is none yet. An admin that exists is left as it is.
func EnsureAdmin(username, password string) error {
	var count int64
	if err := db.Model(&User{}).Where("is_admin").Count(&count).Error; err != nil || count > 0 {
		return err
	}
	_, err := createUser(username, password, true)
	return err
}

func createUser(username, password string, isAdmin bool) (User, error) {
	user := User{Username: strings.ToLower(username), IsAdmin: isAdmin}
	if !usernamePattern.MatchString(user.Username) {
		return User{}, ErrBadUsername
	}
	if n := utf8.RuneCountInString(password); n < 8 || n > 72 {
		return User{}, ErrBadPassword
	}
	var err error
	if user.PasswordHash, err = hashPassword(password); err != nil {
		return User{}, err
	}
	// Of two requests for the same name at the same time, the database lets only one in.
	result := db.Raw(`
		INSERT INTO users (username, password_hash, is_admin) VALUES (?, ?, ?)
		ON CONFLICT (username) DO NOTHING RETURNING id`,
		user.Username, user.PasswordHash, user.IsAdmin).Scan(&user.ID)
	if result.Error != nil {
		return User{}, result.Error
	}
	if result.RowsAffected == 0 {
		return User{}, ErrUsernameTaken
	}
	return user, nil
}

// FindUser returns the user with this id and username, or false if there is none.
func FindUser(id int, username string) (User, bool, error) {
	var user User
	result := db.Where("id = ? AND username = ?", id, username).Limit(1).Find(&user)
	return user, result.RowsAffected == 1, result.Error
}

// CheckLogin returns the user with this username and password, or ErrWrongLogin.
func CheckLogin(username, password string) (User, error) {
	var user User
	username = strings.ToLower(username)
	if usernamePattern.MatchString(username) { // anything else cannot be a user, and PostgreSQL refuses \u0000
		if err := db.Where("username = ?", username).Limit(1).Find(&user).Error; err != nil {
			return User{}, err
		}
	}
	// An unknown user costs the same work, so the response time does not tell who is registered.
	hash := user.PasswordHash
	if hash == "" {
		hash = unknownUserHash
	}
	ok, err := passwordMatches(hash, password)
	if err != nil {
		return User{}, err
	}
	if !ok || user.ID == 0 {
		return User{}, ErrWrongLogin
	}
	return user, nil
}

const (
	hashRounds = 600_000
	hashFormat = "pbkdf2-sha256$%d$%s$%s" // rounds, salt, key
)

// unknownUserHash has the shape of a real hash but belongs to nobody.
var unknownUserHash = fmt.Sprintf(hashFormat, hashRounds, encode(make([]byte, 16)), encode(make([]byte, 32)))

func encode(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt) // never fails, see crypto/rand
	key, err := pbkdf2.Key(sha256.New, password, salt, hashRounds, 32)
	return fmt.Sprintf(hashFormat, hashRounds, encode(salt), encode(key)), err
}

// passwordMatches uses the rounds and salt stored in the hash, so old hashes keep working if hashRounds changes.
func passwordMatches(hash, password string) (bool, error) {
	var rounds int
	var saltText, keyText string
	// Sscanf reads a %s up to a space.
	if _, err := fmt.Sscanf(strings.ReplaceAll(hash, "$", " "), "pbkdf2-sha256 %d %s %s", &rounds, &saltText, &keyText); err != nil {
		return false, errors.New("unreadable password hash in the database")
	}
	salt, err := base64.RawStdEncoding.DecodeString(saltText)
	if err != nil {
		return false, errors.New("unreadable password hash in the database")
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, rounds, 32)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare([]byte(encode(key)), []byte(keyText)) == 1, nil
}
