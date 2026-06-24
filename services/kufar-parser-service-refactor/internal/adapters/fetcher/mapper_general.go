package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"kufar-parser-service-refactor/internal/domain/entity"
	"kufar-parser-service-refactor/internal/domain/valueobject"
	"kufar-parser-service-refactor/internal/service/outgoingport"
	"reflect"
	"strconv"
	"strings"
	"time"

	"runtime/debug"
)

const (
	Sale      = "sale"
	Rent      = "rent"
	DailyRent = "daily_rent"
)


type mappingContext struct {
	adParams      map[string]apiParameter
	accParams     map[string]apiParameter
	attributes    map[string]interface{}
	labels        map[string]string
	processedKeys map[string]bool
}


func (ctx *mappingContext) set(targetKey string, sourceKey string, value interface{}) {
	if value == nil {
		return
	}

	v := reflect.ValueOf(value)

	switch v.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Chan, reflect.Func:
		if v.IsNil() {
			return
		}

	case reflect.Slice, reflect.Map:
		if v.IsNil() {
			return
		}
		if v.Len() == 0 {
			return // Игнорируем пустые слайсы и мапы
		}
	}

	ctx.attributes[targetKey] = value

	ctx.processedKeys[sourceKey] = true

	if param, ok := ctx.adParams[sourceKey]; ok && param.ParamLabel != "" {
		ctx.labels[targetKey] = param.ParamLabel
	}

	if param, ok := ctx.accParams[sourceKey]; ok && param.ParamLabel != "" {
		ctx.labels[targetKey] = param.ParamLabel
	}
}

type kufarDetailRoot struct {
	Props kufarDetailProps `json:"props"`
}

type kufarDetailProps struct {
	InitialState kufarDetailInitialState `json:"initialState"`
}

type kufarDetailInitialState struct {
	AdView    kufarAdViewContainer `json:"adView"`
	Booking   KufarBooking         `json:"booking"`
	HotelData *KufarHotelData      `json:"hotel"`
}

type KufarBooking struct {
	Reservation KufarReservation `json:"reservation"`
}

type KufarReservation struct {
	Dates        []KufarCalendarDay `json:"dates"`
	Price        *Price             `json:"price"`
	HostInfo     *HostInfo          `json:"hostInfo"`
	RentalObject *RentalObject      `json:"rentalObject"`
	PrepaidInfo  *PrepaidInfo       `json:"prepaidInfo"`
	MinPrice     *float32           `json:"minPrice"`
}

type KufarCalendarDay struct {
	Date           string       `json:"date"`           
	Status         string       `json:"status"`         // "opened" (свободно) или "booked" (занято)
	MinDaysForRent int          `json:"minDaysForRent"` // Минимальное количество ночей
	Prices         *KufarPrices `json:"prices"`
}

type KufarPrices struct {
	Settings struct {
		PriceByDay         bool `json:"priceByDay"`
		PriceByGuestNumber bool `json:"priceByGuestNumber"`
		PriceByGuestGroup  bool `json:"priceByGuestGroup"`
	} `json:"settings"`
	Days map[string]KufarDayPrice `json:"days"`	//день недели ("0" - "6")
}

type KufarDayPrice struct {
	Adults []KufarPriceTier `json:"adults"`
	Common []KufarPriceTier `json:"common"`
}

type KufarPriceTier struct {
	Min   int `json:"min"`
	Max   int `json:"max"`
	Price int `json:"price"`
}

type kufarAdViewContainer struct {
	Data kufarAdViewData `json:"data"`
}

type kufarAdViewData struct {
	Initial Initial `json:"initial"`
}

type Initial struct {
	AccountParameters []apiParameter `json:"account_parameters"`
	AdParameters      []apiParameter `json:"ad_parameters"`

	AdID    int64  `json:"ad_id"`
	AdLink  string `json:"ad_link"`
	Body    string `json:"body"`
	Subject string `json:"subject"`

	CompanyAd bool       `json:"company_ad"`
	Currency  string     `json:"currency"`
	Images    []apiImage `json:"images"`
	ListTime  time.Time  `json:"list_time"`
	PriceBYN  string     `json:"price_byn"`
	PriceUSD  string     `json:"price_usd"`
	PriceEUR  string     `json:"price_eur"`
	Type      string     `json:"type"`
}

