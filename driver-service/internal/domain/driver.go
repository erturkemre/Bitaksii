package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Location struct {
	Latitude  float64 `bson:"lat"`
	Longitude float64 `bson:"lon"`
}

type Driver struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	FirstName string             `bson:"firstName"`
	LastName  string             `bson:"lastName"`
	Plate     string             `bson:"plate"`
	TaxiType  string             `bson:"taxiType"`
	CarBrand  string             `bson:"carBrand"`
	CarModel  string             `bson:"carModel"`
	Location  Location           `bson:"location"`
	CreatedAt time.Time          `bson:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt"`
}

func NewDriver(firstName, lastName, plate, taxiType, carBrand, carModel string, lat, lon float64) *Driver {
	now := time.Now().UTC()
	return &Driver{
		FirstName: firstName,
		LastName:  lastName,
		Plate:     plate,
		TaxiType:  taxiType,
		CarBrand:  carBrand,
		CarModel:  carModel,
		Location: Location{
			Latitude:  lat,
			Longitude: lon,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}
