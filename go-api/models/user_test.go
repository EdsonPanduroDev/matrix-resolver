package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserJSONSuccess(t *testing.T) {
	user := User{
		ID:           1,
		Name:         "Edson",
		Email:        "edson@example.com",
		PasswordHash: "hash-secreto",
	}

	data, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("no se pudo serializar el usuario: %v", err)
	}

	if strings.Contains(string(data), user.PasswordHash) {
		t.Fatal("la contraseña no debe incluirse en el JSON")
	}
}
