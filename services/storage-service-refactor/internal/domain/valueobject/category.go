package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type Category string

const (
	Apartment        = "apartment"
	House            = "house"
	Commercial       = "commercial"
	GarageAndParking = "garage_and_parking"
	Plot             = "plot"
	Room             = "room"
	NewBuilding      = "new_building"
	Hotel            = "hotel"
	Unknown          = "unknown"
)

func NewCategory(c string) (Category, error) {
	cat := Category(c)
	if !cat.isValid() {
		return "", errorsx.ErrCategoryValidation
	}
	return cat, nil
}

func (c Category) isValid() bool {
	switch c {
	case Apartment, House, Commercial, GarageAndParking, Plot,
		Room, NewBuilding, Hotel:
		return true
	}
	return false
}
