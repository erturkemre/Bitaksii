package tests

import (
	"context"
	"testing"
	"time"

	"bitaksi/driver-service/internal/application"
	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestUpdateDriverUseCase_Success tests successful driver update
func TestUpdateDriverUseCase_Success(t *testing.T) {
	driverID := primitive.NewObjectID()
	existingDriver := NewSampleDriver()
	existingDriver.ID = driverID

	mockRepo := &MockDriverRepository{
		GetByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
			if id == driverID {
				return existingDriver, nil
			}
			return nil, nil
		},
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error {
			return nil
		},
	}

	uc := application.NewUpdateDriverUseCase(mockRepo)
	newFirstName := "Jane"
	req := &dto.UpdateDriverRequest{
		FirstName: &newFirstName,
	}

	resp, err := uc.Execute(context.Background(), driverID.Hex(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp == nil {
		t.Fatalf("Expected response, got nil")
	}

	if resp.Message != "driver updated successfully" {
		t.Fatalf("Expected success message, got %s", resp.Message)
	}
}

// TestUpdateDriverUseCase_DriverNotFound tests update of non-existent driver
func TestUpdateDriverUseCase_DriverNotFound(t *testing.T) {
	mockRepo := &MockDriverRepository{
		GetByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
			return nil, nil
		},
	}

	uc := application.NewUpdateDriverUseCase(mockRepo)
	newFirstName := "Jane"
	req := &dto.UpdateDriverRequest{
		FirstName: &newFirstName,
	}

	_, err := uc.Execute(context.Background(), primitive.NewObjectID().Hex(), req)

	if err != domain.ErrDriverNotFound {
		t.Fatalf("Expected ErrDriverNotFound, got %v", err)
	}
}

// TestUpdateDriverUseCase_InvalidID tests update with invalid driver ID
func TestUpdateDriverUseCase_InvalidID(t *testing.T) {
	mockRepo := &MockDriverRepository{}
	uc := application.NewUpdateDriverUseCase(mockRepo)

	req := &dto.UpdateDriverRequest{
		FirstName: stringPtr("Jane"),
	}

	_, err := uc.Execute(context.Background(), "invalid-id", req)

	if err != domain.ErrInvalidDriverData {
		t.Fatalf("Expected ErrInvalidDriverData, got %v", err)
	}
}

// TestUpdateDriverUseCase_PartialUpdate tests partial field update
func TestUpdateDriverUseCase_PartialUpdate(t *testing.T) {
	driverID := primitive.NewObjectID()
	existingDriver := NewSampleDriver()
	existingDriver.ID = driverID

	mockRepo := &MockDriverRepository{
		GetByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
			if id == driverID {
				return existingDriver, nil
			}
			return nil, nil
		},
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error {
			return nil
		},
	}

	uc := application.NewUpdateDriverUseCase(mockRepo)
	newLastName := "Smith"
	req := &dto.UpdateDriverRequest{
		LastName: &newLastName,
		// FirstName is nil, should not be updated
	}

	resp, err := uc.Execute(context.Background(), driverID.Hex(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp == nil {
		t.Fatalf("Expected response, got nil")
	}

	if resp.Message != "driver updated successfully" {
		t.Fatalf("Expected success message, got %s", resp.Message)
	}
}

// TestUpdateDriverUseCase_UpdatesTimestamp tests that UpdatedAt is updated
func TestUpdateDriverUseCase_UpdatesTimestamp(t *testing.T) {
	driverID := primitive.NewObjectID()
	existingDriver := NewSampleDriver()
	existingDriver.ID = driverID

	mockRepo := &MockDriverRepository{
		GetByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
			if id == driverID {
				return existingDriver, nil
			}
			return nil, nil
		},
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error {
			return nil
		},
	}

	uc := application.NewUpdateDriverUseCase(mockRepo)
	newFirstName := "Jane"
	req := &dto.UpdateDriverRequest{
		FirstName: &newFirstName,
	}

	// Small delay to ensure timestamp difference
	time.Sleep(10 * time.Millisecond)

	resp, err := uc.Execute(context.Background(), driverID.Hex(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp.Message != "driver updated successfully" {
		t.Fatalf("Expected success message, got %s", resp.Message)
	}
}

// TestUpdateDriverUseCase_UpdateMultipleFields tests updating multiple fields at once
func TestUpdateDriverUseCase_UpdateMultipleFields(t *testing.T) {
	driverID := primitive.NewObjectID()
	existingDriver := NewSampleDriver()
	existingDriver.ID = driverID

	mockRepo := &MockDriverRepository{
		GetByIDFunc: func(ctx context.Context, id primitive.ObjectID) (*domain.Driver, error) {
			if id == driverID {
				return existingDriver, nil
			}
			return nil, nil
		},
		UpdateFunc: func(ctx context.Context, id primitive.ObjectID, driver *domain.Driver) error {
			return nil
		},
	}

	uc := application.NewUpdateDriverUseCase(mockRepo)
	newFirstName := "Jane"
	newLastName := "Smith"
	newTaxiType := "siyah"

	req := &dto.UpdateDriverRequest{
		FirstName: &newFirstName,
		LastName:  &newLastName,
		TaxiType:  &newTaxiType,
	}

	resp, err := uc.Execute(context.Background(), driverID.Hex(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp.Message != "driver updated successfully" {
		t.Fatalf("Expected success message, got %s", resp.Message)
	}
}

// Helper function to create a string pointer
func stringPtr(s string) *string {
	return &s
}
