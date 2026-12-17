package handlers

import (
	"technical-challenge/go-api/models"
	"technical-challenge/go-api/services"

	"github.com/gofiber/fiber/v2"
)

func ProcessMatrix(c *fiber.Ctx) error {
	var request models.MatrixRequest
	if err := c.BodyParser(&request); err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "JSON inválido",
		})
	}

	if err := services.ValidateMatrix(request.Matrix); err != nil{
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	rotated := services.RotateMatrix(request.Matrix)

	q,r,err := services.QRFactorization(rotated)
	if err != nil{
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No se pudo realizar la factorización QR",
		})
	}

	nodeResult, err := services.SendMatricesToNode(q, r)
	if err != nil{
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
        "error": err.Error(),
    })
	}

	return c.JSON(fiber.Map{
		"originalMatrix": request.Matrix,
		"rotatedMatrix": rotated,
		"qMatrix": q,
		"rMatrix": r,
		"statistics": nodeResult.Results,
	})
}