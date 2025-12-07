package domain

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DriverRepository defines the contract for driver data access
type DriverRepository interface {
	Create(ctx context.Context, driver *Driver) (primitive.ObjectID, error)
	Update(ctx context.Context, id primitive.ObjectID, driver *Driver) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*Driver, error)
	List(ctx context.Context, page, pageSize int64) ([]Driver, int64, error)
	FindNearby(ctx context.Context, lat, lon float64, radiusKm float64, taxiType string) ([]Driver, error)
	DeleteByID(ctx context.Context, id primitive.ObjectID) error
}
