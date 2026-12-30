package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("ks0pl15cmiq452csml92acmaklaASDPW3y3mc")

func GenerateJwt(userId int64, email string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    userId,
		"email": email,
		"exp":   time.Now().Add(2 * time.Hour).Unix(),
	})
	return token.SignedString(secretKey)
}

func VerfyJwt(token string) (int64, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		_, ok := t.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("Unexpected method signature.")
		}
		return secretKey, nil
	})
	if err != nil {
		return 0, errors.New("Unable to parse token!")
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("Invalid claims.")
	}
	rawId, ok := claims["id"].(float64)

	if !ok {
		return 0, errors.New("Invalid or missing claim.")
	}

	return int64(rawId), nil
}
