package application

import (
	"context"
	"fmt"

	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"
)

type ListDriversUseCase struct {
	repository domain.DriverRepository
}

func NewListDriversUseCase(repository domain.DriverRepository) *ListDriversUseCase {
	return &ListDriversUseCase{
		repository: repository,
	}
}

func (uc *ListDriversUseCase) Execute(ctx context.Context, params *dto.PaginationParams) (*dto.ListDriversResponse, error) {
	// Fetch drivers
	drivers, total, err := uc.repository.List(ctx, params.GetPage(), params.GetPageSize())
	if err != nil {
		return nil, fmt.Errorf("failed to list drivers: %w", err)
	}

	// Map to response DTOs
	driverResponses := make([]dto.DriverResponse, 0, len(drivers))
	for _, driver := range drivers {
		driverResponses = append(driverResponses, dto.DriverResponse{
			ID:        driver.ID.Hex(),
			FirstName: driver.FirstName,
			LastName:  driver.LastName,
			Plate:     driver.Plate,
			TaxiType:  driver.TaxiType,
			CarBrand:  driver.CarBrand,
			CarModel:  driver.CarModel,
			Lat:       driver.Location.Latitude,
			Lon:       driver.Location.Longitude,
			CreatedAt: driver.CreatedAt,
			UpdatedAt: driver.UpdatedAt,
		})
	}

	totalPages := total / params.GetPageSize()
	if total%params.GetPageSize() > 0 {
		totalPages++
	}

	return &dto.ListDriversResponse{
		Drivers:    driverResponses,
		Total:      total,
		Page:       params.GetPage(),
		PageSize:   params.GetPageSize(),
		TotalPages: totalPages,
	}, nil
}
