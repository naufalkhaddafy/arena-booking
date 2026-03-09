package handlers

import (
	"arena-sports/internal/models"
	"arena-sports/internal/services"
	"arena-sports/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type VenueHandler struct {
	venueService services.VenueService
}

func NewVenueHandler(venueService services.VenueService) *VenueHandler {
	return &VenueHandler{venueService}
}

// ListVenues
// @Summary List venues
// @Description Get a paginated list of all venues.
// @Tags Venues
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size" default(10)
// @Success 200 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /api/v1/venues [get]
func (h *VenueHandler) ListVenues(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	venues, total, err := h.venueService.ListVenues(page, limit)
	if err != nil {
		return utils.ReturnError(c, fiber.StatusInternalServerError, "Failed to get venues")
	}

	return utils.ReturnSuccess(c, fiber.StatusOK, "Venues retrieved successfully", fiber.Map{
		"venues": venues,
		"total":  total,
	})
}

// GetVenue
// @Summary Get venue details
// @Description Get venue details by id
// @Tags Venues
// @Produce json
// @Param id path int true "Venue ID"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /api/v1/venues/{id} [get]
func (h *VenueHandler) GetVenue(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Invalid venue ID")
	}

	venue, err := h.venueService.GetVenue(uint(id))
	if err != nil {
		return utils.ReturnError(c, fiber.StatusNotFound, "Venue not found")
	}

	return utils.ReturnSuccess(c, fiber.StatusOK, "Venue retrieved successfully", venue)
}

// CreateVenue
// @Summary Create venue (Admin)
// @Description Create a new venue
// @Tags Venues
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.VenueCreate true "Venue info"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /api/v1/venues [post]
func (h *VenueHandler) CreateVenue(c *fiber.Ctx) error {
	var req models.VenueCreate
	if err := c.BodyParser(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Validation error")
	}

	venue, err := h.venueService.CreateVenue(req)
	if err != nil {
		return utils.ReturnError(c, fiber.StatusInternalServerError, "Failed to create venue")
	}

	return utils.ReturnSuccess(c, fiber.StatusCreated, "Venue created successfully", venue)
}

// ListCourts
// @Summary Get courts by venue
// @Description Get a list of courts for a specific venue
// @Tags Venues
// @Produce json
// @Param id path int true "Venue ID"
// @Success 200 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /api/v1/venues/{id}/courts [get]
func (h *VenueHandler) ListCourts(c *fiber.Ctx) error {
	venueID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Invalid venue ID")
	}

	courts, err := h.venueService.ListCourtsByVenue(uint(venueID))
	if err != nil {
		return utils.ReturnError(c, fiber.StatusInternalServerError, "Failed to get courts")
	}

	return utils.ReturnSuccess(c, fiber.StatusOK, "Courts retrieved successfully", courts)
}

// CreateCourt
// @Summary Create court (Admin)
// @Description Create a new court under a venue
// @Tags Venues
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CourtCreate true "Court info"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /api/v1/courts [post]
func (h *VenueHandler) CreateCourt(c *fiber.Ctx) error {
	var req models.CourtCreate
	if err := c.BodyParser(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Validation error")
	}

	court, err := h.venueService.CreateCourt(req)
	if err != nil {
		return utils.ReturnError(c, fiber.StatusInternalServerError, "Failed to create court")
	}

	return utils.ReturnSuccess(c, fiber.StatusCreated, "Court created successfully", court)
}
