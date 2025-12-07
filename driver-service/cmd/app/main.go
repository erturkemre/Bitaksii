package main

import (
	"bitaksi/driver-service/internal/application"
	"bitaksi/driver-service/internal/infrastructure/config"
	"bitaksi/driver-service/internal/infrastructure/logger"
	"bitaksi/driver-service/internal/infrastructure/mongo"
	"bitaksi/driver-service/internal/interfaces/http"
)

func main() {
	// Load config
	cfg := config.Load()
	log := logger.NewLogger()

	log.Info("starting driver service", "env", cfg.AppEnv)

	// Connect to MongoDB
	mongoClient, err := mongo.NewMongoClient(cfg.MongoURI)
	if err != nil {
		log.Error("failed to connect to MongoDB", err)
		return
	}
	defer mongoClient.Disconnect(nil)

	log.Info("connected to MongoDB")

	// Get collection
	collection := mongo.GetDriverCollection(mongoClient)

	// Initialize repository
	repository := mongo.NewDriverRepository(collection)

	// Initialize use cases
	createUseCase := application.NewCreateDriverUseCase(repository)
	updateUseCase := application.NewUpdateDriverUseCase(repository)
	listUseCase := application.NewListDriversUseCase(repository)
	nearbyUseCase := application.NewNearbyDriversUseCase(repository)

	// Initialize handler
	handler := http.NewDriverHandler(createUseCase, updateUseCase, listUseCase, nearbyUseCase)

	// Setup router
	router := http.NewRouter(handler)

	// Start server
	log.Info("server starting on port", cfg.Port)
	if err := router.Start(":" + cfg.Port); err != nil {
		log.Error("server error", err)
	}
}
