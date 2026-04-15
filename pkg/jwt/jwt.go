package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func Generate(userID int, secret string) string {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	str, _ := token.SignedString([]byte(secret))

	return str
}