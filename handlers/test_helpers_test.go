package handlers

import (
	"encoding/json"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

var errNotFound = errors.New("not found")

func decodeJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

func hashPassword(password string) string {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed)
}
