package fetcher

import (
	"fmt"
	"net/url"
	"strconv"

	"kufar-parser-service-refactor/internal/domain/valueobject"
	"kufar-parser-service-refactor/internal/service/outgoingport"
)

type FetchParams struct {
	BaseURL                 string
	Category                string
	BookingBuildingType     string
	BookingAccomodationType string
	Location                string
	AdsAmount               string
	SortBy                  string

	Cursor    string
	Page      int
	IsBooking bool
}

func BuildURLFromParams(params FetchParams) (string, error) {
	u, err := url.Parse(params.BaseURL)
	if err != nil {
		return "", err
	}

	q := u.Query()
	if params.Category != "" {
		q.Set("cat", params.Category)
	}
	if params.Location != "" {
		q.Set("gtsy", params.Location)
	}
	if params.BookingBuildingType != "" {
		q.Set("bkbt", params.BookingBuildingType)
	}
	if params.BookingAccomodationType != "" {
		q.Set("bkat", params.BookingAccomodationType)
	}
	if params.AdsAmount != "" {
		q.Set("size", params.AdsAmount)
	}
	if params.SortBy != "" {
		q.Set("sort", params.SortBy)
	}
	if params.Cursor != "" {
		q.Set("cursor", params.Cursor)
	}
	if params.Page != 0 {
		q.Set("page", strconv.Itoa(params.Page))
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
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

func getAllParamsForCategory(category valueobject.Category, location valueobject.Location) map[valueobject.SourceType]FetchParams {
	locStr := Locations[location]

	switch category {
	case valueobject.Apartment:
		return map[valueobject.SourceType]FetchParams{
			valueobject.General: {
				BaseURL:   GeneralURL,
				Category:  ApartmentCategory,
				Location:  locStr,
				AdsAmount: MaxAdsAmount,
				SortBy:    SortByDateDesc,
				IsBooking: false,
			},
			valueobject.BookingApartment: {
				BaseURL:                 BookingURL,
				Category:                TravelsCategory,
				BookingBuildingType:     strconv.FormatInt(ApartmentBkbt, 10),
				BookingAccomodationType: strconv.FormatInt(Entire, 10),
				Location:                locStr,
				AdsAmount:               MaxAdsAmount,
				SortBy:                  SortByDateDesc,
				IsBooking:               true,
				Page:                    1,
			},
		}
	case valueobject.House:
		return map[valueobject.SourceType]FetchParams{
			valueobject.General: {
				BaseURL:   GeneralURL,
				Category:  HouseCategory,
				Location:  locStr,
				AdsAmount: MaxAdsAmount,
				SortBy:    SortByDateDesc,
				IsBooking: false,
			},
			valueobject.BookingHouse: {
				BaseURL:                 BookingURL,
				Category:                TravelsCategory,
				BookingBuildingType:     strconv.FormatInt(HouseBkbt, 10),
				BookingAccomodationType: strconv.FormatInt(Entire, 10),
				Location:                locStr,
				AdsAmount:               MaxAdsAmount,
				SortBy:                  SortByDateDesc,
				IsBooking:               true,
				Page:                    1,
			},
			valueobject.BookingAgro: {
				BaseURL:                 BookingURL,
				Category:                TravelsCategory,
				BookingBuildingType:     strconv.FormatInt(AgroestateBkbt, 10),
				BookingAccomodationType: strconv.FormatInt(Entire, 10),
				Location:                locStr,
				AdsAmount:               MaxAdsAmount,
				SortBy:                  SortByDateDesc,
				IsBooking:               true,
				Page:                    1,
			},
		}
	case valueobject.GarageAndParking:
		return map[valueobject.SourceType]FetchParams{
			valueobject.General: {
				BaseURL:   GeneralURL,
				Category:  GarageAndParkingCategory,
				Location:  locStr,
				AdsAmount: MaxAdsAmount,
				SortBy:    SortByDateDesc,
				IsBooking: false,
			},
		}
	case valueobject.Commercial:
		return map[valueobject.SourceType]FetchParams{
			valueobject.General: {
				BaseURL:   GeneralURL,
				Category:  CommercialCategory,
				Location:  locStr,
				AdsAmount: MaxAdsAmount,
				SortBy:    SortByDateDesc,
				IsBooking: false,
			},
		}
	case valueobject.Room:
		return map[valueobject.SourceType]FetchParams{
			valueobject.General: {
				BaseURL:   GeneralURL,
				Category:  RoomCategory,
				Location:  locStr,
				AdsAmount: MaxAdsAmount,
				SortBy:    SortByDateDesc,
				IsBooking: false,
			},
			valueobject.BookingRoom: {
				BaseURL:                 BookingURL,
				Category:                TravelsCategory,
				BookingAccomodationType: strconv.FormatInt(Room, 10),
				Location:                locStr,
				AdsAmount:               MaxAdsAmount,
				SortBy:                  SortByDateDesc,
				IsBooking:               true,
				Page:                    1,
			},
		}
	case valueobject.Plot:
		return map[valueobject.SourceType]FetchParams{
			valueobject.General: {
				BaseURL:   GeneralURL,
				Category:  PlotCategory,
				Location:  locStr,
				AdsAmount: MaxAdsAmount,
				SortBy:    SortByDateDesc,
				IsBooking: false,
			},
		}
	case valueobject.NewBuilding:
		return map[valueobject.SourceType]FetchParams{
			valueobject.General: {
				BaseURL:   GeneralURL,
				Category:  NewBuildingCategory,
				Location:  locStr,
				AdsAmount: MaxAdsAmount,
				SortBy:    SortByDateDesc,
				IsBooking: false,
			},
		}
	case valueobject.Hotel:
		return map[valueobject.SourceType]FetchParams{
			valueobject.BookingHotel: {
				BaseURL:             BookingURL,
				Category:            TravelsCategory,
				BookingBuildingType: strconv.FormatInt(HotelsBkbt, 10),
				Location:            locStr,
				AdsAmount:           MaxAdsAmount,
				SortBy:              SortByDateDesc,
				IsBooking:           true,
				Page:                1,
			},
		}
	default:
		return nil
	}
}
