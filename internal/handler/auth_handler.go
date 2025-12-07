package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/udithamilanka/upsync/internal/service"
	appErrors "github.com/udithamilanka/upsync/pkg/errors"
)

var validate = validator.New()

// AuthHandler handles authentication-related HTTP requests
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RegisterRequest represents the registration request payload
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// RefreshTokenRequest represents the refresh token request payload
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Register user
	authResponse, err := h.authService.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, http.StatusCreated, authResponse)
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Login user
	authResponse, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, authResponse)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Refresh token
	authResponse, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, authResponse)
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Validate request
	if err := validate.Struct(req); err != nil {
		ErrorResponse(c, appErrors.ErrInvalidInput)
		return
	}

	// Logout user
	if err := h.authService.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		ErrorResponse(c, err)
		return
	}

	MessageResponse(c, http.StatusOK, "Logged out successfully")
}
