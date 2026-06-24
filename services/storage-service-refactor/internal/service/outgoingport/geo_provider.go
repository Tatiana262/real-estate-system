package outgoingport

import (
	"context"

	"storage-service-refactor/internal/domain/valueobject"
)

type GeoProvider interface {
	GetAddressByCoordinates(ctx context.Context, coords valueobject.Coordinate) (valueobject.OSMAddress, error)
}
