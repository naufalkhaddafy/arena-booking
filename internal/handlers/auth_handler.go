package handlers

import (
	"arena-sports/internal/models"
	"arena-sports/internal/services"
	"arena-sports/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService}
}

// Register
// @Summary Register a new user
// @Description Register a new user to the system.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.UserRegister true "User registration details"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.UserRegister
	if err := c.BodyParser(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Validation error")
	}

	err := h.authService.Register(req)
	if err != nil {
		return utils.ReturnError(c, fiber.StatusInternalServerError, err.Error())
	}

	return utils.ReturnSuccess(c, fiber.StatusCreated, "User registered successfully", nil)
}

// Login
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.UserLogin true "User login credentials"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.UserLogin
	if err := c.BodyParser(&req); err != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if errors := utils.ValidateStruct(req); errors != nil {
		return utils.ReturnError(c, fiber.StatusBadRequest, "Validation error")
	}

	token, err := h.authService.Login(req)
	if err != nil {
		return utils.ReturnError(c, fiber.StatusUnauthorized, err.Error())
	}

	return utils.ReturnSuccess(c, fiber.StatusOK, "Login successful", fiber.Map{
		"token": token,
	})
}
