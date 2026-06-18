package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all environment-based configuration for the app.
type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	ServerPort string
}

// Load reads the .env file (if present) and populates Config.
// In production you'd set real env vars; .env is just for local dev.
func Load() (*Config, error) {
	// godotenv.Load won't fail if .env doesn't exist — that's fine.
	_ = godotenv.Load()

	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "ainyx"),
		ServerPort: getEnv("SERVER_PORT", "3000"),
	}
	return cfg, nil
}

// DSN builds the PostgreSQL connection string from config fields.
// Example: "host=localhost port=5432 user=postgres password=postgres dbname=ainyx sslmode=disable"
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
