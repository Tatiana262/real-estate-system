package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type Coordinate struct {
	Longitude float64
	Latitude  float64
}

func NewCoordinate(longitude float64, latitude float64) (Coordinate, error) {
	if longitude < -180 || longitude > 180 || latitude < -90 || latitude > 90 {
		return Coordinate{}, errorsx.ErrCoordinateValidation
	}

	return Coordinate{
		Longitude: longitude,
		Latitude:  latitude,
	}, nil
}
