package valueobject

import "realt-parser-service-refactor/internal/domain/errorsx"

type SourceType string

const (
	ApartmentSale    = "apt_sale"
	ApartmentRent    = "apt_rent"
	ApartmentBooking = "apt_booking"

	HouseSale           = "house_sale"
	DachaSale			= "dacha_sale"
	HouseRent           = "house_rent"
	HouseBooking        = "house_booking"
	AgroBooking         = "agro_booking"
	RecreationalBooking = "recreation_booking"

	GarageSale = "garage_sale"
	GarageRent = "garage_rent"

	CommercialOfficeSale     = "comm_office_sale"
	CommercialOfficeRent     = "comm_office_rent"
	CommercialWarehouseSale  = "comm_warehouse_sale"
	CommercialWarehouseRent  = "comm_warehouse_rent"
	CommercialShopSale       = "comm_shop_sale"
	CommercialShopRent       = "comm_shop_rent"
	CommercialRestaurantSale = "comm_restaurant_sale"
	CommercialRestaurantRent = "comm_restaurant_rent"
	CommercialServiceSale    = "comm_service_sale"
	CommercialServiceRent    = "comm_service_rent"
	CommercialBusinessSale   = "comm_business_sale"
	CommercialBusinessRent   = "comm_business_rent"
	CommercialBuildingSale   = "comm_building_sale"
	CommercialBuildingRent   = "comm_building_rent"
	CommercialProductionSale = "comm_production_sale"
	CommercialProductionRent = "comm_production_rent"

	RoomSale    = "room_sale"
	RoomRent    = "room_rent"
	RoomBooking = "room_booking"

	PlotSale = "plot_sale"

	NewBuildingSale = "new_building_sale"

	HotelRent    = "hotel_rent"
	HotelBooking = "hotel_booking"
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
	case ApartmentSale, ApartmentRent, ApartmentBooking, HouseSale, DachaSale, HouseRent, HouseBooking, AgroBooking, RecreationalBooking, GarageSale, GarageRent,
		CommercialOfficeSale, CommercialOfficeRent, CommercialWarehouseSale, CommercialWarehouseRent, CommercialShopSale, CommercialShopRent, CommercialRestaurantSale,
		CommercialRestaurantRent, CommercialServiceSale, CommercialServiceRent, CommercialBusinessSale, CommercialBusinessRent, CommercialBuildingSale, 
		CommercialBuildingRent, CommercialProductionSale, CommercialProductionRent, RoomSale, RoomRent, RoomBooking, PlotSale, NewBuildingSale, 
		HotelRent, HotelBooking:
		return true
	}
	return false
}
