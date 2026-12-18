package main

import (
	"log"
	"os"

	"technical-challenge/go-api/config"
	"technical-challenge/go-api/handlers"
	"technical-challenge/go-api/middleware"
	"technical-challenge/go-api/repositories"
	"technical-challenge/go-api/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main(){
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
        log.Fatal("JWT_SECRET no está configurado")
    }

	database,err := config.ConnectToDatabase()
	if err != nil{
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer database.Close()

	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:5173"
	}

	// #region Initialization of class
	userRepository := repositories.NewUserRepository(database)
	refreshTokenRepository := repositories.NewRefreshTokenRepository(database)
	matrixHistoryRepository := repositories.NewMatrixHistoryRepository(database)

	authService := services.NewAuthService(userRepository, refreshTokenRepository, jwtSecret)

	authHandler := handlers.NewAuthHandler(authService)
	matrixHandler := handlers.NewMatrixHandler(matrixHistoryRepository) 
	// #endregion

	app := fiber.New()
	app.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, OPTIONS",
	}))
	
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "API Go",
		})
	})
	app.Post("/auth/register", authHandler.Register)
	app.Post("/auth/login", authHandler.Login)
	app.Post("/auth/logout", authHandler.Logout)
	app.Post("/process-matrix", 
			middleware.AuthMiddleware(jwtSecret),
			matrixHandler.ProcessMatrix)
	log.Fatal(app.Listen(":3000"))
}