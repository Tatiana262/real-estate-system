package valueobject

import (
	"math"
	"storage-service-refactor/internal/domain/errorsx"
)

const maxCapacityDifference = 2

type HotelAttributes struct {
	CheckInTime  *string
	CheckOutTime *string
	RoomsCount   *int
	MaxCapacity  *int
	HasParking   *bool
	HasPool      *bool
	HasSauna     *bool
	HotelTypeKey *string
}

// Фабрика
func NewHotelAttributes(
	checkIn, checkOut *string,
	roomsCount, maxCapacity *int,
	parking, pool, sauna *bool,
	hotelType *string,
) (HotelAttributes, error) {

	if roomsCount != nil && *roomsCount < 0 {
		return HotelAttributes{}, errorsx.ErrDomainValidation
	}
	if maxCapacity != nil && *maxCapacity < 0 {
		return HotelAttributes{}, errorsx.ErrDomainValidation
	}

	return HotelAttributes{
		CheckInTime:  checkIn,
		CheckOutTime: checkOut,
		RoomsCount:   roomsCount,
		MaxCapacity:  maxCapacity,
		HasParking:   parking,
		HasPool:      pool,
		HasSauna:     sauna,
		HotelTypeKey: hotelType,
	}, nil
}


func (a HotelAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherHotel, ok := other.(HotelAttributes)
	if !ok { return false }

	
	if a.HotelTypeKey != nil && otherHotel.HotelTypeKey != nil && *a.HotelTypeKey != *otherHotel.HotelTypeKey {
		return false
	}

	if a.RoomsCount != nil && otherHotel.RoomsCount != nil && *a.RoomsCount != *otherHotel.RoomsCount {
		return false
	}

	if a.MaxCapacity != nil && otherHotel.MaxCapacity != nil {
		diff := math.Abs(float64(*a.MaxCapacity - *otherHotel.MaxCapacity))
		if diff > maxCapacityDifference { 
			return false
		}
	}

	return true
}