package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DB struct {
		Host       string
		Port       string
		User       string
		Password   string
		Name       string
		Charset    string
		ParseTime  bool
		Loc        string
	}
	JWT struct {
		Secret        string
		ExpirationHours int
	}
	Server struct {
		Port int
		Env  string
	}
	CORS struct {
		FrontendURL string
	}
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := &Config{}
	
	// Database
	cfg.DB.Host = getEnv("DB_HOST", "localhost")
	cfg.DB.Port = getEnv("DB_PORT", "3306")
	cfg.DB.User = getEnv("DB_USER", "root")
	cfg.DB.Password = getEnv("DB_PASSWORD", "")
	cfg.DB.Name = getEnv("DB_NAME", "lms_portal")
	cfg.DB.Charset = getEnv("DB_CHARSET", "utf8mb4")
	cfg.DB.ParseTime, _ = strconv.ParseBool(getEnv("DB_PARSE_TIME", "True"))
	cfg.DB.Loc = getEnv("DB_LOC", "Local")

	// JWT
	cfg.JWT.Secret = getEnv("JWT_SECRET", "default-secret-change-me")
	cfg.JWT.ExpirationHours, _ = strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "24"))

	// Server
	cfg.Server.Port, _ = strconv.Atoi(getEnv("SERVER_PORT", "8080"))
	cfg.Server.Env = getEnv("SERVER_ENV", "development")

	// CORS
	cfg.CORS.FrontendURL = getEnv("FRONTEND_URL", "http://localhost:5173")

	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}