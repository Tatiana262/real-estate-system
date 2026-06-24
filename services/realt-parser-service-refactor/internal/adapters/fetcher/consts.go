package fetcher

import (
	"fmt"
	"realt-parser-service-refactor/internal/domain/valueobject"
)

const BaseURL = "https://realt.by/bff/graphql"

const (
	PageSize  = 100
	SortBy    = "updatedAt"
	SortOrder = "DESC"
)

const (
	ApartmentSaleCategory     = 5
	ApartmentRentCategory     = 2
	NewBuildingSaleCategory   = 12
	CountryEstateSaleCategory = 11
	CountryEstateRentCategory = 7
	DachaSaleCategory         = 13
	PlotSaleCategory          = 14
	RoomSaleCategory          = 6
	RoomRentCategory          = 4

	OfficeSaleCategory         = 20
	OfficeRentCategory         = 19
	WarehouseSaleCategory      = 28
	WarehouseRentCategory      = 22
	ShopSaleCategory           = 18
	ShopRentCategory           = 17
	RestaurantCafeSaleCategory = 32
	RestaurantCafeRentCategory = 26
	ServicesSaleCategory       = 31
	ServicesRentCategory       = 25
	BusinessSaleCategory       = 30
	BusinessRentCategory       = 24
	BuildingSaleCategory    = 27
	BuildingRentCategory    = 21
	ProductionSaleCategory   = 29
	ProductionRentCategory   = 23

	GarageSaleCategory = 16
	GarageRentCategory = 15

	RealEstateRentForDayCategory              = 77
	// RealEstateRentForDayCategoryApartment     = 771
	// RealEstateRentForDayCategoryCountryEstate = 772
	// RealEstateRentForDayCategoryRoom          = 773
	// RealEstateRentForDayCategoryAgroEstate    = 774

	RecreationCentersHotelsBathsRentForDayCategory = 8 // вроде пока как было, но надо проверять
)

const (
	ApartmentBooking = 1
	HouseBooking = 2
	RoomBooking = 3
	AgroEstateBooking = 4
)

var PathConfigs = map[int]string{
	ApartmentSaleCategory:     "sale-flats",
	ApartmentRentCategory:     "rent-flat-for-long",
	NewBuildingSaleCategory:   "zhiloy-kompleks",
	CountryEstateSaleCategory: "sale-cottages",
	CountryEstateRentCategory: "rent-cottage-for-long",
	DachaSaleCategory:         "sale-dachi",
	PlotSaleCategory:          "sale-plots",
	RoomSaleCategory:          "sale-rooms",
	RoomRentCategory:          "rent-rooms-for-long",

	OfficeSaleCategory:         "sale-offices",
	OfficeRentCategory:         "rent-offices",
	WarehouseSaleCategory:      "sale-warehouses",
	WarehouseRentCategory:      "rent-warehouses",
	ShopSaleCategory:           "sale-shops",
	ShopRentCategory:           "rent-shops",
	RestaurantCafeSaleCategory: "sale-restorant-cafe",
	RestaurantCafeRentCategory: "rent-restorant-cafe",
	ServicesSaleCategory:       "sale-services",
	ServicesRentCategory:       "rent-services",
	BusinessSaleCategory:       "sale-business",
	BusinessRentCategory:       "rent-business",
	BuildingSaleCategory:    "sale-pomeschenie",
	BuildingRentCategory:    "rent-pomeschenie",
	ProductionSaleCategory:   "sale-proizvodstvo",
	ProductionRentCategory:   "rent-proizvodstvo",

	GarageSaleCategory: "sale-garage",
	GarageRentCategory: "rent-garage",

	RecreationCentersHotelsBathsRentForDayCategory: "rent-countryside-for-day",
}

var BookingPathConfigs = map[int]string{
	ApartmentBooking: "rent-flat-for-day",
	HouseBooking: "rent-cottage-for-day",
	RoomBooking: "rent-rooms-for-day",
	AgroEstateBooking: "rent-agrousadba-for-day",
}

func GetURL(adId int64, pathId int, isBooking bool) string {
	if isBooking {
		return fmt.Sprintf("https://realt.by/%s/object/%d/", BookingPathConfigs[pathId], adId)
	}
	return fmt.Sprintf("https://realt.by/%s/object/%d/", PathConfigs[pathId], adId)
}


var Locations = map[valueobject.Location]string{
	valueobject.Minsk:         "4cb07174-7b00-11eb-8943-0cc47adabd66", // townUuid
	valueobject.MinskRegion:   "499f06b8-7b00-11eb-8943-0cc47adabd66",
	valueobject.BrestRegion:   "499ef96d-7b00-11eb-8943-0cc47adabd66",
	valueobject.VitebskRegion: "499eff50-7b00-11eb-8943-0cc47adabd66",
	valueobject.GomelRegion:   "499f02f0-7b00-11eb-8943-0cc47adabd66",
	valueobject.GrodnoRegion:  "499f04f0-7b00-11eb-8943-0cc47adabd66",
	valueobject.MogilevRegion: "499f085c-7b00-11eb-8943-0cc47adabd66",
}

