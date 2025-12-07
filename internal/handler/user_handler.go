package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/udithamilanka/upsync/internal/service"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetProfile retrieves the current user's profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		ErrorResponse(c, &errorWithStatus{message: "User ID not found in context", status: http.StatusUnauthorized})
		return
	}

	// Get user by ID
	user, err := h.userService.GetUserByID(c.Request.Context(), userID.(int64))
	if err != nil {
		ErrorResponse(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, user)
}

// errorWithStatus is a helper for errors with custom status codes
type errorWithStatus struct {
	message string
	status  int
}

func (e *errorWithStatus) Error() string {
	return e.message
}