type HostInfo struct {
	ProcessingTimeFrom *string `json:"processingTimeFrom"`
	ProcessingTimeTo   *string `json:"processingTimeTo"`
	IsOnlinePayment    *bool   `json:"isOnlinePayment"`
}

type RentalObject struct {
	CheckInTime    *string  `json:"checkInTime"`
	CheckOutTime   *string  `json:"checkOutTime"`
	IsPetAllowed   *bool    `json:"isPetAllowed"`
	PersonsMax     *int8    `json:"personsMax"`
	PaymentMethods []string `json:"paymentMethods"`
	Pledge         *float32 `json:"pledge"`
}

type Price struct {
	PrepaidAmount *float32 `json:"prepaidAmount"`
}

type PrepaidInfo struct {
	PrepaidPercents      *int8      `json:"prepaidPercents"`
	FreeCancellationDate *time.Time `json:"freeCancellationDate"`
}

type apiParameter struct {
	ParamName  string `json:"p"`
	ParamLabel string `json:"pl"`
	parameterValues
}

type parameterValues struct {
	ParamValue    interface{} `json:"v"`
	ParamAltValue interface{} `json:"vl"`
}

type apiImage struct {
	Path string `json:"path"`
}


func ToRawListing(context context.Context, jsonData string, logger outgoingport.LoggerPort) (*entity.RawListing, error) {

	var currentURL string

	defer func() {
		if r := recover(); r != nil {
			stackTrace := string(debug.Stack())
			err := fmt.Errorf("panic during parsing: %v", r)

			logger.Error(context, "Panic recovered during parsing", err, outgoingport.Fields{
				"url":   currentURL,
				"stack": stackTrace,
			})
		}
	}()

	// listing := &domain.RawListing{
	// 	Source: source,
	// }

	var resp kufarDetailRoot
	if err := json.Unmarshal([]byte(jsonData), &resp); err != nil {
		return nil, fmt.Errorf("%w: failed to unmarshal api response: %v", outgoingport.ErrDataUnprocessable, err)
	}

	if resp.Props.InitialState.HotelData != nil && resp.Props.InitialState.HotelData.HotelInfo != nil {
		currentURL = resp.Props.InitialState.HotelData.HotelInfo.HotelViewLink
		return parseHotelListing(resp.Props.InitialState.HotelData)
	}

	result := resp.Props.InitialState.AdView.Data.Initial
	currentURL = result.AdLink

	adParams := paramsToMap(result.AdParameters)
	accountParams := paramsToMap(result.AccountParameters)

	ctx := &mappingContext{
		adParams:      adParams,
		accParams:     accountParams,
		attributes:    make(map[string]interface{}),
		labels:        make(map[string]string),
		processedKeys: make(map[string]bool),
	}

	ctx.attributes["ad_link"] = result.AdLink
	ctx.attributes["is_agency"] = result.CompanyAd
	ctx.attributes["currency"] = result.Currency

	if result.Currency == "BYR" {
		ctx.attributes["currency"] = "BYN"
	} else {
		ctx.attributes["currency"] = result.Currency
	}
	
	ctx.attributes["updated_at"] = result.ListTime
	ctx.attributes["description"] = result.Body
	ctx.attributes["title"] = result.Subject

	if price, err := parsePrice(result.PriceBYN); err == nil {
		ctx.attributes["price_byn"] = price
	} else {
		return nil, fmt.Errorf("%w: could not parse required field PriceBYN: %v", outgoingport.ErrDataUnprocessable, err)
	}

	if price, err := parsePrice(result.PriceUSD); err == nil {
		ctx.attributes["price_usd"] = price
	} else {
		return nil, fmt.Errorf("%w: could not parse required field PriceUSD: %v", outgoingport.ErrDataUnprocessable, err)
	}

	if price, err := parsePrice(result.PriceEUR); err == nil {
		ctx.attributes["price_eur"] = price
	} else {
		return nil, fmt.Errorf("%w: could not parse required field PriceEUR: %v", outgoingport.ErrDataUnprocessable, err) // maybe shouldn't error
	}

	imageUrls := make([]string, 0, len(result.Images))
	for _, image := range result.Images {
		imageUrls = append(imageUrls, "https://rms5.kufar.by/v1/gallery/"+image.Path)
	}
	ctx.attributes["images"] = imageUrls

	if coords, ok := adParams["coordinates"].ParamValue.([]interface{}); ok && len(coords) == 2 {
		if lon, ok1 := coords[0].(float64); ok1 {
			if lat, ok2 := coords[1].(float64); ok2 {
				ctx.set("coordinates", "coordinates", []float64{lon, lat})
			}
		}
	}

	ctx.set("remuneration_type", "remuneration_type", adParams["remuneration_type"].ParamAltValue.(string))

	rawCity, _ := adParams["area"].ParamAltValue.(string)
	rawRegion, _ := adParams["region"].ParamAltValue.(string)

	normalizedCity := NormalizeFilterValue(rawCity) 
	normalizedRegion := NormalizeRegion(rawRegion)  

	ctx.set("region", "region", normalizedRegion)
	ctx.set("city_or_district", "area", normalizedCity)

	ctx.set("seller_name", "name", accountParams["name"].ParamValue.(string))
	ctx.set("address", "address", accountParams["address"].ParamValue.(string))
	buildSellerDetails(ctx)

	categoryVal, _ := adParams["category"].ParamValue.(float64)
	categoryID := int(categoryVal)
	ctx.processedKeys["category"] = true

	var dealType string
	if categoryID == 25010 {
		dealType = DailyRent
	} else {
		if result.Type == "sell" {
			dealType = Sale
		} else {
			dealType = Rent
		}
	}
	ctx.set("deal_type", "type", dealType)

	var category string
	switch categoryID {
	case 1010: 
		category = valueobject.Apartment

		ctx.set("rooms", "rooms", getInt8Ptr(adParams["rooms"].ParamValue))
		ctx.set("building_floors", "re_number_floors", getInt8Ptr(adParams["re_number_floors"].ParamValue))
		ctx.set("area_total", "size", getFloat64Ptr(adParams["size"].ParamValue))
		ctx.set("year_built", "year_built", getInt16Ptr(adParams["year_built"].ParamValue))
		ctx.set("floor", "floor", getInt8Ptr(adParams["floor"].ParamValue))
		ctx.set("price_per_M2", "square_meter", getFloat64Ptr(adParams["square_meter"].ParamValue))
		ctx.set("area_living", "size_living_space", getFloat64Ptr(adParams["size_living_space"].ParamValue))
		ctx.set("area_kitchen", "size_kitchen", getFloat64Ptr(adParams["size_kitchen"].ParamValue))
		ctx.set("wall_material", "house_type", NormalizeStringPtr(getStringPtr(adParams["house_type"].ParamAltValue)))
		ctx.set("balcony_type", "balcony", NormalizeStringPtr(getStringPtr(adParams["balcony"].ParamAltValue)))
		ctx.set("bathroom_type", "bathroom", NormalizeStringPtr(getStringPtr(adParams["bathroom"].ParamAltValue)))
		ctx.set("repair", "flat_repair", NormalizeStringPtr(getStringPtr(adParams["flat_repair"].ParamAltValue)))
		ctx.set("condition", "condition", NormalizeStringPtr(getStringPtr(adParams["condition"].ParamAltValue)))
		ctx.set("ceiling_height", "flat_ceiling_height", NormalizeStringPtr(getStringPtr(adParams["flat_ceiling_height"].ParamAltValue)))

	case 1020: 
		category = valueobject.House

		ctx.set("area_total", "size", getFloat64Ptr(adParams["size"].ParamValue))
		ctx.set("area_plot", "size_area", getFloat64Ptr(adParams["size_area"].ParamValue))
		ctx.set("wall_material", "wall_material", NormalizeStringPtr(getStringPtr(adParams["wall_material"].ParamAltValue)))
		ctx.set("year_built", "year_built", getInt16Ptr(adParams["year_built"].ParamValue))
		ctx.set("area_living", "size_living_space", getFloat64Ptr(adParams["size_living_space"].ParamValue))
		ctx.set("house_building_floors", "house_number_floors", getInt8Ptr(adParams["house_number_floors"].ParamValue))
		ctx.set("area_kitchen", "size_kitchen", getFloat64Ptr(adParams["size_kitchen"].ParamValue))
		ctx.set("electricity", "electricity", NormalizeStringPtr(getStringPtr(adParams["electricity"].ParamAltValue)))
		ctx.set("water", "re_water", NormalizeStringPtr(getStringPtr(adParams["re_water"].ParamAltValue)))
		ctx.set("heating", "re_heating", NormalizeStringPtr(getStringPtr(adParams["re_heating"].ParamAltValue)))
		ctx.set("sewage", "re_sewage", NormalizeStringPtr(getStringPtr(adParams["re_sewage"].ParamAltValue)))
		ctx.set("roof_material", "house_roof_material", NormalizeStringPtr(getStringPtr(adParams["house_roof_material"].ParamAltValue)))
		ctx.set("house_gas", "house_gaz", NormalizeStringPtr(getStringPtr(adParams["house_gaz"].ParamAltValue)))
		ctx.set("gas", "gaz", NormalizeStringPtr(getStringPtr(adParams["gaz"].ParamAltValue)))
		ctx.set("rooms", "rooms", getInt8Ptr(adParams["rooms"].ParamValue))
		ctx.set("house_type_for_sell", "house_type_for_sell", NormalizeStringPtr(getStringPtr(adParams["house_type_for_sell"].ParamAltValue)))
		ctx.set("house_rent_rooms", "house_rent_rooms", getInt8Ptr(adParams["house_rent_rooms"].ParamValue))
		ctx.set("house_type_for_rent", "house_type_for_rent", NormalizeStringPtr(getStringPtr(adParams["house_type_for_rent"].ParamAltValue)))
		ctx.set("condition", "condition", NormalizeStringPtr(getStringPtr(adParams["condition"].ParamAltValue)))
		ctx.set("re_garden_community", "re_garden_community", NormalizeStringPtr(getStringPtr(adParams["re_garden_community"].ParamAltValue)))
		ctx.set("ceiling_height", "flat_ceiling_height", NormalizeStringPtr(getStringPtr(adParams["flat_ceiling_height"].ParamAltValue)))

		if val := getStringPtr(adParams["house_readiness"].ParamAltValue); val != nil {
			s := strings.ReplaceAll(*val, "%", "")
			s = strings.TrimSpace(s)
			ctx.set("completion_percent", "house_readiness", getInt8Ptr(s))
		}

	case 1030: 
		category = valueobject.GarageAndParking

		ctx.set("property_type", "property_type", NormalizeStringPtr(getStringPtr(adParams["property_type"].ParamAltValue)))
		ctx.set("parking_places", "garage_parking_place", getInt16Ptr(adParams["garage_parking_place"].ParamValue))
		ctx.set("area_total", "size", getFloat64Ptr(adParams["size"].ParamValue))
		ctx.set("improvements", "garage_improvements", getStringSlice(adParams["garage_improvements"].ParamAltValue))
		ctx.set("heating", "re_heating", NormalizeStringPtr(getStringPtr(adParams["re_heating"].ParamAltValue)))
		ctx.set("parking_type", "garage_parking_type", NormalizeStringPtr(getStringPtr(adParams["garage_parking_type"].ParamAltValue)))
		ctx.set("ceiling_height", "flat_ceiling_height", NormalizeStringPtr(getStringPtr(adParams["flat_ceiling_height"].ParamAltValue)))

	case 1040: 
		category = valueobject.Room

		ctx.set("rooms_total", "rooms", getInt16Ptr(adParams["rooms"].ParamValue))
		ctx.set("rental_rooms", "rental_rooms", getInt16Ptr(adParams["rental_rooms"].ParamValue))
		ctx.set("condition", "condition", NormalizeStringPtr(getStringPtr(adParams["condition"].ParamAltValue)))
		ctx.set("bathroom_type", "bathroom", NormalizeStringPtr(getStringPtr(adParams["bathroom"].ParamAltValue)))
		ctx.set("floor", "floor", getInt16Ptr(adParams["floor"].ParamValue))
		ctx.set("area_total", "size", getFloat64Ptr(adParams["size"].ParamValue))
		ctx.set("building_floors", "re_number_floors", getInt16Ptr(adParams["re_number_floors"].ParamValue))
		ctx.set("rental_type", "rental_type", NormalizeStringPtr(getStringPtr(adParams["rental_type"].ParamAltValue)))
		ctx.set("area_living", "size_living_space", getFloat64Ptr(adParams["size_living_space"].ParamValue))
		ctx.set("repair", "flat_repair", NormalizeStringPtr(getStringPtr(adParams["flat_repair"].ParamAltValue)))
		ctx.set("area_kitchen", "size_kitchen", getFloat64Ptr(adParams["size_kitchen"].ParamValue))
		ctx.set("kitchen_items", "flat_kitchen", getStringSlice(adParams["flat_kitchen"].ParamAltValue))
		ctx.set("bath_items", "flat_bath", getStringSlice(adParams["flat_bath"].ParamAltValue))
		ctx.set("flat_rent_for_whom", "flat_rent_for_whom", getStringSlice(adParams["flat_rent_for_whom"].ParamAltValue))
		ctx.set("flat_windows_side", "flat_windows_side", getStringSlice(adParams["flat_windows_side"].ParamAltValue))
		ctx.set("year_built", "year_built", getInt16Ptr(adParams["year_built"].ParamValue))
		ctx.set("wall_material", "house_type", NormalizeStringPtr(getStringPtr(adParams["house_type"].ParamAltValue)))
		ctx.set("flat_improvement", "flat_improvement", getStringSlice(adParams["flat_improvement"].ParamAltValue))
		ctx.set("room_type", "room_type", NormalizeStringPtr(getStringPtr(adParams["room_type"].ParamAltValue)))
		ctx.set("re_contract", "re_contract", NormalizeStringPtr(getStringPtr(adParams["re_contract"].ParamValue)))
		ctx.set("flat_building_improvements", "flat_building_improvements", getStringSlice(adParams["flat_building_improvements"].ParamAltValue))
		ctx.set("is_balcony", "is_balcony", NormalizeStringPtr(getStringPtr(adParams["is_balcony"].ParamAltValue)))
		ctx.set("is_furniture", "is_furniture", NormalizeStringPtr(getStringPtr(adParams["is_furniture"].ParamAltValue)))

	case 1050: 
		category = valueobject.Commercial

		ctx.set("area_total", "size", getFloat64Ptr(adParams["size"].ParamValue))
		ctx.set("property_type", "property_type", NormalizeStringPtr(getStringPtr(adParams["property_type"].ParamAltValue)))
		ctx.set("price_per_M2", "square_meter", getFloat64Ptr(adParams["square_meter"].ParamValue))
		ctx.set("floor", "floor", getInt8Ptr(adParams["floor"].ParamValue))
		ctx.set("building_floors", "re_number_floors", getInt8Ptr(adParams["re_number_floors"].ParamValue))
		ctx.set("improvements", "commercial_improvements", NormalizeStringSlice(getStringSlice(adParams["commercial_improvements"].ParamAltValue)))
		ctx.set("repair", "commercial_repair", NormalizeStringPtr(getStringPtr(adParams["commercial_repair"].ParamAltValue)))
		ctx.set("building_location", "commercial_building", NormalizeStringPtr(getStringPtr(adParams["commercial_building"].ParamAltValue)))
		ctx.set("rent_type", "commercial_rent_type", NormalizeStringPtr(getStringPtr(adParams["commercial_rent_type"].ParamAltValue)))
		ctx.set("commercial_rooms", "commercial_rooms", getInt8Ptr(adParams["commercial_rooms"].ParamValue))
		ctx.set("condition", "condition", NormalizeStringPtr(getStringPtr(adParams["condition"].ParamAltValue)))

	case 1080: 
		category = valueobject.Plot

		ctx.set("area_plot", "size_area", getFloat64Ptr(adParams["size_area"].ParamValue))
		ctx.set("re_property_rights", "re_property_rights", NormalizeStringPtr(getStringPtr(adParams["re_property_rights"].ParamAltValue)))
		ctx.set("electricity", "re_electricity", NormalizeStringPtr(getStringPtr(adParams["re_electricity"].ParamAltValue)))
		ctx.set("water", "re_water", NormalizeStringPtr(getStringPtr(adParams["re_water"].ParamAltValue)))
		ctx.set("gas", "re_gaz", NormalizeStringPtr(getStringPtr(adParams["re_gaz"].ParamAltValue)))
		ctx.set("re_contract", "re_contract", NormalizeStringPtr(getStringPtr(adParams["re_contract"].ParamValue)))
		ctx.set("sewage", "re_sewage", NormalizeStringPtr(getStringPtr(adParams["re_sewage"].ParamAltValue)))
		ctx.set("has_outbuildings", "re_outbuildings", getBoolPtr(adParams["re_outbuildings"].ParamValue))
		ctx.set("outbuildings_type", "re_outbuildings_type", getStringSlice(adParams["re_outbuildings_type"].ParamAltValue))
		ctx.set("re_garden_community", "re_garden_community", NormalizeStringPtr(getStringPtr(adParams["re_garden_community"].ParamAltValue)))

	case 1120: 
		category = valueobject.NewBuilding

		ctx.set("deadline", "new_buildings_year_built", NormalizeStringPtr(getStringPtr(adParams["new_buildings_year_built"].ParamAltValue)))
		ctx.set("room_options", "new_buildings_rooms", getInt16Slice(adParams["new_buildings_rooms"].ParamValue))
		ctx.set("builder", "new_buildings_builder", NormalizeStringPtr(getStringPtr(adParams["new_buildings_builder"].ParamAltValue)))
		ctx.set("share_participation", "new_buildings_share_participation", getBoolPtr(adParams["new_buildings_share_participation"].ParamValue))
		ctx.set("floor_options", "new_buildings_number_floors", getInt16Slice(adParams["new_buildings_number_floors"].ParamValue))
		ctx.set("wall_material", "house_type", NormalizeStringPtr(getStringPtr(adParams["house_type"].ParamAltValue)))
		ctx.set("ceiling_height", "flat_ceiling_height", NormalizeStringPtr(getStringPtr(adParams["flat_ceiling_height"].ParamAltValue)))
		ctx.set("layout_options", "new_buildings_view", getStringSlice(adParams["new_buildings_view"].ParamAltValue))
		ctx.set("with_finishing", "new_buildings_finishing", getBoolPtr(adParams["new_buildings_finishing"].ParamValue))

	case 25010:

		bkbt := getInt8Ptr(adParams["booking_building_type"].ParamValue)
		bkat := getInt8Ptr(adParams["booking_accommodation_type"].ParamValue)

		if bkbt == nil || bkat == nil {
			category = valueobject.Unknown
		} else {
			switch *bkbt {
			case HotelsBkbt:
				category = valueobject.Hotel
			case ApartmentBkbt:
				if *bkat == Room {
					category = valueobject.Room
				} else {
					category = valueobject.Apartment
				}
			case HouseBkbt:
				if *bkat == Room {
					category = valueobject.Room
				} else {
					category = valueobject.House
				}
			case AgroestateBkbt:
				category = valueobject.House
			}
		}

		hostInfo := resp.Props.InitialState.Booking.Reservation.HostInfo
		rentalObject := resp.Props.InitialState.Booking.Reservation.RentalObject
		price := resp.Props.InitialState.Booking.Reservation.Price
		prepaidInfo := resp.Props.InitialState.Booking.Reservation.PrepaidInfo

		if hostInfo != nil {
			ctx.set("processing_time_from", "processingTimeFrom", hostInfo.ProcessingTimeFrom)
			ctx.set("processing_time_to", "ProcessingTimeTo", hostInfo.ProcessingTimeTo)
			ctx.set("is_online_payment", "IsOnlinePayment", hostInfo.IsOnlinePayment)
		}

		if rentalObject != nil {
			ctx.set("check_in_time", "checkInTime", rentalObject.CheckInTime)
			ctx.set("check_out_time", "checkOutTime", rentalObject.CheckOutTime)
			ctx.set("is_pet_allowed", "isPetAllowed", rentalObject.IsPetAllowed)
			ctx.set("persons_max", "personsMax", rentalObject.PersonsMax)
			ctx.set("payment_methods", "paymentMethods", rentalObject.PaymentMethods)
			ctx.set("pledge", "pledge", rentalObject.Pledge)
		}

		if price != nil {
			ctx.set("prepaid_amount", "prepaidAmount", price.PrepaidAmount)
		}

		if prepaidInfo != nil {
			ctx.set("prepaid_percents", "prepaidPercents", prepaidInfo.PrepaidPercents)
			ctx.set("free_cancellation_date", "freeCancellationDate", prepaidInfo.FreeCancellationDate)
		}

		ctx.set("booking_accommodation_type", "booking_accommodation_type", NormalizeStringPtr(getStringPtr(adParams["booking_accommodation_type"].ParamAltValue)))
		ctx.set("booking_building_type", "booking_building_type", NormalizeStringPtr(getStringPtr(adParams["booking_building_type"].ParamAltValue)))
		ctx.set("booking_type_house", "booking_type_house", NormalizeStringPtr(getStringPtr(adParams["booking_type_house"].ParamAltValue)))
		ctx.set("booking_enabled", "booking_enabled", getBoolPtr(adParams["booking_enabled"].ParamValue))
		ctx.set("booking_parking", "booking_parking", getStringSlice(adParams["booking_parking"].ParamAltValue))
		ctx.set("flat_rent_terms", "flat_rent_terms", getStringSlice(adParams["flat_rent_terms"].ParamAltValue))
		ctx.set("floor", "floor", getInt8Ptr(adParams["floor"].ParamValue))
		ctx.set("metro", "metro", getStringSlice(adParams["metro"].ParamAltValue))
		ctx.set("re_double_beds", "re_double_beds", getStringPtr(adParams["re_double_beds"].ParamAltValue))
		ctx.set("re_single_beds", "re_single_beds", getStringPtr(adParams["re_single_beds"].ParamAltValue))
		ctx.set("rooms", "rooms", getInt8Ptr(adParams["rooms"].ParamValue))
		ctx.set("area_total", "size", getFloat64Ptr(adParams["size"].ParamValue))
		ctx.set("area_plot", "size_area", getFloat64Ptr(adParams["size_area"].ParamValue))

		dates := resp.Props.InitialState.Booking.Reservation.Dates
		var checkIn, checkOut string
		var totalPrice float64

		todayStr := time.Now().Format("2006-01-02")
		// Удобно создать мапу для быстрого доступа к дням по дате
		daysMap := make(map[string]KufarCalendarDay)
		for _, day := range dates {
			daysMap[day.Date] = day
		}

		foundWindow := false
		for i := 0; i < len(dates); i++ {
			day := dates[i]

			// 1. Пропускаем даты в прошлом
			if day.Date < todayStr {
				continue
			}
			
			// 2. Проверяем, можно ли начать бронь в этот день
			if day.Status == "opened" {
				minDays := day.MinDaysForRent
				if minDays <= 0 {
					minDays = 1
				}

				// 3. Проверяем, что все дни внутри minDays тоже "opened"
				if i+minDays > len(dates) {
					continue // Недостаточно дней в календаре для этой брони
				}

				allDaysOpened := true
				tempTotalPrice := 0.0

				for j := i; j < i+minDays; j++ {
					currentDay := dates[j]
					if currentDay.Status != "opened" {
						allDaysOpened = false
						break
					}

					// Считаем цену для этой конкретной ночи внутри цепочки
					weekdayStr := strconv.Itoa(int(getDayOfWeek(currentDay.Date))) // Нужен хелпер для дня недели

					var nightPrice float64
					if currentDay.Prices != nil {
						if dayPriceInfo, ok := currentDay.Prices.Days[weekdayStr]; ok {
							var targetArray []KufarPriceTier
							if currentDay.Prices.Settings.PriceByGuestGroup {
								targetArray = dayPriceInfo.Adults
							} else {
								targetArray = dayPriceInfo.Common
							}

							for _, tier := range targetArray {
								if tier.Min <= 1 && tier.Max >= 1 {
									nightPrice = float64(tier.Price) / 100.0
									break
								}
							}
						}
					}
					tempTotalPrice += nightPrice
				}

				// 4. Если вся цепочка свободна — фиксируем данные
				if allDaysOpened {
					checkIn = day.Date
					// Дата выезда — это дата следующего дня после последней ночи
					parsedIn, err := time.Parse("2006-01-02", checkIn)
					if err != nil {
						continue // если формат даты сломался
					}
					checkOut = parsedIn.AddDate(0, 0, minDays).Format("2006-01-02")
					
					totalPrice = tempTotalPrice
					ctx.attributes["min_days_for_rent"] = minDays
					foundWindow = true
					break
				}
			}
		}

		if foundWindow {
			ctx.attributes["available_check_in_date"] = checkIn
			ctx.attributes["available_check_out_date"] = checkOut
			ctx.attributes["price_total_for_min_days"] = totalPrice
		} else {
			// Если весь календарь "booked" (занят на полтора года вперед)
			ctx.attributes["is_fully_booked"] = true
		}

	default:
		logger.Warn(context, "Unknown category received from Kufar API", outgoingport.Fields{
			"category_id": categoryID,
			"ad_id":       result.AdID,
		})
	}

	
	getRemainingParams(ctx)

	lst, err := entity.NewRawListing(strconv.FormatInt(result.AdID, 10), category, 
			time.Now(), ctx.attributes, ctx.labels)
	if err != nil {
		return nil, fmt.Errorf("failed to create raw listing for %s: %w", category, err)
	}

	return lst, nil
}

