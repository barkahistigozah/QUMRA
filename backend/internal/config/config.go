package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppEnv            string
	APIPort           string
	DatabaseURL       string
	FrontendOrigin    string
	EnableUnauthAdmin bool
	AuthTokenSecret   string
}

func Load() Config {
	enableUnauthAdmin, _ := strconv.ParseBool(getEnv("ENABLE_UNAUTH_ADMIN", "false"))
	return Config{
		AppEnv:            getEnv("APP_ENV", "development"),
		APIPort:           getEnv("API_PORT", "8080"),
		DatabaseURL:       getEnv("DATABASE_URL", ""),
		FrontendOrigin:    getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		EnableUnauthAdmin: enableUnauthAdmin,
		AuthTokenSecret:   getEnv("AUTH_TOKEN_SECRET", "development-auth-secret-change-me"),
	}
}

func (c Config) Validate() error {
	if c.APIPort == "" {
		return fmt.Errorf("API_PORT is required")
	}
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.AppEnv == "production" && c.FrontendOrigin == "" {
		return fmt.Errorf("FRONTEND_ORIGIN is required in production")
	}
	if c.AppEnv == "production" && c.AuthTokenSecret == "development-auth-secret-change-me" {
		return fmt.Errorf("AUTH_TOKEN_SECRET must be set in production")
	}
	if c.AppEnv == "production" && len(strings.TrimSpace(c.AuthTokenSecret)) < 32 {
		return fmt.Errorf("AUTH_TOKEN_SECRET must be at least 32 characters in production")
	}
	if c.AppEnv == "production" && c.EnableUnauthAdmin {
		return fmt.Errorf("ENABLE_UNAUTH_ADMIN cannot be true in production")
	}
	return nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
