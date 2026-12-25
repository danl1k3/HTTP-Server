package auth

import (
	"fmt"
	"github.com/alexedwards/argon2id"
	"net/http"
	"errors"
	"strings"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", fmt.Errorf("Error hashing password: %s", err)
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("Error comparing pswd and hash: %s", err)
	}
	return match, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	tokenString := headers.Get("Authorization")
	if tokenString == "" {
		return "", errors.New("No auth token")
	}
	token, ok := strings.CutPrefix(tokenString, "Bearer ")
	if !ok {
		return "", errors.New("No token after bearer in header")
	}
	return token, nil
}
