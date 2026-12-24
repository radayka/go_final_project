package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const tokenLifetime = 8 * time.Hour

type AuthClaims struct {
	PasswordHash string `json:"password_hash"`
	jwt.RegisteredClaims
}

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func signingKey(password string) []byte {
	hash := sha256.Sum256([]byte("scheduler-jwt:" + password))
	return hash[:]
}

func generateToken(password string) (string, error) {
	now := time.Now()

	claims := AuthClaims{
		PasswordHash: hashPassword(password),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(signingKey(password))
}

func validateToken(tokenString string, password string) bool {
	claims := &AuthClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf(
					"недопустимый алгоритм подписи",
				)
			}

			return signingKey(password), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)

	if err != nil || token == nil || !token.Valid {
		return false
	}

	return hmac.Equal(
		[]byte(claims.PasswordHash),
		[]byte(hashPassword(password)),
	)
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		password := os.Getenv("TODO_PASSWORD")

		if password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")

		if err != nil ||
			!validateToken(cookie.Value, password) {

			writeError(
				w,
				"Требуется аутентификация",
				http.StatusUnauthorized,
			)
			return
		}

		next(w, r)
	}
}
