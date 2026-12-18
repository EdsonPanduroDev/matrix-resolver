package handlers

import (
	"errors"
	"strings"
	"technical-challenge/go-api/models"
	"technical-challenge/go-api/repositories"
	"technical-challenge/go-api/services"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct{
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (handler *AuthHandler) Register(c *fiber.Ctx) error {
	var request struct {
		Name string `json:"name"`
		Email string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&request); err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "JSON inválido",
		})
	}

	user, err := handler.authService.Register(
		models.RegisterRequest{
			Name: request.Name,
			Email: request.Email,
			Password: request.Password,
		},
	)

	if err != nil{
		if errors.Is(err, services.ErrInvalidUserData){
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Los datos de registro son inválidos",
			})
		}

		if errors.Is(err, repositories.ErrEmailExist){
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "El correo ya está registrado",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error interno del servidor",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Usuario registrado exitosamente",
		"user": user,
	})
}

func (handler *AuthHandler) Login(c *fiber.Ctx) error{
	var request models.LoginRequest

	if err := c.BodyParser(&request); err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "JSON inválido",
		})
	}

	if strings.TrimSpace(request.Email) == "" || request.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Correo y contraseña son obligatorios",
		})
	}

	response, err := handler.authService.Login(request)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials){
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Correo o contraseña incorrectos",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":"Error al iniciar sesión",
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func (handler * AuthHandler) Logout(c *fiber.Ctx) error {
	var request models.RefreshTokenRequest

	if err := c.BodyParser(&request); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "JSON inválido",
        })
    }

	err := handler.authService.Logout(request.RefreshToken)
	if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Error al cerrar sesión",
        })
    }

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Sesión cerrada correctamente",
    })
}