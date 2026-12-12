package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	ServerPort string
	ServerHost string

	// AnthropicAPIKey enables chat based plan creation. When it is empty the
	// server still starts and the chat endpoint answers 503.
	AnthropicAPIKey string
	// AnthropicModel overrides the model used for chat. Empty means the default.
	AnthropicModel string
	// AIDailyLimit is how many AI requests one user may make per day.
	AIDailyLimit int
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "trip_planner"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "trip_planner"),
		JWTSecret:  getEnv("JWT_SECRET", "change-me"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
		ServerHost: getEnv("SERVER_HOST", "0.0.0.0"),

		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicModel:  os.Getenv("ANTHROPIC_MODEL"),
		AIDailyLimit:    getEnvInt("AI_DAILY_LIMIT", 50),
	}
	if cfg.JWTSecret == "change-me" {
		fmt.Println("WARNING: Using default JWT secret. Set JWT_SECRET in .env")
	}
	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// getEnvInt reads a non-negative integer. An unset, malformed or negative
// value falls back to defaultVal.
func getEnvInt(key string, defaultVal int) int {
	v, err := strconv.Atoi(os.Getenv(key))
	if err != nil || v < 0 {
		return defaultVal
	}
	return v
}
