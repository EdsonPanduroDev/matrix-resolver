package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(jwtSecret string) fiber.Handler{
	return func(c *fiber.Ctx) error {
		header := strings.Split(c.Get("Authorization"), " ")

		if len(header) != 2 || header[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token de autorización inválido",
			})
		}

		claims := &jwt.RegisteredClaims{}

		token, err := jwt.ParseWithClaims(header[1], claims, func (token *jwt.Token) (interface{}, error)  {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Método de firma inválido")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid || claims.Subject == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token de autorización inválido",
			})
		}

		c.Locals("userID", claims.Subject)

		return c.Next()
	}
}