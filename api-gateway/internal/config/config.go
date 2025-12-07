package config

import (
	"os"
)

type Config struct {
	Port              string
	AppEnv            string
	DriverServiceURL  string
}

func Load() *Config {
	return &Config{
		Port:              getEnv("PORT", "3000"),
		AppEnv:            getEnv("APP_ENV", "development"),
		DriverServiceURL:  getEnv("DRIVER_SERVICE_URL", "http://localhost:3001"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
