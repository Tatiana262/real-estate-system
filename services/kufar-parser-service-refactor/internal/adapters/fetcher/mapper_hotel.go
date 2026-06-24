package fetcher

import (
	"fmt"
	"strings"
	"time"

	"kufar-parser-service-refactor/internal/domain/entity"
)

type KufarHotelData struct {
	HotelInfo *KufarHotelInfo  `json:"hotelInfo"`
	Rooms     []KufarHotelRoom `json:"rooms"`
}

type KufarHotelInfo struct {
	AdId          string              `json:"adId"`
	Body          string              `json:"body"`
	Subject       string              `json:"subject"`
	Category      string              `json:"category"`
	Images        []apiImage          `json:"images"`
	CheckInTime   string              `json:"checkInTime"`
	CheckOutTime  string              `json:"checkOutTime"`
	GeoParams     KufarGeoParams      `json:"geoParams"`
	Contacts      KufarContactsParams `json:"contacts"`
	HotelViewLink string              `json:"hotelViewLink"`
}

type KufarGeoParams struct {
	Region struct {
		Ru string `json:"ru"`
		By string `json:"by"`
	} `json:"region"`

	Area struct {
		Ru string `json:"ru"`
		By string `json:"by"`
	} `json:"area"`

	MetroItems []MetroItem `json:"metro"`
	Latitude   float64     `json:"latitude"`
	Longitude  float64     `json:"longitude"`
	Address    string      `json:"address"`
	Remark     string      `json:"remark"`
}

type KufarContactsParams struct {
	Phones []struct {
		PhoneNumber string `json:"phoneNumber,omitempty"`
		Remark      string `json:"remark,omitempty"`
	} `json:"phones"`

	Emails []string `json:"emails"`
}

type MetroItem struct {
	Label struct {
		Ru string `json:"ru"`
		// By string	`json:"by"`
	} `json:"label"`
}

type KufarHotelRoom struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Size        int    `json:"size"`
	Occupancy   struct {
		PlacementsCount int8 `json:"placementsCount"`
		AdultBed        int8 `json:"adultBed"`
		ExtraBed        int8 `json:"extraBed"`
		ChildWithoutBed int8 `json:"childWithoutBed"`
	} `json:"Occupancy"`
	Amenities []struct {
		Ru string `json:"ru"`
		// By string	`json:"by"`
	} `json:"amenities"`
	Images    []apiImage `json:"images"`
	RoomStays []RoomStay `json:"roomStays"`
}

type RoomStay struct {
	Placements []struct {
		Kind  string `json:"kind,omitempty"`
		Count int8   `json:"count,omitempty"`
	} `json:"placements"`
	PlacementsString string `json:"placementsString"`
	RatePlan         struct {
		Name     string `json:"name"`
		Currency string `json:"currency"`
	} `json:"ratePlan"`
	MealPlan struct {
		Included bool   `json:"included"`
		Ru       string `json:"ru"`
	} `json:"mealPlan"`
	PriceTotal string `json:"priceTotal"`

	CancellationPolicy struct {
		FreeCancel          bool   `json:"freeCancel"`
		FreeCancelDeadline  string `json:"freeCancelDeadline"`
		CancelPenaltyAmount string `json:"cancelPenaltyAmount"`
	} `json:"cancellationPolicy"`
}

type RoomForSave struct {
	Name                   string   `json:"name,omitempty"`
	Description            string   `json:"description,omitempty"`
	Area                   int      `json:"area_total,omitempty"`
	TotalPlacementsAmount  int8     `json:"total_placements_amount,omitempty"`
	AdultBedsAmount        int8     `json:"adult_beds_amount,omitempty"`
	ExtraBedsAmount        int8     `json:"extra_beds_amount,omitempty"`
	ChildWithoutBedsAmount int8     `json:"child_without_beds_amount,omitempty"`
	Improvements           []string `json:"improvements,omitempty"`
	Images                 []string `json:"images,omitempty"`

	Rates []RoomRate `json:"rates,omitempty"`

	PlacementsDescription string  `json:"placements_description,omitempty"`
	MealIncluded          bool    `json:"meal_included,omitempty"`
	MealPlan              string  `json:"meal_plan,omitempty"`
	PriceTotal            float64 `json:"price,omitempty"`
	Currency              string  `json:"currency,omitempty"`
	FreeCancelEnabled     bool    `json:"free_cancel_enabled,omitempty"`
	FreeCancelDeadline    string  `json:"free_cancel_deadline,omitempty"`
	CancelPenaltyAmount   float64 `json:"cancel_penalty_amount,omitempty"`
}

