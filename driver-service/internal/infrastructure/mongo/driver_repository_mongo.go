package mongo

import (
	"context"
	"fmt"

	"bitaksi/driver-service/internal/domain"
	"bitaksi/driver-service/internal/infrastructure/util"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type DriverRepositoryMongo struct {
	collection *mongo.Collection
}

func NewDriverRepository(collection *mongo.Collection) domain.DriverRepository {
	return &DriverRepositoryMongo{
		collection: collection,
	}
}

func (r *DriverRepositoryMongo) Create(ctx context.Context, driver *domain.Driver) (primitive.ObjectID, error) {
	result, err := r.collection.InsertOne(ctx, driver)
	if err != nil {
		return primitive.NilObjectID, fmt.Errorf("failed to insert driver: %w", err)
	}

	id := result.InsertedID.(primitive.ObjectID)
	return id, nil
}

func (r *DriverRepositoryMongo) Update(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"firstName": driver.FirstName,
			"lastName":  driver.LastName,
			"plate":     driver.Plate,
			"taxiType":  driver.TaxiType,
			"carBrand":  driver.CarBrand,
			"carModel":  driver.CarModel,
			"location":  driver.Location,
			"updatedAt": driver.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update driver: %w", err)
	}

	if result.MatchedCount == 0 {
		return domain.ErrDriverNotFound
	}

	return nil
}

func (r *DriverRepositoryMongo) GetByID(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
	filter := bson.M{"_id": id}
	var driver domain.Driver

	err := r.collection.FindOne(ctx, filter).Decode(&driver)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, domain.ErrDriverNotFound
		}
		return nil, fmt.Errorf("failed to fetch driver: %w", err)
	}

	return &driver, nil
}

func (r *DriverRepositoryMongo) List(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
	// Count total
	total, err := r.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count drivers: %w", err)
	}

	// Find with pagination
	opts := options.Find().
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize)

	cursor, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find drivers: %w", err)
	}
	defer cursor.Close(ctx)

	var drivers []domain.Driver
	err = cursor.All(ctx, &drivers)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to decode drivers: %w", err)
	}

	return drivers, total, nil
}

func (r *DriverRepositoryMongo) FindNearby(ctx context.Context, lat, lon float64, radiusKm float64, taxiType string) ([]domain.Driver, error) {
	// Create a filter for taxiType and then calculate distance in memory
	filter := bson.M{"taxiType": taxiType}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find drivers: %w", err)
	}
	defer cursor.Close(ctx)

	var allDrivers []domain.Driver
	err = cursor.All(ctx, &allDrivers)
	if err != nil {
		return nil, fmt.Errorf("failed to decode drivers: %w", err)
	}

	// Filter by distance and sort
	var nearbyDrivers []domain.Driver
	for _, driver := range allDrivers {
		distance := util.CalculateHaversineDistance(lat, lon, driver.Location.Latitude, driver.Location.Longitude)
		if distance <= radiusKm {
			nearbyDrivers = append(nearbyDrivers, driver)
		}
	}

	// Sort by distance (already sorted in memory - can be optimized)
	// For now, using simple bubble sort for nearby drivers
	for i := 0; i < len(nearbyDrivers); i++ {
		for j := i + 1; j < len(nearbyDrivers); j++ {
			dist1 := util.CalculateHaversineDistance(lat, lon, nearbyDrivers[i].Location.Latitude, nearbyDrivers[i].Location.Longitude)
			dist2 := util.CalculateHaversineDistance(lat, lon, nearbyDrivers[j].Location.Latitude, nearbyDrivers[j].Location.Longitude)
			if dist1 > dist2 {
				nearbyDrivers[i], nearbyDrivers[j] = nearbyDrivers[j], nearbyDrivers[i]
			}
		}
	}

	return nearbyDrivers, nil
}

func (r *DriverRepositoryMongo) DeleteByID(ctx context.Context, id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	result, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete driver: %w", err)
	}

	if result.DeletedCount == 0 {
		return domain.ErrDriverNotFound
	}

	return nil
}
