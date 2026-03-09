package main

import (
	"log"
	"os"
	_ "time/tzdata"

	"arena-sports/internal/config"
	"arena-sports/internal/handlers"
	"arena-sports/internal/repository"
	"arena-sports/internal/routes"
	"arena-sports/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"

	_ "arena-sports/docs/swagger"
)

// @title Venue Booking API
// @version 1.0
// @description This is a sample REST API for Venue Booking System.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:3000
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found. Reading purely from environment variables")
	}

	app := fiber.New(fiber.Config{
		// Let Fiber handle basic panic recovery and logger through middlewares instead
	})

	app.Use(logger.New())

	config.ConnectDB()
	config.ConnectRedis()

	userRepo := repository.NewUserRepository(config.DB)
	venueRepo := repository.NewVenueRepository(config.DB)
	courtRepo := repository.NewCourtRepository(config.DB)
	bookingRepo := repository.NewBookingRepository(config.DB)

	authService := services.NewAuthService(userRepo)
	venueService := services.NewVenueService(venueRepo, courtRepo, config.RedisClient)
	bookingService := services.NewBookingService(bookingRepo, courtRepo)

	authHandler := handlers.NewAuthHandler(authService)
	venueHandler := handlers.NewVenueHandler(venueService)
	bookingHandler := handlers.NewBookingHandler(bookingService)

	routes.RegisterRoutes(app, authHandler, venueHandler, bookingHandler)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}
