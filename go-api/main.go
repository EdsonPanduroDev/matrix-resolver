package main

import (
	"log"

	"technical-challenge/go-api/handlers"

	"github.com/gofiber/fiber/v2"
)

func main(){
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "API Go",
		})
	})
	app.Post("/process-matrix", handlers.ProcessMatrix)
	log.Fatal(app.Listen(":3000"))
}