package fetcher

import (
	"fmt"
	"realt-parser-service-refactor/internal/domain/valueobject"
	"realt-parser-service-refactor/internal/service/outgoingport"
)

type FetchParams struct {
	RegionUuid   string
	TownUuid    string
	Category    int
	ObjectType  []int
	BookingType int

	PageSize  int
	SortBy    string
	SortOrder string

	Page int
}

func BuildAdURL(adId int64, params FetchParams) string {
	if params.Category == RealEstateRentForDayCategory {
		return fmt.Sprintf("https://realt.by/%s/object/%d/", BookingPathConfigs[params.BookingType], adId)	
	} 
	return fmt.Sprintf("https://realt.by/%s/object/%d/", PathConfigs[params.Category], adId)
}

func GetParamsForSingleSource(category valueobject.Category, location valueobject.Location, sourceType valueobject.SourceType) (FetchParams, error) {
	allParams := getAllParamsForCategory(category, location)
	if allParams == nil {
		return FetchParams{}, fmt.Errorf("%w: unknown category: %s", outgoingport.ErrDataUnprocessable, category)
	}

	params, ok := allParams[sourceType]
	if !ok {
		return FetchParams{}, fmt.Errorf("%w: source type %s is not supported for category %s", outgoingport.ErrDataUnprocessable, sourceType, category)
	}

	return params, nil
}


func getLocation(location valueobject.Location, isRegion bool) string {
	if location == valueobject.Minsk && !isRegion || location != valueobject.Minsk && isRegion{
		locStr := Locations[location]
		return locStr
	} 
	return ""
}

func getAllParamsForCategory(category valueobject.Category, location valueobject.Location) map[valueobject.SourceType]FetchParams {

	switch category {
	case valueobject.Apartment:
		return map[valueobject.SourceType]FetchParams{
			valueobject.ApartmentSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ApartmentSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.ApartmentRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ApartmentRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.ApartmentBooking: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category: RealEstateRentForDayCategory,
				BookingType: ApartmentBooking,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}

	case valueobject.House:
		return map[valueobject.SourceType]FetchParams{
			valueobject.HouseSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  CountryEstateSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.DachaSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  DachaSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.HouseRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  CountryEstateRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.RecreationalBooking: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RecreationCentersHotelsBathsRentForDayCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			}, 
			valueobject.AgroBooking: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RealEstateRentForDayCategory,
				BookingType: AgroEstateBooking,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.HouseBooking: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RealEstateRentForDayCategory,
				BookingType: HouseBooking,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}

	case valueobject.GarageAndParking:
		return map[valueobject.SourceType]FetchParams{
			valueobject.GarageSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  GarageSaleCategory,
				ObjectType: []int{13, 14},
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			}, 
			valueobject.GarageRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  GarageRentCategory,
				ObjectType: []int{13, 14},
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}

	case valueobject.Commercial:
		return map[valueobject.SourceType]FetchParams{
			valueobject.CommercialOfficeSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  OfficeSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialOfficeRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  OfficeRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialWarehouseSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  WarehouseSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialWarehouseRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  WarehouseRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialShopSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ShopSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialShopRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ShopRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialRestaurantSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RestaurantCafeSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialRestaurantRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RestaurantCafeRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialServiceSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ServicesSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialServiceRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ServicesRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialBusinessSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  BusinessSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialBusinessRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  BusinessRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialBuildingSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  BuildingSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialBuildingRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  BuildingRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialProductionSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ProductionSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.CommercialProductionRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  ProductionRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}

	case valueobject.Room:
		return map[valueobject.SourceType]FetchParams {
			valueobject.RoomSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RoomSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.RoomRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RoomRentCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.RoomBooking: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RealEstateRentForDayCategory,
				BookingType: RoomBooking,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}

	case valueobject.Plot: 
		return map[valueobject.SourceType]FetchParams{
			valueobject.PlotSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  PlotSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}
	
	case valueobject.NewBuilding:
		return map[valueobject.SourceType]FetchParams{
			valueobject.NewBuildingSale: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  NewBuildingSaleCategory,
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}

	case valueobject.Hotel:
		return map[valueobject.SourceType]FetchParams{
			valueobject.HotelRent: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  CountryEstateRentCategory,
				ObjectType: []int{8},
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
			valueobject.HotelBooking: {
				RegionUuid:  getLocation(location, true), TownUuid: getLocation(location, false),
				Category:  RecreationCentersHotelsBathsRentForDayCategory,
				ObjectType: []int{8},
				PageSize:  PageSize, SortBy: SortBy, SortOrder: SortOrder, Page: 1,
			},
		}

	default:
		return nil
	}
}
