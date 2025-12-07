package tests

import (
	"context"
	"testing"

	"bitaksi/driver-service/internal/application"
	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestListDriversUseCase_Success tests successful listing of drivers
func TestListDriversUseCase_Success(t *testing.T) {
	sampleDrivers := NewSampleDrivers(5)

	mockRepo := &MockDriverRepository{
		ListFunc: func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
			return sampleDrivers, 5, nil
		},
	}

	uc := application.NewListDriversUseCase(mockRepo)
	params := &dto.PaginationParams{
		Page:     1,
		PageSize: 20,
	}

	resp, err := uc.Execute(context.Background(), params)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp == nil {
		t.Fatalf("Expected response, got nil")
	}

	if len(resp.Drivers) != len(sampleDrivers) {
		t.Fatalf("Expected %d drivers, got %d", len(sampleDrivers), len(resp.Drivers))
	}

	if resp.Total != 5 {
		t.Fatalf("Expected total 5, got %d", resp.Total)
	}
}

// TestListDriversUseCase_EmptyList tests listing when no drivers exist
func TestListDriversUseCase_EmptyList(t *testing.T) {
	mockRepo := &MockDriverRepository{
		ListFunc: func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
			return []domain.Driver{}, 0, nil
		},
	}

	uc := application.NewListDriversUseCase(mockRepo)
	params := &dto.PaginationParams{
		Page:     1,
		PageSize: 20,
	}

	resp, err := uc.Execute(context.Background(), params)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(resp.Drivers) != 0 {
		t.Fatalf("Expected 0 drivers, got %d", len(resp.Drivers))
	}

	if resp.Total != 0 {
		t.Fatalf("Expected total 0, got %d", resp.Total)
	}
}

// TestListDriversUseCase_Pagination tests pagination calculation
func TestListDriversUseCase_Pagination(t *testing.T) {
	tests := []struct {
		name          string
		total         int64
		pageSize      int64
		expectedPages int64
	}{
		{"Exact division", 100, 20, 5},
		{"Remainder", 105, 20, 6},
		{"Single page", 10, 20, 1},
		{"Zero items", 0, 20, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			drivers := make([]domain.Driver, 0)

			mockRepo := &MockDriverRepository{
				ListFunc: func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
					return drivers, tc.total, nil
				},
			}

			uc := application.NewListDriversUseCase(mockRepo)
			params := &dto.PaginationParams{
				Page:     1,
				PageSize: tc.pageSize,
			}

			resp, err := uc.Execute(context.Background(), params)

			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if resp.TotalPages != tc.expectedPages {
				t.Fatalf("Expected %d pages, got %d", tc.expectedPages, resp.TotalPages)
			}
		})
	}
}

// TestListDriversUseCase_DTOMapping tests that drivers are correctly mapped to DTOs
func TestListDriversUseCase_DTOMapping(t *testing.T) {
	sampleDriver := NewSampleDriver()
	sampleDriver.ID = primitive.NewObjectID()
	sampleDrivers := []domain.Driver{*sampleDriver}

	mockRepo := &MockDriverRepository{
		ListFunc: func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
			return sampleDrivers, 1, nil
		},
	}

	uc := application.NewListDriversUseCase(mockRepo)
	params := &dto.PaginationParams{
		Page:     1,
		PageSize: 20,
	}

	resp, err := uc.Execute(context.Background(), params)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(resp.Drivers) != 1 {
		t.Fatalf("Expected 1 driver, got %d", len(resp.Drivers))
	}

	dto := resp.Drivers[0]
	if dto.ID != sampleDriver.ID.Hex() {
		t.Fatalf("Expected ID %s, got %s", sampleDriver.ID.Hex(), dto.ID)
	}

	if dto.FirstName != sampleDriver.FirstName {
		t.Fatalf("Expected FirstName %s, got %s", sampleDriver.FirstName, dto.FirstName)
	}

	if dto.Plate != sampleDriver.Plate {
		t.Fatalf("Expected Plate %s, got %s", sampleDriver.Plate, dto.Plate)
	}
}

// TestListDriversUseCase_DifferentPageSizes tests handling of different page sizes
func TestListDriversUseCase_DifferentPageSizes(t *testing.T) {
	tests := []struct {
		name     string
		pageSize int64
	}{
		{"Small page", 5},
		{"Medium page", 20},
		{"Large page", 100},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			drivers := NewSampleDrivers(50)

			mockRepo := &MockDriverRepository{
				ListFunc: func(ctx context.Context, page, pageSize int64) ([]domain.Driver, int64, error) {
					// Verify pagination parameters
					expectedPage := int64(1)
					expectedPageSize := int64(tc.pageSize)

					if page != expectedPage || pageSize != expectedPageSize {
						t.Fatalf("Expected page=%d, pageSize=%d, got page=%d, pageSize=%d",
							expectedPage, expectedPageSize, page, pageSize)
					}

					limit := pageSize
					if limit > int64(len(drivers)) {
						limit = int64(len(drivers))
					}
					return drivers[:limit], int64(len(drivers)), nil
				},
			}

			uc := application.NewListDriversUseCase(mockRepo)
			params := &dto.PaginationParams{
				Page:     1,
				PageSize: tc.pageSize,
			}

			resp, err := uc.Execute(context.Background(), params)

			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if len(resp.Drivers) != int(tc.pageSize) {
				t.Fatalf("Expected %d items, got %d", tc.pageSize, len(resp.Drivers))
			}
		})
	}
}
