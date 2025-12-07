package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort              string
	GinMode                 string
	DatabaseURL             string
	JWTSecret               string
	JWTAccessTokenDuration  time.Duration
	JWTRefreshTokenDuration time.Duration
	BcryptCost              int
}

func Load() *Config {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Parse durations
	accessDuration, err := time.ParseDuration(getEnv("JWT_ACCESS_TOKEN_DURATION", "15m"))
	if err != nil {
		log.Fatal("Invalid JWT_ACCESS_TOKEN_DURATION format")
	}

	refreshDuration, err := time.ParseDuration(getEnv("JWT_REFRESH_TOKEN_DURATION", "168h"))
	if err != nil {
		log.Fatal("Invalid JWT_REFRESH_TOKEN_DURATION format")
	}

	bcryptCost, err := strconv.Atoi(getEnv("BCRYPT_COST", "12"))
	if err != nil {
		log.Fatal("Invalid BCRYPT_COST format")
	}

	return &Config{
		ServerPort:              getEnv("SERVER_PORT", ":8080"),
		GinMode:                 getEnv("GIN_MODE", "debug"),
		DatabaseURL:             getEnv("DATABASE_URL", ""),
		JWTSecret:               getEnv("JWT_SECRET", ""),
		JWTAccessTokenDuration:  accessDuration,
		JWTRefreshTokenDuration: refreshDuration,
		BcryptCost:              bcryptCost,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
