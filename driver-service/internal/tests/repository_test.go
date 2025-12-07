package tests

import (
	"context"
	"testing"

	"bitaksi/driver-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestMockRepository_Create tests mock repository Create function
func TestMockRepository_Create(t *testing.T) {
	mockRepo := &MockDriverRepository{
		CreateFunc: func(ctx context.Context, driver *domain.Driver) (primitive.ObjectID, error) {
			newID := primitive.NewObjectID()
			return newID, nil
		},
	}

	driver := NewSampleDriver()
	id, err := mockRepo.Create(context.Background(), driver)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if id == primitive.NilObjectID {
		t.Fatalf("Expected non-nil ObjectID")
	}
}

// TestMockRepository_GetByID tests mock repository GetByID function
func TestMockRepository_GetByID(t *testing.T) {
	expectedDriver := NewSampleDriver()
	driverID := primitive.NewObjectID()
	expectedDriver.ID = driverID

	mockRepo := &MockDriverRepository{
		GetByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
			if id == driverID {
				return expectedDriver, nil
			}
			return nil, nil
		},
	}

	driver, err := mockRepo.GetByID(context.Background(), driverID)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if driver == nil {
		t.Fatalf("Expected driver, got nil")
	}

	if driver.ID != driverID {
		t.Fatalf("Expected ID %s, got %s", driverID.Hex(), driver.ID.Hex())
	}
}

// TestMockRepository_GetByID_NotFound tests GetByID when driver doesn't exist
func TestMockRepository_GetByID_NotFound(t *testing.T) {
	mockRepo := &MockDriverRepository{
		GetByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
			return nil, nil
		},
	}

	driver, err := mockRepo.GetByID(context.Background(), primitive.NewObjectID())

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if driver != nil {
		t.Fatalf("Expected nil driver")
	}
}

// TestMockRepository_Update tests mock repository Update function
func TestMockRepository_Update(t *testing.T) {
	mockRepo := &MockDriverRepository{
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error {
			return nil
		},
	}

	driver := NewSampleDriver()
	err := mockRepo.Update(context.Background(), primitive.NewObjectID(), driver)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// TestMockRepository_List tests mock repository List function
func TestMockRepository_List(t *testing.T) {
	drivers := NewSampleDrivers(5)

	mockRepo := &MockDriverRepository{
		ListFunc: func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
			return drivers, int64(len(drivers)), nil
		},
	}

	result, total, err := mockRepo.List(context.Background(), 1, 20)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(result) != len(drivers) {
		t.Fatalf("Expected %d drivers, got %d", len(drivers), len(result))
	}

	if total != int64(len(drivers)) {
		t.Fatalf("Expected total %d, got %d", len(drivers), total)
	}
}

// TestMockRepository_List_WithPagination tests List with skip and limit parameters
func TestMockRepository_List_WithPagination(t *testing.T) {
	allDrivers := NewSampleDrivers(10)

	mockRepo := &MockDriverRepository{
		ListFunc: func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
			start := (page - 1) * pageSize
			end := start + pageSize
			if end > int64(len(allDrivers)) {
				end = int64(len(allDrivers))
			}

			if start >= int64(len(allDrivers)) {
				return []domain.Driver{}, int64(len(allDrivers)), nil
			}

			return allDrivers[start:end], int64(len(allDrivers)), nil
		},
	}

	// First page
	result, total, err := mockRepo.List(context.Background(), 1, 5)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(result) != 5 {
		t.Fatalf("Expected 5 drivers on first page, got %d", len(result))
	}

	if total != 10 {
		t.Fatalf("Expected total 10, got %d", total)
	}

	// Second page
	result2, total2, err := mockRepo.List(context.Background(), 2, 5)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(result2) != 5 {
		t.Fatalf("Expected 5 drivers on second page, got %d", len(result2))
	}

	if total2 != 10 {
		t.Fatalf("Expected total 10, got %d", total2)
	}
}

// TestMockRepository_FindNearby tests mock repository FindNearby function
func TestMockRepository_FindNearby(t *testing.T) {
	d1 := domain.NewDriver("D1", "T1", "34A1", "sari", "Toyota", "Corolla", 41.04, 29.00)
	d2 := domain.NewDriver("D2", "T2", "34A2", "sari", "Toyota", "Corolla", 41.05, 29.01)
	drivers := []domain.Driver{*d1, *d2}

	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			return drivers, nil
		},
	}

	result, err := mockRepo.FindNearby(context.Background(), 41.0431, 29.0099, 6.0, "sari")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(result) != len(drivers) {
		t.Fatalf("Expected %d drivers, got %d", len(drivers), len(result))
	}
}

// TestMockRepository_FindNearby_Empty tests FindNearby when no drivers are nearby
func TestMockRepository_FindNearby_Empty(t *testing.T) {
	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			return []domain.Driver{}, nil
		},
	}

	result, err := mockRepo.FindNearby(context.Background(), 41.0431, 29.0099, 6.0, "sari")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Fatalf("Expected 0 drivers, got %d", len(result))
	}
}

// TestMockRepository_Count tests mock repository Count function
func TestMockRepository_Count(t *testing.T) {
	mockRepo := &MockDriverRepository{
		CountFunc: func(ctx context.Context) (int64, error) {
			return 42, nil
		},
	}

	count, err := mockRepo.Count(context.Background())

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if count != 42 {
		t.Fatalf("Expected count 42, got %d", count)
	}
}

// TestMockRepository_DeleteByID tests mock repository DeleteByID function
func TestMockRepository_DeleteByID(t *testing.T) {
	mockRepo := &MockDriverRepository{
		DeleteByIDFunc: func(ctx context.Context, id primitive.ObjectID) error {
			return nil
		},
	}

	err := mockRepo.DeleteByID(context.Background(), primitive.NewObjectID())

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// TestSampleDriver tests the helper function for creating sample drivers
func TestSampleDriver(t *testing.T) {
	driver := NewSampleDriver()

	if driver.FirstName != "John" {
		t.Fatalf("Expected FirstName John, got %s", driver.FirstName)
	}

	if driver.LastName != "Doe" {
		t.Fatalf("Expected LastName Doe, got %s", driver.LastName)
	}

	if driver.Plate != "34ABC1234" {
		t.Fatalf("Expected Plate 34ABC1234, got %s", driver.Plate)
	}

	if driver.TaxiType != "sari" {
		t.Fatalf("Expected TaxiType sari, got %s", driver.TaxiType)
	}

	if driver.Location.Latitude != 41.0431 {
		t.Fatalf("Expected Latitude 41.0431, got %f", driver.Location.Latitude)
	}

	if driver.Location.Longitude != 29.0099 {
		t.Fatalf("Expected Longitude 29.0099, got %f", driver.Location.Longitude)
	}
}

// TestSampleDrivers tests the helper function for creating multiple sample drivers
func TestSampleDrivers(t *testing.T) {
	drivers := NewSampleDrivers(3)

	if len(drivers) != 3 {
		t.Fatalf("Expected 3 drivers, got %d", len(drivers))
	}

	for i, driver := range drivers {
		if driver.FirstName != "Driver" {
			t.Fatalf("Expected FirstName Driver, got %s", driver.FirstName)
		}

		if driver.LastName == "" {
			t.Fatalf("Expected non-empty LastName at index %d", i)
		}

		if driver.Plate == "" {
			t.Fatalf("Expected non-empty Plate at index %d", i)
		}
	}
}
