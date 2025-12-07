package main

import (
	"bitaksi/api-gateway/internal/config"
	"bitaksi/api-gateway/internal/infrastructure/http_client"
	"bitaksi/api-gateway/internal/infrastructure/logger"
	"bitaksi/api-gateway/internal/interfaces/http"
)

func main() {
	// Load config
	cfg := config.Load()
	log := logger.NewLogger()

	log.Info("starting API gateway", "env", cfg.AppEnv)

	// Initialize HTTP client
	httpClient := http_client.NewHTTPClient()

	// Initialize driver proxy handler
	driverProxyHandler := http.NewDriverProxyHandler(httpClient, cfg.DriverServiceURL)

	// Setup router
	router := http.NewRouter(driverProxyHandler)

	// Start server
	log.Info("gateway starting on port", cfg.Port)
	if err := router.Start(":" + cfg.Port); err != nil {
		log.Error("gateway error", err)
	}
}
