package tests

import (
	"context"
	"testing"

	"bitaksi/driver-service/internal/application"
	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"
)

// TestNearbyDriversUseCase_Success tests finding nearby drivers
func TestNearbyDriversUseCase_Success(t *testing.T) {
	// Drivers clustered around Istanbul
	d1 := domain.NewDriver("Driver1", "Test1", "34A1", "sari", "Toyota", "Corolla", 41.0431, 29.0099)
	d2 := domain.NewDriver("Driver2", "Test2", "34A2", "sari", "Toyota", "Corolla", 41.0435, 29.0105)
	nearbyDrivers := []domain.Driver{*d1, *d2}

	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			return nearbyDrivers, nil
		},
	}

	uc := application.NewNearbyDriversUseCase(mockRepo)
	req := &dto.NearbyDriversRequest{
		Lat:      41.0431,
		Lon:      29.0099,
		Radius:   6.0,
		TaxiType: "sari",
	}

	resp, err := uc.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp == nil {
		t.Fatalf("Expected response, got nil")
	}

	if len(resp.Drivers) != len(nearbyDrivers) {
		t.Fatalf("Expected %d drivers, got %d", len(nearbyDrivers), len(resp.Drivers))
	}
}

// TestNearbyDriversUseCase_InvalidCoordinates tests validation of coordinates
func TestNearbyDriversUseCase_InvalidCoordinates(t *testing.T) {
	mockRepo := &MockDriverRepository{}
	uc := application.NewNearbyDriversUseCase(mockRepo)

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
			req := &dto.NearbyDriversRequest{
				Lat:      tc.lat,
				Lon:      tc.lon,
				Radius:   6.0,
				TaxiType: "sari",
			}

			_, err := uc.Execute(context.Background(), req)

			if err != domain.ErrInvalidCoordinates {
				t.Fatalf("Expected ErrInvalidCoordinates, got %v", err)
			}
		})
	}
}

// TestNearbyDriversUseCase_MissingTaxiType tests validation for missing taxi type
func TestNearbyDriversUseCase_MissingTaxiType(t *testing.T) {
	mockRepo := &MockDriverRepository{}
	uc := application.NewNearbyDriversUseCase(mockRepo)

	req := &dto.NearbyDriversRequest{
		Lat:      41.0431,
		Lon:      29.0099,
		Radius:   6.0,
		TaxiType: "",
	}

	_, err := uc.Execute(context.Background(), req)

	if err != domain.ErrInvalidDriverData {
		t.Fatalf("Expected ErrInvalidDriverData, got %v", err)
	}
}

// TestNearbyDriversUseCase_DefaultRadius tests that default radius is set when not provided
func TestNearbyDriversUseCase_DefaultRadius(t *testing.T) {
	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			// Verify that radius was set to default 6km
			expectedRadius := 6.0
			if radius != expectedRadius {
				t.Fatalf("Expected radius %f, got %f", expectedRadius, radius)
			}
			return []domain.Driver{}, nil
		},
	}

	uc := application.NewNearbyDriversUseCase(mockRepo)
	req := &dto.NearbyDriversRequest{
		Lat:      41.0431,
		Lon:      29.0099,
		Radius:   0, // Not provided
		TaxiType: "sari",
	}

	_, err := uc.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// TestNearbyDriversUseCase_NoNearbyDrivers tests when no drivers are found nearby
func TestNearbyDriversUseCase_NoNearbyDrivers(t *testing.T) {
	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			return []domain.Driver{}, nil
		},
	}

	uc := application.NewNearbyDriversUseCase(mockRepo)
	req := &dto.NearbyDriversRequest{
		Lat:      41.0431,
		Lon:      29.0099,
		Radius:   6.0,
		TaxiType: "sari",
	}

	resp, err := uc.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(resp.Drivers) != 0 {
		t.Fatalf("Expected 0 drivers, got %d", len(resp.Drivers))
	}
}

