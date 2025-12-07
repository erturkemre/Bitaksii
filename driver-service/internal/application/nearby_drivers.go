package application

import (
	"context"
	"fmt"

	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"
	"bitaksi/driver-service/internal/infrastructure/util"
)

type NearbyDriversUseCase struct {
	repository domain.DriverRepository
}

func NewNearbyDriversUseCase(repository domain.DriverRepository) *NearbyDriversUseCase {
	return &NearbyDriversUseCase{
		repository: repository,
	}
}

func (uc *NearbyDriversUseCase) Execute(ctx context.Context, req *dto.NearbyDriversRequest) (*dto.NearbyDriversResponse, error) {
	// Validation
	if req.Lat < -90 || req.Lat > 90 || req.Lon < -180 || req.Lon > 180 {
		return nil, domain.ErrInvalidCoordinates
	}

	if req.TaxiType == "" {
		return nil, domain.ErrInvalidDriverData
	}

	// Set default radius to 6km if not provided
	radius := req.Radius
	if radius <= 0 {
		radius = 6.0
	}

	// Fetch nearby drivers
	drivers, err := uc.repository.FindNearby(ctx, req.Lat, req.Lon, radius, req.TaxiType)
	if err != nil {
		return nil, fmt.Errorf("failed to find nearby drivers: %w", err)
	}

	// Map to response and calculate distances
	driverResponses := make([]dto.NearbyDriverResponse, 0, len(drivers))
	for _, driver := range drivers {
		distance := util.CalculateHaversineDistance(
			req.Lat,
			req.Lon,
			driver.Location.Latitude,
			driver.Location.Longitude,
		)

		driverResponses = append(driverResponses, dto.NearbyDriverResponse{
			ID:         driver.ID.Hex(),
			FirstName:  driver.FirstName,
			LastName:   driver.LastName,
			Plate:      driver.Plate,
			TaxiType:   driver.TaxiType,
			CarBrand:   driver.CarBrand,
			CarModel:   driver.CarModel,
			DistanceKm: distance,
		})
	}

	return &dto.NearbyDriversResponse{
		Drivers: driverResponses,
		Count:   len(driverResponses),
	}, nil
}
