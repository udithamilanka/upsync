package errors

import "net/http"

// AppError represents an application-level error with HTTP status code
type AppError struct {
	Code    string
	Message string
	Status  int
}

func (e *AppError) Error() string {
	return e.Message
}

// NewAppError creates a new AppError
func NewAppError(code, message string, status int) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
	}
}

// Predefined application errors
var (
	ErrInvalidCredentials = &AppError{
		Code:    "INVALID_CREDENTIALS",
		Message: "Invalid email or password",
		Status:  http.StatusUnauthorized,
	}
	ErrUnauthorized = &AppError{
		Code:    "UNAUTHORIZED",
		Message: "Unauthorized access",
		Status:  http.StatusUnauthorized,
	}
	ErrUserExists = &AppError{
		Code:    "USER_EXISTS",
		Message: "User with this email already exists",
		Status:  http.StatusConflict,
	}
	ErrInvalidToken = &AppError{
		Code:    "INVALID_TOKEN",
		Message: "Invalid or expired token",
		Status:  http.StatusUnauthorized,
	}
	ErrUserNotFound = &AppError{
		Code:    "USER_NOT_FOUND",
		Message: "User not found",
		Status:  http.StatusNotFound,
	}
	ErrInvalidInput = &AppError{
		Code:    "INVALID_INPUT",
		Message: "Invalid input data",
		Status:  http.StatusBadRequest,
	}
	ErrInternalServer = &AppError{
		Code:    "INTERNAL_SERVER_ERROR",
		Message: "Internal server error",
		Status:  http.StatusInternalServerError,
	}
	ErrTokenRevoked = &AppError{
		Code:    "TOKEN_REVOKED",
		Message: "Refresh token has been revoked",
		Status:  http.StatusUnauthorized,
	}
	ErrTokenExpired = &AppError{
		Code:    "TOKEN_EXPIRED",
		Message: "Refresh token has expired",
		Status:  http.StatusUnauthorized,
	}
)
