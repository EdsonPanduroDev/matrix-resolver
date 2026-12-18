package handlers

import (
	"testing"

	"technical-challenge/go-api/services"
)

func TestNewAuthHandlerSuccess(t *testing.T) {
	service := &services.AuthService{}
	handler := NewAuthHandler(service)

	if handler == nil || handler.authService != service {
		t.Fatal("se esperaba que el handler se creara con el servicio")
	}
}
