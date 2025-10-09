package auth

import "github.com/alexedwards/argon2id"

func HashPassword(password string) (string, error){
	return argon2id.CreateHash(password, &argon2id.Params{})
}

func ComparePassword(raw string, hashed string) (bool, error){
	return argon2id.ComparePasswordAndHash(raw, hashed)
}