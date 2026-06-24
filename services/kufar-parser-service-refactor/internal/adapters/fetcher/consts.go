package fetcher

import "kufar-parser-service-refactor/internal/domain/valueobject"

const MaxAdsAmount = "100"

const (
	SortByDateDesc = "lst.d" // List time descending
	SortByDateAsc = "lst.a"

)

const (
	ApartmentCategory        = "1010"
	HouseCategory            = "1020"
	GarageAndParkingCategory = "1030"
	RoomCategory             = "1040"
	CommercialCategory       = "1050"
	PlotCategory             = "1080"
	NewBuildingCategory      = "1120"
	TravelsCategory          = "25010"
)

var Locations = map[valueobject.Location]string{
	valueobject.Minsk: "country-belarus~province-minsk~locality-minsk",
	valueobject.MinskRegion: "country-belarus~province-minskaja_oblast",
	valueobject.BrestRegion: "country-belarus~province-brestskaja_oblast",
	valueobject.VitebskRegion: "country-belarus~province-vitebskaja_oblast",
	valueobject.GomelRegion: "country-belarus~province-gomelskaja_oblast",
	valueobject.GrodnoRegion: "country-belarus~province-grodnenskaja_oblast",
	valueobject.MogilevRegion: "country-belarus~province-mogilyovskaja_oblast",


}

//booking building type
const (
	HotelsBkbt     = 1
	ApartmentBkbt  = 5
	HouseBkbt      = 10
	AgroestateBkbt = 15
)

//booking accomodation type
const (
	Entire = 1
	Room   = 5
)

const (
	GeneralURL = "https://api.kufar.by/search-api/v2/search/rendered-paginated"
	BookingURL = "https://api.kufar.by/booking/auth-bypass/v2/search"
)