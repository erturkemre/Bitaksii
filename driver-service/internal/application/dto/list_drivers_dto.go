package dto

import "time"

type DriverResponse struct {
	ID        string    `json:"id"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	Plate     string    `json:"plate"`
	TaxiType  string    `json:"taxiType"`
	CarBrand  string    `json:"carBrand"`
	CarModel  string    `json:"carModel"`
	Lat       float64   `json:"lat"`
	Lon       float64   `json:"lon"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ListDriversResponse struct {
	Drivers    []DriverResponse `json:"drivers"`
	Total      int64            `json:"total"`
	Page       int64            `json:"page"`
	PageSize   int64            `json:"pageSize"`
	TotalPages int64            `json:"totalPages"`
}
