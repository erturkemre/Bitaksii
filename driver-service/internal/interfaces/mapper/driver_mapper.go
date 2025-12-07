package mapper

import (
	"bitaksi/driver-service/internal/application/dto"
	"bitaksi/driver-service/internal/domain"
)

func DomainDriverToResponse(driver *domain.Driver) *dto.DriverResponse {
	return &dto.DriverResponse{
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
	}
}
