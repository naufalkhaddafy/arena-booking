package handlers

import (
	"arena-sports/internal/models"
	"arena-sports/internal/services"
	"arena-sports/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type BookingHandler struct {
	bookingService services.BookingService
}

func NewBookingHandler(bookingService services.BookingService) *BookingHandler {
	return &BookingHandler{bookingService}
}

// CreateBooking
// @Summary Create a booking
// @Description Book a court
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.BookingCreate true "Booking info"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /api/v1/bookings [post]
func (h *BookingHandler) CreateBooking(c *fiber.Ctx) error {
	var req models.BookingCreate
	if err := c.BodyParser(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Validation error")
	}

	userID := c.Locals("user_id").(float64) // JWT claims parse numbers as float64

	booking, err := h.bookingService.CreateBooking(uint(userID), req)
	if err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, err.Error())
	}

	return utils.ReturnSuccess(c, fiber.StatusCreated, "Booking created successfully", booking)
}

// ListMyBookings
// @Summary List user bookings
// @Description List all bookings for the authenticated user
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /api/v1/bookings/me [get]
func (h *BookingHandler) ListMyBookings(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)

	bookings, err := h.bookingService.ListUserBookings(uint(userID))
	if err != nil {
		return utils.ReturnError(c, fiber.StatusInternalServerError, "Failed to retrieve bookings")
	}

	return utils.ReturnSuccess(c, fiber.StatusOK, "Bookings retrieved successfully", bookings)
}
