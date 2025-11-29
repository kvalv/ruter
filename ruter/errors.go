package ruter

import "errors"

var (
	ErrDepartureNotFound  = errors.New("departure not found")
	ErrStopPlaceNotFound  = errors.New("stop place not found")
)