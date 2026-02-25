package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TestAuth struct{}

const secret = "this is a really big secret"

var testClaim = jwt.MapClaims{
	"aud": "test-aud",
	"iss": "test-aud",
	"sub": int64(1),
	"exp": time.Now().Add(time.Hour).Unix(),
}

func (a *TestAuth) GenerateToken(claims jwt.Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, testClaim)

	tokenString, _ := token.SignedString([]byte(secret))
	return tokenString, nil
}

func (a *TestAuth) ValidateToken(token string) (*jwt.Token, error) {
	return jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
}
