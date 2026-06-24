package rest

import "encoding/json"

type SearchRequest struct {
	Category string  `json:"category" validate:"required,oneof=apartment house room plot garage_and_parking commercial hotel new_building"`
	DealType *string `json:"deal_type" validate:"omitempty,oneof=sale rent daily_rent"`

	// Общие фильтры

	MinPriceBYN      *float64 `json:"min_price_byn" validate:"omitempty,min=0"`
	MaxPriceBYN      *float64 `json:"max_price_byn" validate:"omitempty,min=0"`
	MinPriceUSD      *float64 `json:"min_price_usd" validate:"omitempty,min=0"`
	MaxPriceUSD      *float64 `json:"max_price_usd" validate:"omitempty,min=0"`
	

	Region        *string `json:"region"`
	District      *string `json:"district"`
	Locality      *string `json:"locality"`
	Subdistrict   *string `json:"subdistrict"`
	Microdistrict *string `json:"microdistrict"`

	SellerType *string `json:"seller_type"`

	SearchQuery *string `json:"search_query"`

	CategorySpecificFilters json.RawMessage `json:"category_specific_filters"`

	// Пагинация и Сортировка
	Limit  uint64 `json:"limit" validate:"omitempty,max=100"`
	Offset uint64 `json:"offset"`
	SortBy string `json:"sort_by" validate:"omitempty,oneof=price_asc price_desc date_desc"`
}

type ApartmentFilters struct {
	Rooms             []int    `json:"rooms" validate:"omitempty,dive,min=1"`
	FloorMin          *int     `json:"floor_min" validate:"omitempty,min=0"`
	FloorMax          *int     `json:"floor_max" validate:"omitempty,min=0"`
	BuildingFloorsMin *int     `json:"building_floors_min" validate:"omitempty,min=1"`
	BuildingFloorsMax *int     `json:"building_floors_max" validate:"omitempty,min=1"`
	YearBuiltMin      *int     `json:"year_built_min"`
	YearBuiltMax      *int     `json:"year_built_max"`
	AreaTotalMin      *float64 `json:"area_total_min" validate:"omitempty,min=0"`
	AreaTotalMax      *float64 `json:"area_total_max" validate:"omitempty,min=0"`

	AreaLivingMin *float64 `json:"area_living_min" validate:"omitempty,min=0"`
	AreaLivingMax *float64 `json:"area_living_max" validate:"omitempty,min=0"`

	AreaKitchenMin *float64 `json:"area_kitchen_min" validate:"omitempty,min=0"`
	AreaKitchenMax *float64 `json:"area_kitchen_max" validate:"omitempty,min=0"`

	CeilingHeightMin *float64 `json:"ceiling_height_min"`
	CeilingHeightMax *float64 `json:"ceiling_height_max"`

	IsNewBuild *bool `json:"is_new_build"`

	MinPricePerM2USD *float64 `json:"price_per_m2_usd_min" validate:"omitempty,min=0"`
    MaxPricePerM2USD *float64 `json:"price_per_m2_usd_max" validate:"omitempty,min=0"`
	PriceForAvailableMinDaysMin *float64 `json:"price_for_available_min_days_min" validate:"omitempty,min=0"`
	PriceForAvailableMinDaysMax *float64 `json:"price_for_available_min_days_max" validate:"omitempty,min=0"`

	RepairTypes   []string `json:"repair_type"`
	BathroomTypes []string `json:"bathroom_type"`
	BalconyTypes  []string `json:"balcony_type"`
	WallMaterials []string `json:"wall_material_type"`
}

type HouseFilters struct{
	AreaTotalMin   *float64 `json:"area_total_min" validate:"omitempty,min=0"`
	AreaTotalMax   *float64 `json:"area_total_max" validate:"omitempty,min=0"`
	AreaLivingMin  *float64 `json:"area_living_min" validate:"omitempty,min=0"`
	AreaLivingMax  *float64 `json:"area_living_max" validate:"omitempty,min=0"`
	AreaKitchenMin *float64 `json:"area_kitchen_min" validate:"omitempty,min=0"`
	AreaKitchenMax *float64 `json:"area_kitchen_max" validate:"omitempty,min=0"`
	AreaPlotMin    *float64 `json:"area_plot_min" validate:"omitempty,min=0"` 
	AreaPlotMax    *float64 `json:"area_plot_max" validate:"omitempty,min=0"`
	Rooms                []int `json:"rooms" validate:"omitempty,dive,min=1"`
	BuildingFloorsMin    *int  `json:"building_floors_min" validate:"omitempty,min=1"`
	BuildingFloorsMax    *int  `json:"building_floors_max" validate:"omitempty,min=1"`
	YearBuiltMin         *int  `json:"year_built_min"`
	YearBuiltMax         *int  `json:"year_built_max"`
	CompletionPercentMin *int  `json:"completion_percent_min" validate:"omitempty,min=0,max=100"` 
	CompletionPercentMax *int  `json:"completion_percent_max" validate:"omitempty,min=0,max=100"`
	HasElectricity *bool `json:"has_electricity"`
	HasHotWater    *bool `json:"has_hot_water"`
	HouseTypes    []string `json:"house_types"`    
	WallMaterials []string `json:"wall_materials"`  
	RoofMaterials []string `json:"roof_materials"`  
	WaterTypes    []string `json:"water_types"`     
	HeatingTypes  []string `json:"heating_types"`  
	SewageTypes   []string `json:"sewage_types"`    
	GasTypes      []string `json:"gas_types"`       
	LandRights    []string `json:"land_rights"`     
	RepairTypes   []string `json:"repair_types"`    
	BathroomTypes []string `json:"bathroom_types"`  
}



