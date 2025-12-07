package domain

import "errors"

var (
	ErrDriverNotFound      = errors.New("driver not found")
	ErrInvalidDriverData   = errors.New("invalid driver data")
	ErrDuplicatePlate      = errors.New("driver with this plate already exists")
	ErrInvalidCoordinates  = errors.New("invalid coordinates")
	ErrInvalidRadius       = errors.New("invalid radius")
	ErrInternalServerError = errors.New("internal server error")
)
