package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"runtime/debug"
	"strconv"
	"time"

	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/domain/valueobject"
	"realt-parser-service-refactor/internal/service/outgoingport"
)

// --- Структуры для парсинга __NEXT_DATA__ ---

type NextData struct {
	Props Props `json:"props"`
}

type Props struct {
	PageProps PageProps `json:"pageProps"`
}

type PageProps struct {
	// В старой версии здесь было InitialState -> ObjectView -> Object
	// В новой версии Object находится сразу здесь
	Object *PropertiesObject `json:"object"`

	// Если вы хотите поддерживать и старый формат (на всякий случай),
	// можно оставить поле InitialState, но сделать его указателем,
	// чтобы оно не ломало парсинг, если его нет.
	InitialState *InitialState              `json:"initialState"`
	ApolloState  map[string]json.RawMessage `json:"apolloState"`

	ObjectViewConfig *struct{
		SeoData struct {
			SeoTitle string `json:"seoTitle"`
		} `json:"seoData"`
	} `json:"objectViewConfig"`
}


type InitialState struct {
	ObjectView ObjectView `json:"objectView"`
}

type ObjectView struct {
	Object PropertiesObject `json:"object"`
}

type PriceHistoryItem struct {
	PriceCurrency int `json:"priceCurrency"`
}

type Agency struct {
	Uuid                *string     `json:"uuid"`
	Title               *string     `json:"title"`
	UNP                 *int64      `json:"unp"`
	License             *string     `json:"license"`
	Licensor            interface{} `json:"licensor"`
	LicensorDescription *string     `json:"licensorDescription"`
	LicenseData         *DateOnly   `json:"licenseData,omitempty"`
}

type Agent struct {
	FirstName  *string `json:"firstName"`
	LastName   *string `json:"lastName"`
	Email      *string `json:"email"`
	Occupation *string `json:"occupation"`
}

type PriceRates struct {
	USD float64 `json:"840"` // Цена в USD (код 840)
	BYN float64 `json:"933"` // Цена в BYN (код 933) 112 это старый
	RUB float64 `json:"643"` // Цена в RUB (код 643)
	EUR float64 `json:"978"` // Цена в RUB (код 978)
}

// PriceResult - структура для возврата результата из хелпера.
type PriceResult struct {
	BYN float64
	USD float64
	EUR float64
}

var currencyCodeToStr = map[int]string{
	840: "USD",
	933: "BYN",
	643: "RUB",
	978: "EUR",
}

type MetroInfo struct {
	StationName   *string `json:"stationName"`
	LineName      *string `json:"lineName"`
	MetroTime     *int8   `json:"metroTime"`     // Время в пути в минутах
	MetroTimeType *int8   `json:"metroTimeType"` // Тип пути: "пешком" или "на транспорте"
}

type EstateDev struct {
	Title         *string `json:"title,omitempty"`
	OfficialTitle *string `json:"officialTitle,omitempty"`
	UNP           *int64  `json:"unp,omitempty"` // В отчете это строка, проверьте
	Email         *string `json:"email,omitempty"`
	WebSite       *string `json:"webSite,omitempty"`
	WorkingHours  *string `json:"workingHours,omitempty"`
	License       *string `json:"license,omitempty"`
}

func (ed *EstateDev) IsEmpty() bool {
	return ed.Title == nil && ed.OfficialTitle == nil && ed.UNP == nil && ed.Email == nil && ed.WebSite == nil &&
		ed.WorkingHours == nil && ed.License == nil
}

type AgencyContract struct {
	Contract   *string   `json:"contract,omitempty"`
	DateOpened *DateOnly `json:"dtOpened,omitempty"`
	DateClosed *DateOnly `json:"dtClosed,omitempty"`
}

func (ac *AgencyContract) IsEmpty() bool {
	return ac.Contract == nil && ac.DateOpened == nil && ac.DateClosed == nil
}

type CompanyContract struct {
	Contract   *string   `json:"contract,omitempty"`
	DateOpened *DateOnly `json:"dtOpened,omitempty"`
	DateClosed *DateOnly `json:"dtClosed,omitempty"`
}

func (cc *CompanyContract) IsEmpty() bool {
	return cc.Contract == nil && cc.DateOpened == nil && cc.DateClosed == nil
}

type CompanyInfo struct {
	License       *string `json:"license,omitempty"`
	OfficialTitle *string `json:"officialTitle,omitempty"`
	PathSegment   *string `json:"pathSegment,omitempty"`
	Title         *string `json:"title,omitempty"`
	Unp           *int64  `json:"unp,omitempty"`
}

func (ci *CompanyInfo) IsEmpty() bool {
	return ci.License == nil && ci.OfficialTitle == nil && ci.Title == nil && ci.Unp == nil
}