func getDayOfWeek(dateStr string) time.Weekday {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return 0
	}
	return t.Weekday()
}

// хелперы
func buildSellerDetails(ctx *mappingContext) {

	for key, values := range ctx.accParams {
		if ctx.processedKeys[key] {
			continue
		}

		val := getStringPtr(values.ParamValue)
		if val != nil {
			ctx.set(key, key, *val)
		}
	}

}

// getRemainingParams принимает оригинальный срез параметров и список ключей,
// которые нужно исключить, потому что мы их уже обработали
func getRemainingParams(ctx *mappingContext) {

	for key, values := range ctx.adParams {

		if ctx.processedKeys[key] {
			continue
		}

		switch key {
		case "safedeal_enabled", "delivery_enabled", "b2c_availability", "re_object_checked", "multiregion_enabled",
			"multiregion_regions", "address_tags_yandex", "booking_calendar":
			continue
		case "flat_building_improvements", "flat_windows_side", "flat_kitchen", "flat_bath",
			"flat_improvement", "flat_rent_for_whom",
			"house_sell_area", "house_improvements", "house_rent_area", "house_rent_near_area", "house_rent_services":
			ctx.set(key, key, getStringSlice(values.ParamAltValue))

		case "flat_ceiling_height", "flat_rent_prepayment", "new_buildings_apartment_complex",
			"re_property_rights", "house_roof_material_type", "house_readiness",
			"commercial_pavilions_type", "commercial_services_type",
			"re_special_purpose", "condition", "commercial_partly_sell", "commercial_rent_workplace":
			ctx.set(key, key, values.ParamAltValue.(string))

		case "trademark", "content_video", "re_contract":
			ctx.set(key, key, values.ParamValue.(string))

		case "possible_exchange", "flat_new_building", "flat_open_room", "studio",
			"installment_pro", "re_auction_sale", "re_hot_water", "commercial_legal_address",
			"re_business_trip", "re_contactless_check_in", "re_instant_approval", "re_payment_online", "re_superhost":
			ctx.set(key, key, values.ParamValue.(bool))

		case "flat_furnished":
			val, _ := values.ParamValue.(bool)
			val_contr := !val
			ctx.set(key, key, val_contr)

		case "flat_rent_couchettes", "flat_storeys", "house_rent_couchettes":
			val, _ := values.ParamValue.(string)
			parsed_val, _ := strconv.ParseInt(val, 10, 64)
			ctx.set(key, key, parsed_val)

		case "size_snb", "re_outbuildings_size":
			ctx.set(key, key, values.ParamValue.(float64))

		default:

			if alt, ok := values.ParamAltValue.(string); ok && alt != "" {
				ctx.set(key, key, alt)
			} else if slice, ok := values.ParamAltValue.([]interface{}); ok {
				ctx.set(key, key, getStringSlice(slice))
			} else if values.ParamValue != nil {
				ctx.set(key, key, values.ParamValue)
			}

		}
	}

}