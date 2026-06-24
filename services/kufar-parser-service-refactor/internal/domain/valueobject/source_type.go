package valueobject

import "kufar-parser-service-refactor/internal/domain/errorsx"

type SourceType string

const (
	General          = "general"
	BookingRoom      = "booking_room"
	BookingAgro      = "booking_agro"
	BookingHotel     = "booking_hotel"
	BookingHouse     = "booking_house"
	BookingApartment = "booking_apartment"
)

func NewSourceType(s string) (SourceType, error) {
	src := SourceType(s)
	if !src.isValid() {
		return "", errorsx.ErrSourceTypeValidation
	}
	return src, nil
}

func (s SourceType) isValid() bool {
	switch s {
	case General, BookingRoom, BookingAgro, BookingHotel,
		BookingHouse, BookingApartment:
		return true
	}
	return false
}