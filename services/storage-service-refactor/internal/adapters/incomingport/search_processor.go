package incomingport

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type SearchProcessor interface {
	GetListings(ctx context.Context, filters SearchFilters) (*SearchResult, error)
	GetListingsCount(ctx context.Context, filters SearchFilters) (uint64, error)
}

type SearchFilters struct {
	// Базовые (обязательные для быстрой фильтрации)
	Category string // "apartment", "house" и т.д.
	DealType *string
	// Цены
	MinPriceBYN *float64
	MaxPriceBYN *float64
	MinPriceUSD *float64
	MaxPriceUSD *float64
	// IsPerSquareMeter *bool

	// Локация
	Region        *string
	District      *string
	Locality      *string
	Subdistrict   *string
	Microdistrict *string
	SellerType    *string
	// Полнотекстовый поиск (tsvector)
	SearchQuery *string // "евроремонт возле метро"

	// либо ApartmentFilters, либо HouseFilters, либо nil.
	CategorySpecific any

	// Пагинация и Сортировка
	Limit  uint64
	Offset uint64
	SortBy string // "price_asc", "price_desc", "date_desc"
}

type ApartmentFilters struct {
	Rooms             []int
	FloorMin          *int
	FloorMax          *int
	BuildingFloorsMin *int
	BuildingFloorsMax *int
	YearBuiltMin      *int
	YearBuiltMax      *int

	AreaTotalMin   *float64
	AreaTotalMax   *float64
	AreaLivingMin  *float64
	AreaLivingMax  *float64
	AreaKitchenMin *float64
	AreaKitchenMax *float64

	CeilingHeightMin *float64
	CeilingHeightMax *float64

	IsNewBuild *bool

	MinPricePerM2USD            *float64
	MaxPricePerM2USD            *float64
	MinPriceForAvailableMinDays *float64
	MaxPriceForAvailableMinDays *float64

	RepairTypes   []string
	BathroomTypes []string
	BalconyTypes  []string
	WallMaterials []string
}

type HouseFilters struct {
	AreaTotalMin   *float64
	AreaTotalMax   *float64
	AreaLivingMin  *float64
	AreaLivingMax  *float64
	AreaKitchenMin *float64
	AreaKitchenMax *float64
	AreaPlotMin    *float64
	AreaPlotMax    *float64

	Rooms                []int
	BuildingFloorsMin    *int
	BuildingFloorsMax    *int
	YearBuiltMin         *int
	YearBuiltMax         *int
	CompletionPercentMin *int
	CompletionPercentMax *int

	HasElectricity *bool
	HasHotWater    *bool

	HouseTypes    []string
	WallMaterials []string
	RoofMaterials []string
	WaterTypes    []string
	HeatingTypes  []string
	SewageTypes   []string
	GasTypes      []string
	LandRights    []string
	RepairTypes   []string
	BathroomTypes []string
}

type CommercialFilters struct {
	AreaTotalMin         *float64
	AreaTotalMax         *float64
	FloorMin             *int
	FloorMax             *int
	RoomsMin             *int
	RoomsMax             *int
	ProvidesLegalAddress *bool
	HasWater             *bool
	HasHeating           *bool
	HasElectricity       *bool
	HasSewage            *bool
	CommercialTypes      []string
	RepairTypes          []string
}

type GarageFilters struct {
	AreaTotalMin *float64
	AreaTotalMax *float64

	HasElectricity *bool
	HasWater       *bool

	GarageTypes  []string
	ParkingTypes []string
	HeatingTypes []string
}

type PlotFilters struct {
	AreaPlotMin *float64
	AreaPlotMax *float64

	HasElectricity *bool

	WaterTypes  []string
	GasTypes    []string
	SewageTypes []string
	LandRights  []string
}

type RoomFilters struct {
	AreaRoomMin       *float64
	AreaRoomMax       *float64
	RoomsOffered      []int
	RoomsTotal        []int
	FloorMin          *int
	FloorMax          *int
	BuildingFloorsMin *int
	BuildingFloorsMax *int
	YearBuiltMin      *int
	YearBuiltMax      *int
	HasFurniture      *bool

	RepairTypes   []string
	BathroomTypes []string
	BalconyTypes  []string
	WallMaterials []string
}


type NewBuildingFilters struct {
	DeveloperName        *string 
	IsCompleted          *bool   
	DeadlineYearMin      *int    
	DeadlineYearMax      *int    
	IsShareParticipation *bool   

	WallMaterials []string 
}

type HotelFilters struct {
	RoomsCountMin *int  
	RoomsCountMax *int  
	MaxCapacity   *int  

	HasParking *bool 
	HasPool    *bool 
	HasSauna   *bool 

	HotelTypes []string 
}

// SearchItem - одна карточка в ленте
type SearchItem struct {
	MasterID        uuid.UUID `json:"master_id"`
	DuplicatesCount int       `json:"duplicates_count"`
	PriceUSD        float64   `json:"price_usd"`
	PriceBYN        float64   `json:"price_byn"`
	PriceType 		 string           `json:"price_type"`
	Images          []string  `json:"images"`
	Address         string    `json:"address"`
	Title           string    `json:"title"`
	ParsedAt        time.Time `json:"parsed_at"`

	Status string `json:"status,omitempty"`
}

// SearchResult - обновленный ответ ленты
type SearchResult struct {
	TotalCount uint64       `json:"total_count"`
	Items      []SearchItem `json:"items"`
}
