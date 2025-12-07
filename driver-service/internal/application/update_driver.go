package application

import (
	"context"
	"fmt"
	"time"

	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UpdateDriverUseCase struct {
	repository domain.DriverRepository
}

func NewUpdateDriverUseCase(repository domain.DriverRepository) *UpdateDriverUseCase {
	return &UpdateDriverUseCase{
		repository: repository,
	}
}

func (uc *UpdateDriverUseCase) Execute(ctx context.Context, driverID string, req *dto.UpdateDriverRequest) (*dto.UpdateDriverResponse, error) {
	// Parse ID
	id, err := primitive.ObjectIDFromHex(driverID)
	if err != nil {
		return nil, domain.ErrInvalidDriverData
	}

	// Fetch existing driver
	existingDriver, err := uc.repository.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch driver: %w", err)
	}

	if existingDriver == nil {
		return nil, domain.ErrDriverNotFound
	}

	// Update fields if provided
	if req.FirstName != nil {
		existingDriver.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		existingDriver.LastName = *req.LastName
	}
	if req.Plate != nil {
		existingDriver.Plate = *req.Plate
	}
	if req.TaxiType != nil {
		existingDriver.TaxiType = *req.TaxiType
	}
	if req.CarBrand != nil {
		existingDriver.CarBrand = *req.CarBrand
	}
	if req.CarModel != nil {
		existingDriver.CarModel = *req.CarModel
	}
	if req.Lat != nil && req.Lon != nil {
		if *req.Lat < -90 || *req.Lat > 90 || *req.Lon < -180 || *req.Lon > 180 {
			return nil, domain.ErrInvalidCoordinates
		}
		existingDriver.Location.Latitude = *req.Lat
		existingDriver.Location.Longitude = *req.Lon
	}

	// Update timestamp
	existingDriver.UpdatedAt = time.Now().UTC()

	// Persist
	if err := uc.repository.Update(ctx, id, existingDriver); err != nil {
		return nil, fmt.Errorf("failed to update driver: %w", err)
	}

	return &dto.UpdateDriverResponse{
		Message: "driver updated successfully",
	}, nil
}
