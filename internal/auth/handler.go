package auth

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/nasriadzlani/medmon-be-svc/config"
	"github.com/nasriadzlani/medmon-be-svc/internal/user"
	"github.com/nasriadzlani/medmon-be-svc/pkg/jwt"
	"github.com/nasriadzlani/medmon-be-svc/pkg/utils"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	AccessToken  string             `json:"access_token"`
	RefreshToken string             `json:"refresh_token"`
	User         *user.UserResponse `json:"user"`
}

type Handler struct {
	userService user.Service
	userRepo    user.Repository
	config      *config.Config
}

func NewHandler(userService user.Service, userRepo user.Repository, cfg *config.Config) *Handler {
	return &Handler{
		userService: userService,
		userRepo:    userRepo,
		config:      cfg,
	}
}

func (h *Handler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Find user by email
	userEntity, err := h.userService.GetUserByEmail(req.Email)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	// Check password
	if !utils.CheckPasswordHash(req.Password, userEntity.PasswordHash) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	// Update last login
	_ = h.userRepo.UpdateLastLogin(userEntity.ID)

	// Parse expiry durations
	accessExpiry, _ := time.ParseDuration(h.config.JWT.AccessExpiry)
	refreshExpiry, _ := time.ParseDuration(h.config.JWT.RefreshExpiry)

	// Generate tokens
	accessToken, err := jwt.GenerateToken(
		userEntity.ID.String(),
		userEntity.Email,
		string(userEntity.Role),
		h.config.JWT.Secret,
		accessExpiry,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate access token",
		})
	}

	refreshToken, err := jwt.GenerateToken(
		userEntity.ID.String(),
		userEntity.Email,
		string(userEntity.Role),
		h.config.JWT.Secret,
		refreshExpiry,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate refresh token",
		})
	}

	userResp, _ := h.userService.GetUserByID(userEntity.ID)

	return c.JSON(fiber.Map{
		"data": LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			User:         userResp,
		},
	})
}

func (h *Handler) Register(c fiber.Ctx) error {
	var req user.CreateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	userResp, err := h.userService.CreateUser(req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": userResp,
	})
}
