package dto

type NearbyDriversRequest struct {
	Lat      float64 `query:"lat" validate:"required"`
	Lon      float64 `query:"lon" validate:"required"`
	TaxiType string  `query:"taxiType" validate:"required"`
	Radius   float64 `query:"radius"`
}

type NearbyDriverResponse struct {
	ID         string  `json:"id"`
	FirstName  string  `json:"firstName"`
	LastName   string  `json:"lastName"`
	Plate      string  `json:"plate"`
	TaxiType   string  `json:"taxiType"`
	CarBrand   string  `json:"carBrand"`
	CarModel   string  `json:"carModel"`
	DistanceKm float64 `json:"distanceKm"`
}

type NearbyDriversResponse struct {
	Drivers []NearbyDriverResponse `json:"drivers"`
	Count   int                    `json:"count"`
}
