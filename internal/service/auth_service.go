package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/udithamilanka/upsync/internal/config"
	"github.com/udithamilanka/upsync/internal/domain"
	"github.com/udithamilanka/upsync/internal/util"
	appErrors "github.com/udithamilanka/upsync/pkg/errors"
)

// AuthService handles authentication-related business logic
type AuthService struct {
	userRepo  domain.UserRepository
	tokenRepo domain.TokenRepository
	config    *config.Config
}

// NewAuthService creates a new AuthService
func NewAuthService(userRepo domain.UserRepository, tokenRepo domain.TokenRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		config:    cfg,
	}
}

// Register creates a new user account
func (s *AuthService) Register(ctx context.Context, email, password string) (*domain.AuthResponse, error) {
	// Hash password
	passwordHash, err := util.HashPassword(password, s.config.BcryptCost)
	if err != nil {
		return nil, appErrors.ErrInternalServer
	}

	// Create user
	user := &domain.User{
		Email:        email,
		PasswordHash: passwordHash,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Generate tokens
	return s.generateAuthResponse(ctx, user)
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.AuthResponse, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, appErrors.ErrInvalidCredentials
	}

	// Verify password
	if !util.CheckPassword(password, user.PasswordHash) {
		return nil, appErrors.ErrInvalidCredentials
	}

	// Generate tokens
	return s.generateAuthResponse(ctx, user)
}

// RefreshToken generates new access and refresh tokens
func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenValue string) (*domain.AuthResponse, error) {
	// Find and validate refresh token
	refreshToken, err := s.tokenRepo.FindByToken(ctx, refreshTokenValue)
	if err != nil {
		return nil, err
	}

	// Get user
	user, err := s.userRepo.FindByID(ctx, refreshToken.UserID)
	if err != nil {
		return nil, appErrors.ErrUserNotFound
	}

	// Revoke old refresh token
	if err := s.tokenRepo.Revoke(ctx, refreshTokenValue); err != nil {
		return nil, err
	}

	// Generate new tokens
	return s.generateAuthResponse(ctx, user)
}

// Logout revokes a refresh token
func (s *AuthService) Logout(ctx context.Context, refreshTokenValue string) error {
	return s.tokenRepo.Revoke(ctx, refreshTokenValue)
}

// generateAuthResponse creates access and refresh tokens for a user
func (s *AuthService) generateAuthResponse(ctx context.Context, user *domain.User) (*domain.AuthResponse, error) {
	// Generate access token
	accessToken, err := util.GenerateAccessToken(
		user.ID,
		user.Email,
		s.config.JWTSecret,
		s.config.JWTAccessTokenDuration,
	)
	if err != nil {
		return nil, appErrors.ErrInternalServer
	}

	// Generate refresh token
	refreshTokenValue := uuid.New().String()
	refreshToken := &domain.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenValue,
		ExpiresAt: time.Now().Add(s.config.JWTRefreshTokenDuration),
	}

	if err := s.tokenRepo.Create(ctx, refreshToken); err != nil {
		return nil, appErrors.ErrInternalServer
	}

	// Clear password hash
	user.PasswordHash = ""

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenValue,
		User:         user,
	}, nil
}
