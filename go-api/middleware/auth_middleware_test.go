package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddlewareSuccess(t *testing.T) {
	const secret = "test-secret"

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "42",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	})
	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("no se pudo firmar el token: %v", err)
	}

	app := fiber.New()
	app.Use(AuthMiddleware(secret))
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString(c.Locals("userID").(string))
	})

	request := httptest.NewRequest("GET", "/", nil)
	request.Header.Set("Authorization", "Bearer "+signedToken)

	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("no se pudo ejecutar la solicitud: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != fiber.StatusOK {
		t.Fatalf("se esperaba 200, se obtuvo %d", response.StatusCode)
	}
}
