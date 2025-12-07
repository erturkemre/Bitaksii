package tests

import (
	"context"

	"bitaksi/driver-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockDriverRepository is a mock implementation of domain.DriverRepository for testing
type MockDriverRepository struct {
	CreateFunc      func(ctx context.Context, driver *domain.Driver) (primitive.ObjectID, error)
	GetByIDFunc     func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error)
	UpdateFunc      func(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error
	ListFunc        func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error)
	FindNearbyFunc  func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error)
	DeleteByIDFunc  func(ctx context.Context, id primitive.ObjectID) error
	CountFunc       func(ctx context.Context) (int64, error)
}

// Create calls the mocked Create function
func (m *MockDriverRepository) Create(ctx context.Context, driver *domain.Driver) (primitive.ObjectID, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, driver)
	}
	return primitive.NewObjectID(), nil
}

// GetByID calls the mocked GetByID function
func (m *MockDriverRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

// Update calls the mocked Update function
func (m *MockDriverRepository) Update(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, driver)
	}
	return nil
}

// List calls the mocked List function
func (m *MockDriverRepository) List(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, page, pageSize)
	}
	return []domain.Driver{}, 0, nil
}

// FindNearby calls the mocked FindNearby function
func (m *MockDriverRepository) FindNearby(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
	if m.FindNearbyFunc != nil {
		return m.FindNearbyFunc(ctx, lat, lon, radius, taxiType)
	}
	return []domain.Driver{}, nil
}

// DeleteByID calls the mocked DeleteByID function
func (m *MockDriverRepository) DeleteByID(ctx context.Context, id primitive.ObjectID) error {
	if m.DeleteByIDFunc != nil {
		return m.DeleteByIDFunc(ctx, id)
	}
	return nil
}

// Count calls the mocked Count function
func (m *MockDriverRepository) Count(ctx context.Context) (int64, error) {
	if m.CountFunc != nil {
		return m.CountFunc(ctx)
	}
	return 0, nil
}

// Helper function to create a sample driver
func NewSampleDriver() *domain.Driver {
	return domain.NewDriver(
		"John",
		"Doe",
		"34ABC1234",
		"sari",
		"Toyota",
		"Corolla",
		41.0431,
		29.0099,
	)
}

// Helper function to create multiple sample drivers
func NewSampleDrivers(count int) []domain.Driver {
	drivers := make([]domain.Driver, count)
	for i := 0; i < count; i++ {
		drivers[i] = *domain.NewDriver(
			"Driver",
			"Test"+string(rune(i)),
			"34ABC"+string(rune(1000+i)),
			"sari",
			"Toyota",
			"Corolla",
			41.0+float64(i)*0.001,
			29.0+float64(i)*0.001,
		)
	}
	return drivers
}
