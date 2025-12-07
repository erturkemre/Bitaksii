package tests

import (
	"context"
	"testing"

	"bitaksi/driver-service/internal/application"
	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestCreateDriverUseCase_Success tests successful driver creation
func TestCreateDriverUseCase_Success(t *testing.T) {
	mockRepo := &MockDriverRepository{
		CreateFunc: func(ctx context.Context, driver *domain.Driver) (primitive.ObjectID, error) {
			return primitive.NewObjectID(), nil
		},
	}

	uc := application.NewCreateDriverUseCase(mockRepo)
	req := &dto.CreateDriverRequest{
		FirstName: "John",
		LastName:  "Doe",
		Plate:     "34ABC1234",
		TaxiType:  "sari",
		CarBrand:  "Toyota",
		CarModel:  "Corolla",
		Lat:       41.0431,
		Lon:       29.0099,
	}

	resp, err := uc.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp == nil {
		t.Fatalf("Expected response, got nil")
	}

	if resp.ID == "" {
		t.Fatalf("Expected non-empty ID")
	}
}

// TestCreateDriverUseCase_MissingFirstName tests validation for missing first name
func TestCreateDriverUseCase_MissingFirstName(t *testing.T) {
	mockRepo := &MockDriverRepository{}
	uc := application.NewCreateDriverUseCase(mockRepo)

	req := &dto.CreateDriverRequest{
		FirstName: "",
		LastName:  "Doe",
		Plate:     "34ABC1234",
		Lat:       41.0431,
		Lon:       29.0099,
	}

	resp, err := uc.Execute(context.Background(), req)

	if err == nil {
		t.Fatalf("Expected error for missing first name, got nil")
	}

	if resp != nil {
		t.Fatalf("Expected nil response, got %v", resp)
	}

	if err != domain.ErrInvalidDriverData {
		t.Fatalf("Expected ErrInvalidDriverData, got %v", err)
	}
}

// TestCreateDriverUseCase_InvalidCoordinates tests validation for invalid coordinates
func TestCreateDriverUseCase_InvalidCoordinates(t *testing.T) {
	mockRepo := &MockDriverRepository{}
	uc := application.NewCreateDriverUseCase(mockRepo)

	tests := []struct {
		name string
		lat  float64
		lon  float64
	}{
		{"Lat too high", 91, 29},
		{"Lat too low", -91, 29},
		{"Lon too high", 41, 181},
		{"Lon too low", 41, -181},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &dto.CreateDriverRequest{
				FirstName: "John",
				LastName:  "Doe",
				Plate:     "34ABC1234",
				Lat:       tc.lat,
				Lon:       tc.lon,
			}

			_, err := uc.Execute(context.Background(), req)

			if err != domain.ErrInvalidCoordinates {
				t.Fatalf("Expected ErrInvalidCoordinates, got %v", err)
			}
		})
	}
}

// TestCreateDriverUseCase_MissingPlate tests validation for missing plate
func TestCreateDriverUseCase_MissingPlate(t *testing.T) {
	mockRepo := &MockDriverRepository{}
	uc := application.NewCreateDriverUseCase(mockRepo)

	req := &dto.CreateDriverRequest{
		FirstName: "John",
		LastName:  "Doe",
		Plate:     "",
		Lat:       41.0431,
		Lon:       29.0099,
	}

	_, err := uc.Execute(context.Background(), req)

	if err != domain.ErrInvalidDriverData {
		t.Fatalf("Expected ErrInvalidDriverData, got %v", err)
	}
}

// TestCreateDriverUseCase_ValidCoordinates tests acceptance of valid coordinates
func TestCreateDriverUseCase_ValidCoordinates(t *testing.T) {
	mockRepo := &MockDriverRepository{
		CreateFunc: func(ctx context.Context, driver *domain.Driver) (primitive.ObjectID, error) {
			return primitive.NewObjectID(), nil
		},
	}

	uc := application.NewCreateDriverUseCase(mockRepo)

	tests := []struct {
		name string
		lat  float64
		lon  float64
	}{
		{"Min valid lat", -90, 0},
		{"Max valid lat", 90, 0},
		{"Min valid lon", 0, -180},
		{"Max valid lon", 0, 180},
		{"Istanbul", 41.0431, 29.0099},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &dto.CreateDriverRequest{
				FirstName: "John",
				LastName:  "Doe",
				Plate:     "34ABC1234",
				Lat:       tc.lat,
				Lon:       tc.lon,
			}

			resp, err := uc.Execute(context.Background(), req)

			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if resp == nil {
				t.Fatalf("Expected response")
			}
		})
	}
}
