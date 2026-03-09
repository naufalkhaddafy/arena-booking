package routes

import (
	"arena-sports/internal/handlers"
	"arena-sports/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func RegisterRoutes(app *fiber.App, authHandler *handlers.AuthHandler, venueHandler *handlers.VenueHandler, bookingHandler *handlers.BookingHandler) {
	// Swagger Docs
	app.Get("/swagger/*", swagger.HandlerDefault)

	api := app.Group("/api/v1")

	// Auth Routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)

	// Venues & Courts Public Routes
	venues := api.Group("/venues")
	venues.Get("/", venueHandler.ListVenues)
	venues.Get("/:id", venueHandler.GetVenue)
	venues.Get("/:id/courts", venueHandler.ListCourts)

	// Protected Routes
	api.Use(middleware.Protected())

	// Booking Routes (User)
	bookings := api.Group("/bookings")
	bookings.Post("/", bookingHandler.CreateBooking)
	bookings.Get("/me", bookingHandler.ListMyBookings)

	// Admin Routes (Admin Only)
	api.Use(middleware.AdminOnly())
	
	// Create venue and court
	venues.Post("/", venueHandler.CreateVenue)
	api.Post("/courts", venueHandler.CreateCourt)
}
