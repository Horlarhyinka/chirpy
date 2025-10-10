package util

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
)

func HashPassword(password string) (string, error){
	params := &argon2id.Params{
		Memory:      64 * 1024, // 64 MB
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
	return argon2id.CreateHash(password, params)
}

func ComparePassword(raw string, hashed string) (bool, error){
	return argon2id.ComparePasswordAndHash(raw, hashed)
}



// CreateJWT generates a signed JWT token with a user ID and expiration.
func CreateJWT(userID string, exp int) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	var expTime time.Time
	if exp == 0{
		expTime = time.Now().Add(24 * time.Hour)
	}else{
		expTime = time.Now().Add(time.Second * time.Duration(exp))
	}
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(expTime),
		Issuer: "chirpy",
		IssuedAt: jwt.NewNumericDate(time.Now()),
		Subject: userID,
	}
	// Create a new token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Sign it with your secret key
	signedToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func VerifyJWT(tokenString string) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return "", err
	}
	if !token.Valid {
		return "", errors.New("invalid token")
	}
	return claims.Subject, nil
}

func GetBearerToken(h http.Header) (string, error){
	key, err := GetApiKey(h, "Bearer")
	return key, err
}

func GenerateRefreshToken() (string, error){
	randBytes := make([]byte, 32)
	_, err := rand.Read(randBytes); if err != nil {
		return "", err
	}
	encoded := hex.EncodeToString(randBytes)
	return encoded, nil
}


func GetApiKey(h http.Header, sub string) (string, error) {
	authHeader := h.Get("Authorization")
	if authHeader == ""{
		return "", errors.New("auth token not found")
	}
	splitted := strings.Fields(authHeader)
	if len(splitted) < 2 {
		return "", errors.New("invalid auth token")
	}
	if splitted[0] != sub {
		return "", fmt.Errorf("%s token not provided", sub)
	}
	return splitted[1], nil
}