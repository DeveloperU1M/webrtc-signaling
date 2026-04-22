package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {

	secret := []byte("7e9d4f2a8b6c1e3d7f5a9c2b4d6e8f1a39f4c2e3a8b7d1f6c4a2e9d8f3b1c6a")

	now := time.Now()

	claims := jwt.MapClaims{
		"sub":  "test-user",
		"role": "host",
		"room": "123e4567-e89b-12d3-a456-426614174000",
		"iss":  "main-backend",
		"iat":  now.Unix(),
		"exp":  now.Add(5 * time.Minute).Unix(),
		"jti":  "test-jti",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(secret)
	if err != nil {
		panic(err)
	}

	fmt.Println(tokenString)
}