// TestNearbyDriversUseCase_DTOMapping tests that drivers are correctly mapped with distances
func TestNearbyDriversUseCase_DTOMapping(t *testing.T) {
	sampleDriver := domain.NewDriver(
		"John",
		"Doe",
		"34ABC1234",
		"sari",
		"Toyota",
		"Corolla",
		41.0431, // Same as search location
		29.0099,
	)

	drivers := []domain.Driver{*sampleDriver}
	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			return drivers, nil
		},
	}

	uc := application.NewNearbyDriversUseCase(mockRepo)
	req := &dto.NearbyDriversRequest{
		Lat:      41.0431,
		Lon:      29.0099,
		Radius:   6.0,
		TaxiType: "sari",
	}

	resp, err := uc.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(resp.Drivers) != 1 {
		t.Fatalf("Expected 1 driver, got %d", len(resp.Drivers))
	}

	nearbyDriver := resp.Drivers[0]
	if nearbyDriver.FirstName != sampleDriver.FirstName {
		t.Fatalf("Expected FirstName %s, got %s", sampleDriver.FirstName, nearbyDriver.FirstName)
	}

	if nearbyDriver.FirstName != sampleDriver.FirstName {
		t.Fatalf("Expected FirstName %s, got %s", sampleDriver.FirstName, nearbyDriver.FirstName)
	}

	// Distance should be 0 since coordinates match
	if nearbyDriver.DistanceKm != 0.0 {
		t.Fatalf("Expected distance 0, got %f", nearbyDriver.DistanceKm)
	}
}

// TestNearbyDriversUseCase_DistanceCalculation tests distance calculation
func TestNearbyDriversUseCase_DistanceCalculation(t *testing.T) {
	// Driver at different location
	farDriver := domain.NewDriver(
		"Driver",
		"Test",
		"34A999",
		"sari",
		"Toyota",
		"Corolla",
		41.05,   // ~5.5 km north
		29.01,   // ~0.9 km east
	)
	farDrivers := []domain.Driver{*farDriver}

	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			return farDrivers, nil
		},
	}

	uc := application.NewNearbyDriversUseCase(mockRepo)
	req := &dto.NearbyDriversRequest{
		Lat:      41.0431,
		Lon:      29.0099,
		Radius:   10.0, // 10 km radius
		TaxiType: "sari",
	}

	resp, err := uc.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(resp.Drivers) != 1 {
		t.Fatalf("Expected 1 driver")
	}

	// Distance should be positive
	if resp.Drivers[0].DistanceKm <= 0 {
		t.Fatalf("Expected positive distance, got %f", resp.Drivers[0].DistanceKm)
	}
}

// TestNearbyDriversUseCase_MultipleNearbyDrivers tests with multiple nearby drivers
func TestNearbyDriversUseCase_MultipleNearbyDrivers(t *testing.T) {
	drivers := []domain.Driver{
		*domain.NewDriver("D1", "T1", "34A1", "sari", "Toyota", "Corolla", 41.04, 29.00),
		*domain.NewDriver("D2", "T2", "34A2", "sari", "Toyota", "Corolla", 41.05, 29.01),
		*domain.NewDriver("D3", "T3", "34A3", "sari", "Toyota", "Corolla", 41.03, 29.02),
	}

	mockRepo := &MockDriverRepository{
		FindNearbyFunc: func(ctx context.Context, lat, lon, radius float64, taxiType string) ([]domain.Driver, error) {
			return drivers, nil
		},
	}

	uc := application.NewNearbyDriversUseCase(mockRepo)
	req := &dto.NearbyDriversRequest{
		Lat:      41.0431,
		Lon:      29.0099,
		Radius:   10.0,
		TaxiType: "sari",
	}

	resp, err := uc.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(resp.Drivers) != len(drivers) {
		t.Fatalf("Expected %d drivers, got %d", len(drivers), len(resp.Drivers))
	}
}
