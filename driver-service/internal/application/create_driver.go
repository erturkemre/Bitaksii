package application

import (
	"context"
	"fmt"

	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"
)

type CreateDriverUseCase struct {
	repository domain.DriverRepository
}

func NewCreateDriverUseCase(repository domain.DriverRepository) *CreateDriverUseCase {
	return &CreateDriverUseCase{
		repository: repository,
	}
}

func (uc *CreateDriverUseCase) Execute(ctx context.Context, req *dto.CreateDriverRequest) (*dto.CreateDriverResponse, error) {
	// Validation
	if req.FirstName == "" || req.LastName == "" || req.Plate == "" {
		return nil, domain.ErrInvalidDriverData
	}

	if req.Lat < -90 || req.Lat > 90 || req.Lon < -180 || req.Lon > 180 {
		return nil, domain.ErrInvalidCoordinates
	}

	// Create domain entity
	driver := domain.NewDriver(
		req.FirstName,
		req.LastName,
		req.Plate,
		req.TaxiType,
		req.CarBrand,
		req.CarModel,
		req.Lat,
		req.Lon,
	)

	// Persist
	id, err := uc.repository.Create(ctx, driver)
	if err != nil {
		return nil, fmt.Errorf("failed to create driver: %w", err)
	}

	return &dto.CreateDriverResponse{
		ID: id.Hex(),
	}, nil
}
