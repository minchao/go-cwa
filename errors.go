package cwa

import "errors"

var (
	// ErrLocationNotFound is returned when a county or city name cannot be matched.
	ErrLocationNotFound = errors.New("location not found")
	// ErrInvalidLocationIDs is returned when F-D0047-093 receives fewer than 1 or more than 5 location IDs.
	ErrInvalidLocationIDs = errors.New("locationId requires between 1 and 5 dataset IDs")
)