type PropertiesObject struct {
	Agency              *Agency            `json:"agency"`
	Slides              []string           `json:"slides"` // Ссылки на фото
	PriceRates          *PriceRates        `json:"priceRates"`
	PriceRatesPerM2     *PriceRates        `json:"priceRatesPerM2"`
	PriceRatesPerPerson *PriceRates        `json:"priceRatesPerPerson"`
	PriceRatesPerM2Max  *PriceRates        `json:"priceRatesPerM2Max"`
	PriceRatesMin       *PriceRates        `json:"priceRatesMin"`
	PriceRatesMax       *PriceRates        `json:"priceRatesMax"`
	PriceRatesEx        *PriceRates        `json:"priceRatesEx"`
	PriceRatesPerM2Ex   *PriceRates        `json:"priceRatesPerM2Ex"`
	PriceHistory        []PriceHistoryItem `json:"normalizedPriceHistory"`

	CompanyInfo *CompanyInfo `json:"companyInfo"`

	Uuid                 string    `json:"uuid"`
	Code                 int64     `json:"code"`
	Category             int       `json:"category"`
	IsObjectInRealtyDeal *bool     `json:"isObjectInRealtyDeal"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
	Prepayment           *string   `json:"prepayment"`
	LeasePeriod          *string   `json:"leasePeriod"`
	TermOfLease          *string   `json:"termOfLease"`
	Seller               *string   `json:"seller"`
	StateRegionUuid      *string   `json:"stateRegionUuid"`
	StateRegionName      *string   `json:"stateRegionName"`
	StateDistrictUuid    *string   `json:"stateDistrictUuid"`
	StateDistrictName    *string   `json:"stateDistrictName"`
	TownUuid             *string   `json:"townUuid"`
	TownName             *string   `json:"townName"`
	TownType             *int8     `json:"townType"`

	TownDistrictUuid    *string `json:"townDistrictUuid"`
	TownDistrictName    *string `json:"townDistrictName"`
	TownSubDistrictUuid *string `json:"townSubDistrictUuid"`
	TownSubDistrictName *string `json:"townSubDistrictName"`
	StreetUuid          *string `json:"streetUuid"`
	StreetName          *string `json:"streetName"`
	HouseNumber         *int    `json:"houseNumber"`
	BuildingNumber      *string `json:"buildingNumber"`
	Address             string  `json:"address"`

	MetroLineUuid *string `json:"metroLineUuid"`
	// MetroLineId		*int8	`json:"metroLineId"`
	MetroLineName       *string     `json:"metroLineName"`
	MetroStationUuid    *string     `json:"metroStationUuid"`
	MetroStationName    *string     `json:"metroStationName"`
	MetroTime           *int8       `json:"metroTime"`
	MetroTimeType       *int8       `json:"metroTimeType"`
	YearBuilt           *int16      `json:"buildingYear"`
	OverhaulYear        *int16      `json:"overhaulYear"`
	TotalArea           *float64    `json:"areaTotal"`
	LivingSpaceArea     *float64    `json:"areaLiving"`
	KitchenArea         *float64    `json:"areaKitchen"`
	AreaSnb             *float64    `json:"areaSnb"`
	AreaBalcony         *float64    `json:"areaBalcony"`
	AreaMax             *float64    `json:"areaMax"`
	AreaMin             *float64    `json:"areaMin"`
	RoomsAmount         *int8       `json:"rooms"`
	SeparateRooms       *int8       `json:"separateRooms"`
	BuildingFloors      *int8       `json:"storeys"`
	FloorNumber         *int8       `json:"storey"`
	StoreyType          interface{} `json:"storeyType"`
	HasFurniture        *bool       `json:"furniture"`
	BathroomType        *string     `json:"toilet"`
	BalconyType         *string     `json:"balconyType"`
	HouseType           *string     `json:"houseType"`
	BuildingFloorsHouse *int8       `json:"levels"`
	Title               *string     `json:"title"`
	Headline            *string     `json:"headline"`
	Description         *string     `json:"description"`
	ContactName         *string     `json:"contactName"`
	// если нету ContactName и Agency, взять значение из Seller
	ContactPhones        []string         `json:"contactPhones"` // всегда
	Appliances           []string         `json:"appliances"`
	Coordinates          []float64        `json:"location"`
	StatusNewYear        *string          `json:"statusNewYear"`
	Agent                *Agent           `json:"agent"`
	IsPriceHaggle        *bool            `json:"priceHaggle"`
	SelsovetUuid         *string          `json:"selsovetUuid"`
	SelsovetName         *string          `json:"selsovetName"`
	DirectionUuid        *string          `json:"directionUuid"`
	DirectionName        *string          `json:"directionName"`
	FloorType            *string          `json:"floorType"`
	HasGarage            *bool            `json:"garage"`
	HasParkingPlace      *bool            `json:"parkingPlace"`
	ParkingPlaces        *int8            `json:"parkingPlaces"`
	NearestMetroStations []MetroInfo      `json:"nearestMetroStations"`
	ContactEmail         *string          `json:"contactEmail"` // часто
	Layout               *string          `json:"layout"`
	Neighbors            *string          `json:"neighbors"`
	NumberOfBeds         *string          `json:"numberOfBeds"`
	HousingRent          *string          `json:"housingRent"`
	TermsOfSale          *string          `json:"termsOfSale"`
	Owner                *string          `json:"owner"`
	ExchangeComments     interface{}      `json:"exchangeComments"`
	InventoryNumber      *string          `json:"inventoryNumber"`
	CeilingHeight        *float64         `json:"ceilingHeight"`
	NewBuildComplexTitle *string          `json:"newBuildComplexTitle"`
	PropertyType         *string          `json:"objectType"` // "дом", "коттедж" и т.д.
	PlotArea             *float64         `json:"areaLand"`
	WallMaterial         *string          `json:"wallMaterial"`
	RoofMaterial         *string          `json:"roofMaterial"`
	BuildingX            *float64         `json:"buildingX"`
	BuildingY            *float64         `json:"buildingY"`
	Heating              *string          `json:"heating"`
	Gaz                  *string          `json:"gas"` // В Realt пишется "gas"
	CompletionPercent    *int8            `json:"completionPercent"`
	Water                *string          `json:"water"`
	Sewage               *string          `json:"sewerage"`
	Electricity          *string          `json:"electricity"` // В Realt это строка ("есть")
	IsAuction            *bool            `json:"isAuction"`
	Privatization        *string          `json:"privatization"` // В Realt это строка ("есть")
	IsNewBuild           *bool            `json:"isNewBuild"`
	HasBath              *bool            `json:"bath"`
	HasFireplace         *bool            `json:"fireplace"`
	Phone                *string          `json:"phone"` // В Realt это строка ("есть")
	AgencyContract       *AgencyContract  `json:"agencyContract"`
	CompanyContract      *CompanyContract `json:"companyContract"`
	Infrastructure       []string         `json:"infrastructure"`
	MaxCapacity          *int16           `json:"maxCapacity"`
	Equipment            []string         `json:"equipment"`
	Daylight             *string          `json:"daylight"`
	ProvidesLegalAddress *bool            `json:"legalAddress"`
	Phones               *string          `json:"phones"`
	Nds                  *string          `json:"nds"`
	Facilities           *string          `json:"facilities"`
	Portion              *float64         `json:"portion"`
	PortionText          *string          `json:"portionText"`
	HasSignaling         *bool            `json:"signaling"`
	HasVideoIntercom     *bool            `json:"videoIntercom"`
	IsFencedTerritory    *bool            `json:"fencedTerritory"`
	BuildingState        []string         `json:"buildingState"`
	Place                []string         `json:"place"`
	Class                []string         `json:"class"`
	CommercialRoomsMin   *int8            `json:"commercialRoomsMin"`
	CommercialRoomsMax   *int8            `json:"commercialRoomsMax"`
	ElectricityPowerV2   *float32         `json:"electricityPowerV2"`
	Terms                *string          `json:"terms"`
	StoreysMin           *int8            `json:"storeysMin"`
	StoreysMax           *int8            `json:"storeysMax"`
	GroundAreaMin        interface{}      `json:"groundAreaMin"`
	GroundAreaMax        interface{}      `json:"groundAreaMax"`
	WebSite              *string          `json:"webSite"`
	AvailableQuarter     *int8            `json:"availableQuarter"`
	AvailableAlready     *bool            `json:"availableAlready"`
	AvailableText        *string          `json:"availableText"`
	AvailableYear        *int16           `json:"availableYear"`
	FirstPayment         *int             `json:"firstPayment"`
	EstateDev            *EstateDev       `json:"estateDev"`
	BenefitCredit        *bool            `json:"benefitCredit"`
	ExtraInfo            []string         `json:"extraInfo"`
	IsSellingCompleted   *bool            `json:"isSellingCompleted"`
	PlaceTypes           []string         `json:"placeTypes"`
	RepairState          *string          `json:"repairState"`
	Tour3d               *string          `json:"tour3d"`
	Tour3dPreview        *string          `json:"tour3dPreview"`
	Views                []string         `json:"view"`
	// ViewsCount	*int8    `json:"viewsCount"`
	// CommunicationMethod	*int8    `json:"communicationMethod"`
	// LegalStatus	*int8    `json:"legalStatus"`
	Surname    *string `json:"surname"`
	Name       *string `json:"name"`
	Patronymic *string `json:"patronymic"`
	Unp        *string `json:"unp"`

	TownCat                         *int8 //!!!!!!!!!!!!!!!!!!!
	Video                           *string
	BookingObjectDescription        *string
	BookingObjectSubTypeDescription *string
	BookingObject                   *int8
	Beds                            *int8
	IsolateRooms                    *string
	Elevator                        *bool
	Kitchen                         *string
	RepairYear                      *int16
	SleepingPlaces                  []sleepingPlace
	BasicFacilities                 []string
	Accessibility                   []string
	ForChildren                     []string
	IndoorEntertainment             []string
	NearbyInfrastructureAndLeisure  []string
	KitchenEquipment                []string
	WindowView                      []string
	YardEquipment                   []string
	CountBathroomWithToilet         *int8
	CountBathroomWithoutToilet      *int8
	CountSeparateToilet             *int8
	BathroomFacilities              []string
	ChildrenAllowed                 *bool
	PetsAllowed                     *bool
	SmokingAllowed                  *bool
	PartiesAllowed                  *bool
	ReportingDocumentsProvided      *bool
	InfantsAllowed                  *bool
	Children2to12Allowed            *bool
	Teens13to17Allowed              *bool
	Parking                         *apolloParking
}

type mappingContext struct {
	attributes map[string]interface{}
	labels     map[string]string
}

func (ctx *mappingContext) set(targetKey string, sourceKey string, value interface{}) {
	if value == nil {
		return
	}
	// Защита от типизированных nil (как мы обсуждали ранее)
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

	if sourceKey != "" {
		if label, exists := DictionaryRealt[sourceKey]; exists {
			ctx.labels[targetKey] = label
		}
	}
}

const (
	USD = 840
	BYN = 933
	EUR = 978
	RUB = 643
)

const (
	Sale      = "sale"
	Rent      = "rent"
	DailyRent = "daily_rent"
)

const hotelPropertyType = "гостиница"

var townTypeMap = map[int8]string{
	0:  "агрогородок",
	1:  "город",
	2:  "городской поселок",
	3:  "деревня",
	4:  "курортный поселок",
	5:  "поселок",
	6:  "рабочий поселок",
	7:  "садовое товарищество",
	9:  "сельский населенный пункт",
	10: "хутор",
}

var metroTimeTypeMap = map[int8]string{
	1: "Пешком",
	2: "На транспорте",
}

// DictionaryRealt - карта соответствия ключей API и человекочитаемых названий
var DictionaryRealt = map[string]string{
	"storeys":                 "этажность",
	"nds":                     "НДС",
	"legalAddress":            "Юридический адрес",
	"phones":                  "Количество телефонов",
	"daylight":                "Естественное освещение",
	"statusNewYear":           "На Новый год",
	"maxCapacity":             "Вместимость человек",
	"phone":                   "Телефон",
	"fireplace":               "Камин",
	"bath":                    "Баня",
	"isNewBuild":              "Новостройка",
	"privatization":           "Статус земли", // Важно: для домов это статус участка (частная/пожизненная)
	"isAuction":               "Аукцион",
	"electricity":             "Электроснабжение",
	"electricityPowerV2":      "Электрическая мощность",
	"light":                   "Свет", // нет
	"sewerage":                "Канализация",
	"sewerageCommercial":      "Санузел", // нет
	"water":                   "Вода",
	"completionPercent":       "Процент готовности",
	"gas":                     "Газ",
	"gasSupply":               "Газоснабжение", // нет
	"heating":                 "Отопление",
	"wallMaterial":            "Материал стен",
	"roofMaterial":            "Материал крыши",
	"buildingX":               "Ширина дома",
	"developmentX":            "Ширина застройки", // нет
	"buildingY":               "Длина дома",
	"developmentY":            "Длина застройки", // нет
	"rooms":                   "Количество комнат",
	"storeyType":              "Вид этажа", // Например: мансардный, цокольный
	"houseType":               "Тип дома",
	"areaLand":                "Площадь участка",
	"areaTotal":               "Общая площадь",
	"areaLiving":              "Жилая площадь",
	"areaKitchen":             "Площадь кухни",
	"areaMin":                 "Минимальная общая площадь",
	"areaMax":                 "Максимальная общая площадь",
	"areaSnb":                 "Площадь по СНБ", // С учетом лоджий/балконов
	"balcony":                 "балконов",       // нет
	"repairState":             "Ремонт",
	"buildingState":           "Состояние здания",
	"furniture":               "Мебель",
	"buildingYear":            "Год постройки",
	"toilet":                  "Санузел",
	"balconyType":             "Тип балкона", // Лоджия или балкон
	"windowView":              "Вид из окон",
	"contractNumber":          "Номер договора", // нет
	"termOfLease":             "Условия сдачи",
	"priceHaggle":             "Возможен торг",
	"flooring":                "Полы", // нет
	"overhaulYear":            "Год капитального ремонта",
	"garage":                  "Гараж",
	"layout":                  "Планировка",
	"prepayment":              "Предоплата",
	"leasePeriod":             "Срок аренды",
	"room":                    "Комнаты", // нет
	"separateRooms":           "Раздельных комнат",
	"neighbors":               "Соседи",
	"numberOfBeds":            "Количество спальных мест",
	"housingRent":             "Квартплата", // Коммунальные платежи
	"inventoryNumber":         "Инвентарный номер",
	"levels":                  "Число уровней",
	"houseLevels":             "Уровней в доме", // нет
	"ceilingHeight":           "Высота потолков",
	"seller":                  "Продавец",
	"owner":                   "Собственность",          // Частная/государственная
	"ownership":               "Принадлежность объекта", // нет
	"termsOfSale":             "Условия продажи",        // Чистая продажа / обмен
	"exchangeComments":        "Варианты обмена",
	"portion":                 "Доля в квартире",
	"parkingPlace":            "Парковка", // Наличие
	"parkingPlaces":           "Количество парковочных мест",
	"carParking":              "Стоянка автомобиля", // нет
	"facilities":              "Оборудование",       // Для коммерции/складов
	"signaling":               "Сигнализация",
	"videoIntercom":           "Видео-домофон",
	"fencedTerritory":         "Огороженная территория",
	"objectType":              "Тип объекта",
	"separateCommercialRooms": "Раздельных помещений", // нет
	"class":                   "Класс",                // A, B, C (для офисов)
	"place":                   "Расположение",         // ТЦ, бизнес-центр и т.д.
	"available":               "Есть в наличии",       // нет
	"firstPayment":            "Первоначальный взнос",
	"groundAreaMin":           "Минимальная площадь участка",
	"groundAreaMax":           "Максимальная площадь участка",
	"storeysMin":              "Минимальная этажность",
	"storeysMax":              "Максимальная этажность",
	"availability":            "Срок сдачи",      // нет
	"benefitCredit":           "Льготный кредит", // Можно купить с льготным кредитом
}

func ToRawListing(context context.Context, jsonData string, url string, logger outgoingport.LoggerPort) (rawListing *entity.RawListing, err error) {
	defer func() {
		if r := recover(); r != nil {
			// Собираем стек-трейс, чтобы понять, на какой строке упало
			stackTrace := string(debug.Stack())

			err = fmt.Errorf("panic during parsing: %v", r)

			// Логируем критическую ошибку с трейсом
			logger.Error(context, "Panic recovered during parsing", err, outgoingport.Fields{
				"url":   url,
				"stack": stackTrace,
			})

		}
	}()

	var data NextData
	if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
		return nil, fmt.Errorf("%w: failed to unmarshal api response: %v", outgoingport.ErrDataUnprocessable, err)
	}

	var obj PropertiesObject

	if data.Props.PageProps.Object != nil {
		obj = *data.Props.PageProps.Object // новый формат
	} else if data.Props.PageProps.InitialState != nil {
		obj = data.Props.PageProps.InitialState.ObjectView.Object // старый формат
	} else if data.Props.PageProps.ApolloState != nil {
		apolloObj, err := parseApolloObject(data.Props.PageProps.ApolloState)
		if err != nil {
			return nil, err
		}
		obj = *apolloObj
	} else {
		return nil, fmt.Errorf("%w: listing object not found in JSON", outgoingport.ErrDataUnprocessable)
	}

	ctx := &mappingContext{
		attributes: make(map[string]interface{}),
		labels:     make(map[string]string),
	}

	switch obj.Category {
	case ApartmentSaleCategory, CountryEstateSaleCategory, DachaSaleCategory, OfficeSaleCategory,
		WarehouseSaleCategory, ShopSaleCategory, RestaurantCafeSaleCategory, ServicesSaleCategory,
		BusinessSaleCategory, BuildingSaleCategory, ProductionSaleCategory, GarageSaleCategory,
		RoomSaleCategory, PlotSaleCategory, NewBuildingSaleCategory:
		ctx.set("deal_type", "", Sale)

	case ApartmentRentCategory, CountryEstateRentCategory, OfficeRentCategory, WarehouseRentCategory,
		ShopRentCategory, RestaurantCafeRentCategory, ServicesRentCategory, BusinessRentCategory,
		BuildingRentCategory, ProductionRentCategory, GarageRentCategory, RoomRentCategory:
		ctx.set("deal_type", "", Rent)

	case RealEstateRentForDayCategory, RecreationCentersHotelsBathsRentForDayCategory:
		ctx.set("deal_type", "", DailyRent)
	}

	if obj.AgencyContract != nil && obj.AgencyContract.IsEmpty() {
		obj.AgencyContract = nil
	}
	if obj.CompanyContract != nil && obj.CompanyContract.IsEmpty() {
		obj.CompanyContract = nil
	}
	if obj.EstateDev != nil && obj.EstateDev.IsEmpty() {
		obj.EstateDev = nil
	}
	if obj.CompanyInfo != nil && obj.CompanyInfo.IsEmpty() {
		obj.CompanyInfo = nil
	}

	ctx.set("ad_link", "", url)
	ctx.set("is_agency", "", obj.Agency != nil)
	if obj.Agency != nil {
		ctx.set("agency_title", "title", obj.Agency.Title)
		ctx.set("agency_unp", "unp", obj.Agency.UNP)
		ctx.set("agency_license", "license", obj.Agency.License)
		ctx.set("agency_licensor", "licensor", obj.Agency.Licensor)
		ctx.set("agency_licensor_description", "licensorDescription", obj.Agency.LicensorDescription)
		ctx.set("agency_license_data", "licenseData", obj.Agency.LicenseData)
	}

	ctx.set("images", "slides", obj.Slides)

	if obj.PriceRates != nil {
		ctx.set("price_byn", "", obj.PriceRates.BYN)
		ctx.set("price_eur", "", obj.PriceRates.EUR)
		ctx.set("price_usd", "", obj.PriceRates.USD)
		ctx.set("price_rub", "", obj.PriceRates.RUB)
	}

	if obj.PriceRatesPerM2 != nil {
		ctx.set("price_per_M2_byn", "", obj.PriceRatesPerM2.BYN)
		ctx.set("price_per_M2_eur", "", obj.PriceRatesPerM2.EUR)
		ctx.set("price_per_M2_usd", "", obj.PriceRatesPerM2.USD)
		ctx.set("price_per_M2_rub", "", obj.PriceRatesPerM2.RUB)
	}

	if obj.PriceRatesPerPerson != nil {
		ctx.set("price_per_person_byn", "", obj.PriceRatesPerPerson.BYN)
		ctx.set("price_per_person_eur", "", obj.PriceRatesPerPerson.EUR)
		ctx.set("price_per_person_usd", "", obj.PriceRatesPerPerson.USD)
		ctx.set("price_per_person_rub", "", obj.PriceRatesPerPerson.RUB)
	}

	if obj.PriceRatesPerM2Max != nil {
		ctx.set("price_per_M2_max_byn", "", obj.PriceRatesPerM2Max.BYN)
		ctx.set("price_per_M2_max_eur", "", obj.PriceRatesPerM2Max.EUR)
		ctx.set("price_per_M2_max_usd", "", obj.PriceRatesPerM2Max.USD)
		ctx.set("price_per_M2_max_rub", "", obj.PriceRatesPerM2Max.RUB)
	}

	if obj.PriceRatesMin != nil {
		ctx.set("price_min_byn", "", obj.PriceRatesMin.BYN)
		ctx.set("price_min_eur", "", obj.PriceRatesMin.EUR)
		ctx.set("price_min_usd", "", obj.PriceRatesMin.USD)
		ctx.set("price_min_rub", "", obj.PriceRatesMin.RUB)
	}

	if obj.PriceRatesMax != nil {
		ctx.set("price_max_byn", "", obj.PriceRatesMax.BYN)
		ctx.set("price_max_eur", "", obj.PriceRatesMax.EUR)
		ctx.set("price_max_usd", "", obj.PriceRatesMax.USD)
		ctx.set("price_max_rub", "", obj.PriceRatesMax.RUB)
	}

	if obj.PriceRatesEx != nil {
		ctx.set("price_ex_byn", "", obj.PriceRatesEx.BYN)
		ctx.set("price_ex_eur", "", obj.PriceRatesEx.EUR)
		ctx.set("price_ex_usd", "", obj.PriceRatesEx.USD)
		ctx.set("price_ex_rub", "", obj.PriceRatesEx.RUB)
	}

	if obj.PriceRatesPerM2Ex != nil {
		ctx.set("price_per_M2_ex_byn", "", obj.PriceRatesPerM2Ex.BYN)
		ctx.set("price_per_M2_ex_eur", "", obj.PriceRatesPerM2Ex.EUR)
		ctx.set("price_per_M2_ex_usd", "", obj.PriceRatesPerM2Ex.USD)
		ctx.set("price_per_M2_ex_rub", "", obj.PriceRatesPerM2Ex.RUB)
	}

	if len(obj.PriceHistory) != 0 {
		ctx.set("currency", "", currencyCodeToStr[obj.PriceHistory[0].PriceCurrency])
	}

	ctx.set("company_info", "companyInfo", obj.CompanyInfo)
	ctx.set("ad_id", "code", obj.Code)
	ctx.set("is_object_in_realty_deal", "isObjectInRealtyDeal", obj.IsObjectInRealtyDeal)
	ctx.set("created_at", "createdAt", obj.CreatedAt)
	ctx.set("updated_at", "updatedAt", obj.UpdatedAt)
	ctx.set("prepayment", "prepayment", obj.Prepayment)
	ctx.set("lease_period", "leasePeriod", obj.LeasePeriod)
	ctx.set("term_of_lease", "termOfLease", obj.TermOfLease)
	ctx.set("seller", "seller", obj.Seller)
	ctx.set("state_region_name", "stateRegionName", obj.StateRegionName)
	ctx.set("state_district_name", "stateDistrictName", obj.StateDistrictName)
	ctx.set("town_name", "townName", obj.TownName)

	if obj.TownType != nil {
		ctx.set("town_type", "townType", townTypeMap[*obj.TownType])
	}

	ctx.set("town_district_name", "townDistrictName", obj.TownDistrictName)
	ctx.set("town_sub_district_name", "townSubDistrictName", obj.TownSubDistrictName)
	ctx.set("street_name", "streetName", obj.StreetName)
	ctx.set("house_number", "houseNumber", obj.HouseNumber)
	ctx.set("building_number", "buildingNumber", obj.BuildingNumber)
	ctx.set("address", "address", obj.Address)
	ctx.set("metro_line_name", "metroLineName", obj.MetroLineName)
	ctx.set("metro_station_name", "metroStationName", obj.MetroStationName)
	ctx.set("metro_time", "metroTime", obj.MetroTime)

	if obj.MetroTimeType != nil {
		ctx.set("metro_time_type", "metroTimeType", metroTimeTypeMap[*obj.MetroTimeType])
	}

	ctx.set("year_built", "buildingYear", obj.YearBuilt)
	ctx.set("overhaul_year", "overhaulYear", obj.OverhaulYear)
	ctx.set("area_total", "areaTotal", obj.TotalArea)
	ctx.set("area_living", "areaLiving", obj.LivingSpaceArea)
	ctx.set("area_kitchen", "areaKitchen", obj.KitchenArea)
	ctx.set("area_snb", "areaSnb", obj.AreaSnb)
	ctx.set("area_balcony", "areaBalcony", obj.AreaBalcony)
	ctx.set("area_max", "areaMax", obj.AreaMax)
	ctx.set("area_min", "areaMin", obj.AreaMin)
	ctx.set("rooms", "rooms", obj.RoomsAmount)
	ctx.set("separate_rooms", "separateRooms", obj.SeparateRooms)
	ctx.set("building_floors", "storeys", obj.BuildingFloors)
	ctx.set("floor", "storey", obj.FloorNumber)
	ctx.set("floor_type", "storeyType", obj.StoreyType)
	ctx.set("has_furniture", "furniture", obj.HasFurniture)
	ctx.set("bathroom_type", "toilet", obj.BathroomType)
	ctx.set("balcony_type", "balconyType", obj.BalconyType)
	ctx.set("wall_material", "houseType", obj.HouseType)
	ctx.set("house_building_floors", "levels", obj.BuildingFloorsHouse)

	if obj.Title != nil {
		ctx.set("title", "title", obj.Title)
	} else if data.Props.PageProps.ObjectViewConfig != nil {
		ctx.set("title", "title", data.Props.PageProps.ObjectViewConfig.SeoData.SeoTitle)
	}
	
	ctx.set("headline", "headline", obj.Headline)
	ctx.set("description", "description", obj.Description)
	ctx.set("contact_name", "contactName", obj.ContactName)
	ctx.set("contact_phones", "contactPhones", obj.ContactPhones)
	ctx.set("appliances", "appliances", obj.Appliances)
	ctx.set("coordinates", "location", obj.Coordinates)
	ctx.set("status_new_year", "statusNewYear", obj.StatusNewYear)

	if obj.Agent != nil {
		ctx.set("agent_first_name", "firstName", obj.Agent.FirstName)
		ctx.set("agent_last_name", "lastName", obj.Agent.LastName)
		ctx.set("agent_email", "email", obj.Agent.Email)
		ctx.set("agent_occupation", "occupation", obj.Agent.Occupation)
	}

	ctx.set("is_price_haggle", "priceHaggle", obj.IsPriceHaggle)
	ctx.set("selsovet_name", "selsovetName", obj.SelsovetName)
	ctx.set("direction_name", "directionName", obj.DirectionName)
	ctx.set("ground_type", "floorType", obj.FloorType)
	ctx.set("has_garage", "garage", obj.HasGarage)
	ctx.set("has_parking_place", "parkingPlace", obj.HasParkingPlace)
	ctx.set("parking_places", "parkingPlaces", obj.ParkingPlaces)

	if len(obj.NearestMetroStations) != 0 {
		stations := make([]map[string]interface{}, 0, len(obj.NearestMetroStations))
		for _, metroStation := range obj.NearestMetroStations {
			station := make(map[string]interface{})
			if metroStation.StationName != nil {
				station["station_name"] = metroStation.StationName
			}
			if metroStation.LineName != nil {
				station["line_name"] = metroStation.LineName
			}
			if metroStation.MetroTime != nil {
				station["metro_time"] = metroStation.MetroTime
			}
			if metroStation.MetroTimeType != nil {
				station["metro_time_type"] = metroTimeTypeMap[*metroStation.MetroTimeType]
			}

			stations = append(stations, station)
		}
		ctx.set("nearest_metro_stations", "nearestMetroStations", stations)
	}

	ctx.set("contact_email", "contactEmail", obj.ContactEmail)
	ctx.set("layout", "layout", obj.Layout)
	ctx.set("neighbors", "neighbors", obj.Neighbors)
	ctx.set("number_of_beds", "numberOfBeds", obj.NumberOfBeds)
	ctx.set("housing_rent", "housingRent", obj.HousingRent)
	ctx.set("terms_of_sale", "termsOfSale", obj.TermsOfSale)
	ctx.set("own", "owner", obj.Owner)
	ctx.set("inventory_number", "inventoryNumber", obj.InventoryNumber)
	ctx.set("ceiling_height", "ceilingHeight", obj.CeilingHeight)
	ctx.set("new_build_complex_title", "newBuildComplexTitle", obj.NewBuildComplexTitle)
	ctx.set("property_type", "objectType", obj.PropertyType)
	ctx.set("area_plot", "areaLand", obj.PlotArea)
	ctx.set("wall_material", "wallMaterial", obj.WallMaterial)
	ctx.set("roof_material", "roofMaterial", obj.RoofMaterial)
	ctx.set("building_width", "buildingX", obj.BuildingX)
	ctx.set("building_length", "buildingY", obj.BuildingY)
	ctx.set("heating", "heating", obj.Heating)
	ctx.set("gas", "gas", obj.Gaz)
	ctx.set("completion_percent", "completionPercent", obj.CompletionPercent)
	ctx.set("water", "water", obj.Water)
	ctx.set("sewage", "sewerage", obj.Sewage)
	ctx.set("electricity", "electricity", obj.Electricity)
	ctx.set("is_auction", "isAuction", obj.IsAuction)
	ctx.set("privatization", "privatization", obj.Privatization)
	ctx.set("is_new_build", "isNewBuild", obj.IsNewBuild)
	ctx.set("has_bath", "bath", obj.HasBath)
	ctx.set("has_fireplace", "fireplace", obj.HasFireplace)
	ctx.set("phone", "phone", obj.Phone)
	ctx.set("agency_contract", "agencyContract", obj.AgencyContract)
	ctx.set("company_contract", "companyContract", obj.CompanyContract)
	ctx.set("infrastructure", "infrastructure", obj.Infrastructure)
	ctx.set("max_capacity", "maxCapacity", obj.MaxCapacity)
	ctx.set("equipment", "equipment", obj.Equipment)
	ctx.set("daylight", "daylight", obj.Daylight)
	ctx.set("provides_legal_address", "legalAddress", obj.ProvidesLegalAddress)
	ctx.set("phones", "phones", obj.Phones)
	ctx.set("nds", "nds", obj.Nds)
	ctx.set("facilities", "facilities", obj.Facilities)
	ctx.set("portion", "portion", obj.Portion)
	ctx.set("portion_text", "portionText", obj.PortionText)
	ctx.set("has_signaling", "signaling", obj.HasSignaling)
	ctx.set("has_video_intercom", "videoIntercom", obj.HasVideoIntercom)
	ctx.set("is_fenced_territory", "fencedTerritory", obj.IsFencedTerritory)
	ctx.set("building_state", "buildingState", obj.BuildingState)
	ctx.set("place", "place", obj.Place)
	ctx.set("class", "class", obj.Class)
	ctx.set("commercial_rooms_min", "commercialRoomsMin", obj.CommercialRoomsMin)
	ctx.set("commercial_rooms_max", "commercialRoomsMax", obj.CommercialRoomsMax)
	ctx.set("electricity_power", "electricityPowerV2", obj.ElectricityPowerV2)
	ctx.set("terms", "terms", obj.Terms)
	ctx.set("floors_min", "storeysMin", obj.StoreysMin)
	ctx.set("floors_max", "storeysMax", obj.StoreysMax)
	ctx.set("ground_area_min", "groundAreaMin", obj.GroundAreaMin)
	ctx.set("ground_area_max", "groundAreaMax", obj.GroundAreaMax)
	ctx.set("web_site", "webSite", obj.WebSite)
	ctx.set("available_quarter", "availableQuarter", obj.AvailableQuarter)
	ctx.set("available_already", "availableAlready", obj.AvailableAlready)
	ctx.set("available_text", "availableText", obj.AvailableText)
	ctx.set("available_year", "availableYear", obj.AvailableYear)
	ctx.set("first_payment", "firstPayment", obj.FirstPayment)
	ctx.set("estate_dev", "estateDev", obj.EstateDev)
	ctx.set("benefit_credit", "benefitCredit", obj.BenefitCredit)
	ctx.set("extra_info", "extraInfo", obj.ExtraInfo)
	ctx.set("is_selling_completed", "isSellingCompleted", obj.IsSellingCompleted)
	ctx.set("place_types", "placeTypes", obj.PlaceTypes)
	ctx.set("repair", "repairState", obj.RepairState)
	ctx.set("tour_3d", "tour3d", obj.Tour3d)
	ctx.set("tour_3d_preview", "tour3dPreview", obj.Tour3dPreview)
	ctx.set("view", "view", obj.Views)
	ctx.set("surname", "surname", obj.Surname)
	ctx.set("name", "name", obj.Name)
	ctx.set("patronymic", "patronymic", obj.Patronymic)
	ctx.set("unp", "unp", obj.Unp)

	ctx.set("town_cat", "townCat", obj.TownCat)
	ctx.set("video", "video", obj.Video)
	ctx.set("booking_object_description", "bookingObjectDescription", obj.BookingObjectDescription)
	ctx.set("booking_object_subtype_description", "bookingObjectSubTypeDescription", obj.BookingObjectSubTypeDescription)
	ctx.set("beds", "beds", obj.Beds)
	ctx.set("isolate_rooms", "isolateRooms", obj.IsolateRooms)
	ctx.set("elevator", "elevator", obj.Elevator)
	ctx.set("kitchen", "kitchen", obj.Kitchen)
	ctx.set("repair_year", "repairYear", obj.RepairYear)
	ctx.set("sleeping_places", "sleepingPlaces", obj.SleepingPlaces)
	ctx.set("basic_facilities", "basicFacilities", obj.BasicFacilities)
	ctx.set("accessibility", "accessibility", obj.Accessibility)
	ctx.set("for_children", "forChildren", obj.ForChildren)
	ctx.set("indoor_entertainment", "indoorEntertainment", obj.IndoorEntertainment)
	ctx.set("nearby_infrastructure_and_leisure", "nearbyInfrastructureAndLeisure", obj.NearbyInfrastructureAndLeisure)
	ctx.set("kitchen_equipment", "kitchenEquipment", obj.KitchenEquipment)
	ctx.set("window_view", "windowView", obj.WindowView)
	ctx.set("yard_equipment", "yardEquipment", obj.YardEquipment)
	ctx.set("count_bathroom_with_toilet", "countBathroomWithToilet", obj.CountBathroomWithToilet)
	ctx.set("count_bathroom_without_toilet", "countBathroomWithoutToilet", obj.CountBathroomWithoutToilet)
	ctx.set("count_separate_toilet", "countSeparateToilet", obj.CountSeparateToilet)
	ctx.set("bathroom_facilities", "facilitiesBathroom", obj.BathroomFacilities)
	ctx.set("children_allowed", "childrenAllowed", obj.ChildrenAllowed)
	ctx.set("pets_allowed", "petsAllowed", obj.PetsAllowed)
	ctx.set("smoking_allowed", "smokingAllowed", obj.SmokingAllowed)
	ctx.set("parties_allowed", "partiesAllowed", obj.PartiesAllowed)
	ctx.set("reporting_documents_provided", "reportingDocumentsProvided", obj.ReportingDocumentsProvided)
	ctx.set("infants_allowed", "infantsAllowed", obj.InfantsAllowed)
	ctx.set("children2to12_allowed", "children2to12Allowed", obj.Children2to12Allowed)
	ctx.set("teens13to17_allowed", "teens13to17Allowed", obj.Teens13to17Allowed)
	ctx.set("parking", "parking", obj.Parking)

	var category string
	// тут выбирается категория
	switch obj.Category {
	case ApartmentSaleCategory, ApartmentRentCategory:
		category = valueobject.Apartment

	case CountryEstateSaleCategory, DachaSaleCategory,
		CountryEstateRentCategory:
		category = valueobject.House

	case RecreationCentersHotelsBathsRentForDayCategory:
		if *obj.PropertyType == hotelPropertyType {
			category = valueobject.Hotel
		} else {
			category = valueobject.House
		}

	case OfficeSaleCategory, OfficeRentCategory, WarehouseSaleCategory, WarehouseRentCategory,
		ShopSaleCategory, ShopRentCategory, RestaurantCafeSaleCategory, RestaurantCafeRentCategory,
		ServicesSaleCategory, ServicesRentCategory, BusinessSaleCategory, BusinessRentCategory,
		BuildingSaleCategory, BuildingRentCategory, ProductionSaleCategory, ProductionRentCategory:
		category = valueobject.Commercial

	case PlotSaleCategory:
		category = valueobject.Plot

	case RoomSaleCategory, RoomRentCategory:
		category = valueobject.Room

	case GarageSaleCategory, GarageRentCategory:
		category = valueobject.GarageAndParking

	case NewBuildingSaleCategory:
		category = valueobject.NewBuilding

	case RealEstateRentForDayCategory:
		switch *obj.BookingObject {
		case ApartmentBooking:
			category = valueobject.Apartment
		case HouseBooking, AgroEstateBooking:
			category = valueobject.House
		case RoomBooking:
			category = valueobject.Room
		default:
			logger.Warn(context, "Unknown booking category received from Realt", outgoingport.Fields{
				"category_id": obj.Category,
				"booking_id":  *obj.BookingObject,
				"ad_url":      url,
			})
		}

	default:
		logger.Warn(context, "Unknown category received from Realt", outgoingport.Fields{
			"category_id": obj.Category,
			"ad_url":      url,
		})
	}

	lst, err := entity.NewRawListing(strconv.FormatInt(obj.Code, 10), category, time.Now(), ctx.attributes, ctx.labels)
	if err != nil {
		return nil, fmt.Errorf("failed to create raw listing for %s: %w", category, err)
	}

	return lst, nil
}
