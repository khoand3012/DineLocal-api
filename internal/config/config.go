package config

import "os"

// Config holds application configuration
type Config struct {
	APIAddr string
}

// Load returns a new Config with values from environment or defaults
func Load() *Config {
	return &Config{
		APIAddr: getEnv("API_ADDR", ":8080"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