type RoomRate struct {
	RateName              string  `json:"rate_name,omitempty"`
	PlacementsDescription string  `json:"placements_description,omitempty"`
	MealIncluded          bool    `json:"meal_included"`
	MealPlan              string  `json:"meal_plan,omitempty"`
	PriceTotal            float64 `json:"price,omitempty"`
	Currency              string  `json:"currency,omitempty"`
	FreeCancelEnabled     bool    `json:"free_cancel_enabled"`
	FreeCancelDeadline    string  `json:"free_cancel_deadline,omitempty"`
	CancelPenaltyAmount   float64 `json:"cancel_penalty_amount,omitempty"`
}

// Отдельная функция для чистого парсинга отелей
func parseHotelListing(hotelData *KufarHotelData) (*entity.RawListing, error) {
	info := hotelData.HotelInfo

	attributes := make(map[string]interface{})

	attributes["subject"] = info.Subject
	attributes["body"] = info.Body
	attributes["category_id"] = info.Category

	var imageUrls []string
	for _, img := range info.Images {
		imageUrls = append(imageUrls, "https://rms.kufar.by/v1/gallery/"+img.Path)
	}
	attributes["images"] = imageUrls

	attributes["checkIn_time"] = info.CheckInTime
	attributes["checkOut_time"] = info.CheckOutTime
	attributes["region"] = info.GeoParams.Region.Ru
	attributes["city_or_district"] = info.GeoParams.Area.Ru
	attributes["coordinates"] = []float64{info.GeoParams.Longitude, info.GeoParams.Latitude}

	if len(info.GeoParams.MetroItems) > 0 {
		items := make([]string, 0, len(info.GeoParams.MetroItems))
		for _, item := range info.GeoParams.MetroItems {
			items = append(items, item.Label.Ru)
		}
		attributes["metro"] = items
	}

	attributes["address"] = info.GeoParams.Address
	if info.GeoParams.Remark != "" {
		attributes["remark"] = info.GeoParams.Remark
	}
	attributes["deal_type"] = DailyRent

	attributes["phoneNumber_info"] = info.Contacts.Phones
	attributes["email"] = info.Contacts.Emails

	cleanLink := info.HotelViewLink
	if idx := strings.Index(cleanLink, "?"); idx != -1 {
		cleanLink = cleanLink[:idx]
	}
	attributes["ad_link"] = cleanLink

	rooms := make([]RoomForSave, 0, len(hotelData.Rooms))
	for _, room := range hotelData.Rooms {

		ii := make([]string, 0, len(room.Amenities))
		for _, impr := range room.Amenities {
			ii = append(ii, impr.Ru)
		}

		var imageUrls []string
		for _, img := range room.Images {
			imageUrls = append(imageUrls, "https://rms.kufar.by/v1/gallery/"+img.Path)
		}

		// 3. Формируем комнату
		roomForSave := RoomForSave{
			Name:                   room.Name,
			Description:            room.Description,
			Area:                   room.Size,
			TotalPlacementsAmount:  room.Occupancy.PlacementsCount,
			AdultBedsAmount:        room.Occupancy.AdultBed,
			ExtraBedsAmount:        room.Occupancy.ExtraBed,
			ChildWithoutBedsAmount: room.Occupancy.ChildWithoutBed,
			Improvements:           ii,
			Images:                 imageUrls,
		}

		var rates []RoomRate
		for _, stay := range room.RoomStays {
			rate := RoomRate{
				RateName:              stay.RatePlan.Name,
				PlacementsDescription: stay.PlacementsString,
				MealIncluded:          stay.MealPlan.Included,
				Currency:              stay.RatePlan.Currency,
				FreeCancelEnabled:     stay.CancellationPolicy.FreeCancel,
			}

			if rate.MealIncluded {
				rate.MealPlan = stay.MealPlan.Ru
			}

			if price, err := parsePrice(stay.PriceTotal); err == nil {
				rate.PriceTotal = price
			} else {
				continue
			}

			if rate.FreeCancelEnabled {
				rate.FreeCancelDeadline = stay.CancellationPolicy.FreeCancelDeadline
			}

			if stay.CancellationPolicy.CancelPenaltyAmount != "" {
				if penalty, err := parsePrice(stay.CancellationPolicy.CancelPenaltyAmount); err == nil {
					rate.CancelPenaltyAmount = penalty
				}
			}

			rates = append(rates, rate)
		}

		roomForSave.Rates = rates
		rooms = append(rooms, roomForSave)
	}

	attributes["rooms_info"] = rooms

	lst, err := entity.NewRawListing(info.AdId, "hotel", time.Now(), attributes, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create raw listing for hotel: %w", err)
	}

	return lst, nil
}