type CommercialFilters struct {
	AreaTotalMin         *float64	`json:"area_total_min" validate:"omitempty,min=0"`
	AreaTotalMax         *float64	`json:"area_total_max" validate:"omitempty,min=0"`
	FloorMin             *int		`json:"floor_min" validate:"omitempty,min=1"`
	FloorMax             *int		`json:"floor_max" validate:"omitempty,min=1"`
	RoomsMin             *int		`json:"rooms_min" validate:"omitempty,min=1"`
	RoomsMax             *int		`json:"rooms_max" validate:"omitempty,min=1"`
	ProvidesLegalAddress *bool		`json:"provides_legal_address"`
	HasWater             *bool		`json:"has_water"`
	HasHeating           *bool		`json:"has_heating"`
	HasElectricity       *bool		`json:"has_electricity"`
	HasSewage            *bool		`json:"has_sewage"`
	CommercialTypes      []string 	`json:"commercial_types"`
	RepairTypes          []string	`json:"repair_types"`
}


type GarageFilters struct {
	AreaTotalMin *float64		`json:"area_total_min" validate:"omitempty,min=0"`
	AreaTotalMax *float64		`json:"area_total_max" validate:"omitempty,min=0"`

	HasElectricity *bool		`json:"has_electricity"`
	HasWater       *bool		`json:"has_water"`

	GarageTypes  []string		`json:"garage_types"`
	ParkingTypes []string		`json:"parking_types"`	
	HeatingTypes []string		`json:"heating_types"`
}


type PlotFilters struct {
	AreaPlotMin *float64 `json:"area_plot_min" validate:"omitempty,min=0"`
	AreaPlotMax *float64 `json:"area_plot_max" validate:"omitempty,min=0"`

	HasElectricity *bool `json:"has_electricity"`

	WaterTypes  []string `json:"water_types"`
	GasTypes    []string `json:"gas_types"`
	SewageTypes []string `json:"sewage_types"`
	LandRights  []string `json:"land_rights"`
}


type RoomFilters struct {
	AreaRoomMin      *float64 `json:"area_room_min" validate:"omitempty,min=0"`
	AreaRoomMax      *float64 `json:"area_room_max" validate:"omitempty,min=0"`
	RoomsOffered     []int    `json:"rooms_offered" validate:"omitempty,dive,min=1"` 
	RoomsTotal       []int    `json:"rooms_total" validate:"omitempty,dive,min=1"`
	FloorMin         *int     `json:"floor_min" validate:"omitempty,min=1"`
	FloorMax         *int     `json:"floor_max" validate:"omitempty,min=1"`
	BuildingFloorsMin *int    `json:"building_floors_min" validate:"omitempty,min=1"`
	BuildingFloorsMax *int    `json:"building_floors_max" validate:"omitempty,min=1"`
	YearBuiltMin     *int     `json:"year_built_min"`
	YearBuiltMax     *int     `json:"year_built_max"`
	HasFurniture     *bool    `json:"has_furniture"`

	RepairTypes   []string `json:"repair_types"`
	BathroomTypes []string `json:"bathroom_types"`
	BalconyTypes  []string `json:"balcony_types"`
	WallMaterials []string `json:"wall_materials"`
}

type NewBuildingFilters struct {
	DeveloperName        *string `json:"developer_name"`
	IsCompleted          *bool   `json:"is_completed"`
	DeadlineYearMin      *int    `json:"deadline_year_min" validate:"omitempty,min=2000"`
	DeadlineYearMax      *int    `json:"deadline_year_max" validate:"omitempty,min=2000"`
	IsShareParticipation *bool   `json:"is_share_participation"`

	WallMaterials []string `json:"wall_materials"`
}


type HotelFilters struct {
	RoomsCountMin *int  `json:"rooms_count_min" validate:"omitempty,min=1"`
	RoomsCountMax *int  `json:"rooms_count_max" validate:"omitempty,min=1"`
	MaxCapacity   *int  `json:"max_capacity" validate:"omitempty,min=1"` 

	HasParking *bool `json:"has_parking"`
	HasPool    *bool `json:"has_pool"`
	HasSauna   *bool `json:"has_sauna"`

	HotelTypes []string `json:"hotel_types"` // Множественный выбор (отель, хостел, усадьба)
}