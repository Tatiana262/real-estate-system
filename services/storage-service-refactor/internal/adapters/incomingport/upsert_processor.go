package incomingport

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type UpsertBatchItem struct {
	TaskID         uuid.UUID 
	MessageID      uint64
	TraceID        string
	SemanticVector []float32
	General        *GeneralDTO // Указатель на общую часть
	SpecificData   any         // Здесь лежит ApartmentDTO, HouseDTO или nil
}

// BatchResult возвращается из Use Case
type BatchResult struct {
	ItemErrors map[uint64]error
	BatchError error
}

type UpsertProcessor interface {
	ProcessBatch(ctx context.Context, items []UpsertBatchItem) BatchResult
}

type GeneralDTO struct {
	ID               uuid.UUID       `json:"id"`
	Source           string          `json:"source"`
	SourceAdID       string          `json:"source_ad_id"`
	AdLink           string          `json:"ad_link"`
	Status           string          `json:"status"`
	Category         string          `json:"category"`
	DealType         string          `json:"deal_type"`
	PriceUSD         float64         `json:"price_usd"`
	PriceBYN         float64         `json:"price_byn"`

	PriceType 		 string            `json:"price_type"`

	Currency         string          `json:"currency"`
	Longitude        float64         `json:"longitude"`
	Latitude         float64         `json:"latitude"`
	SourceListedAt   time.Time       `json:"source_listed_at"`
	ParsedAt         time.Time       `json:"parsed_at"`
	SellerType       string          `json:"seller_type"`
	SellerName       *string         `json:"seller_name"`
	// ContactPhones    []string        `json:"contact_phones"`
	RawPayload       json.RawMessage `json:"raw_payload"`
}

// CategoryDTO - специфичные для категории "apartment" поля.
type ApartmentDTO struct {
	PropertyID          uuid.UUID `json:"property_id"`
	Rooms               *int      `json:"rooms"`
	Floor               *int      `json:"floor"`
	BuildingFloors      *int      `json:"building_floors"`
	YearBuilt           *int      `json:"year_built"`
	AreaTotal           *float64  `json:"area_total"`
	AreaLiving          *float64  `json:"area_living"`
	AreaKitchen         *float64  `json:"area_kitchen"`
	CeilingHeight       *float64  `json:"ceiling_height"`
	IsNewBuild          *bool     `json:"is_new_build"`
	PricePerSquareMeter *float64  `json:"price_per_square_meter"`
	PriceTotalForMinDays *float64  `json:"price_total_for_min_days"`

	RepairTypeKey		*string   `json:"repair_type_key"`
	BathroomTypeKey     *string   `json:"bathroom_type_key"`
	BalconyTypeKey      *string   `json:"balcony_type_key"`
	WallMaterialKey     *string   `json:"wall_material_key"`
}

type HouseDTO struct {
	PropertyID         uuid.UUID `json:"property_id"`
	AreaTotal          *float64  `json:"area_total"`
	AreaLiving         *float64  `json:"area_living"`
	AreaKitchen        *float64  `json:"area_kitchen"`
	AreaPlot           *float64  `json:"area_plot"`
	Rooms              *int      `json:"rooms"`
	BuildingFloors     *int      `json:"building_floors"`
	YearBuilt          *int      `json:"year_built"`
	CompletionPercent  *int      `json:"completion_percent"`
	HasElectricity     *bool     `json:"has_electricity"`
	HasHotWater        *bool     `json:"has_hot_water"`
	WallMaterialKey    *string   `json:"wall_material_key"`
	HouseTypeKey       *string   `json:"house_type_key"`
	RoofMaterialKey    *string   `json:"roof_material_key"`
	WaterTypeKey       *string   `json:"water_type_key"`
	HeatingTypeKey     *string   `json:"heating_type_key"`
	SewageTypeKey      *string   `json:"sewage_type_key"`
	GasTypeKey         *string   `json:"gas_type_key"`
	LandRightsKey      *string   `json:"land_rights_key"`
	RepairTypeKey      *string   `json:"repair_type_key"`
	BathroomTypeKey    *string   `json:"bathroom_type_key"`
}

type CommercialDTO struct {
	PropertyID           uuid.UUID `json:"property_id"`
	AreaTotalMin         *float64  `json:"area_total_min"`
	AreaTotalMax         *float64  `json:"area_total_max"`
	Floor                *int      `json:"floor"`
	BuildingFloors       *int      `json:"building_floors"`
	RoomsMin             *int      `json:"rooms_min"`
	RoomsMax             *int      `json:"rooms_max"`
	ProvidesLegalAddress *bool     `json:"provides_legal_address"`
	HasWater             *bool     `json:"has_water"`
	HasHeating           *bool     `json:"has_heating"`
	HasElectricity       *bool     `json:"has_electricity"`
	HasSewage            *bool     `json:"has_sewage"`
	CommercialTypeKey    *string   `json:"commercial_type_key"`
	RepairTypeKey        *string   `json:"repair_type_key"`
}


type GarageAndParkingDTO struct {
	PropertyID        uuid.UUID `json:"property_id"`
	AreaTotalMin      *float64  `json:"area_total_min"`
	AreaTotalMax      *float64  `json:"area_total_max"`
	HasElectricity    *bool     `json:"has_electricity"`
	HasWater          *bool     `json:"has_water"`
	GarageTypeKey     *string   `json:"garage_type_key"`
	ParkingTypeKey    *string   `json:"parking_type_key"`
	WallMaterialKey   *string   `json:"wall_material_key"`
	HeatingTypeKey    *string   `json:"heating_type_key"`
}


type PlotDTO struct {
	PropertyID     uuid.UUID `json:"property_id"`
	AreaPlot       *float64  `json:"area_plot"` 
	HasElectricity *bool     `json:"has_electricity"`
	WaterTypeKey   *string   `json:"water_type_key"`
	GasTypeKey     *string   `json:"gas_type_key"`
	SewageTypeKey  *string   `json:"sewage_type_key"`
	LandRightsKey  *string   `json:"land_rights_key"`
}


type RoomDTO struct {
	PropertyID        uuid.UUID `json:"property_id"`
	AreaFlat          *float64  `json:"area_flat"`
	AreaKitchen       *float64  `json:"area_kitchen"`
	RoomsTotal        *int      `json:"rooms_total"`
	AreaRoom          *float64  `json:"area_room"`
	RoomsOffered      *int      `json:"rooms_offered"`
	FlatShare         *float64  `json:"flat_share"`
	Floor             *int      `json:"floor"`
	BuildingFloors    *int      `json:"building_floors"`
	YearBuilt         *int      `json:"year_built"`
	IsNewBuild        *bool     `json:"is_new_build"`
	HasFurniture      *bool     `json:"has_furniture"`
	RepairTypeKey     *string   `json:"repair_type_key"`
	BathroomTypeKey   *string   `json:"bathroom_type_key"`
	BalconyTypeKey    *string   `json:"balcony_type_key"`
	WallMaterialKey   *string   `json:"wall_material_key"`
}


type NewBuildingDTO struct {
	PropertyID           uuid.UUID `json:"property_id"`
	DeveloperName        *string   `json:"developer_name"`
	IsCompleted          *bool     `json:"is_completed"`
	DeadlineQuarter      *int      `json:"deadline_quarter"`
	DeadlineYear         *int      `json:"deadline_year"`
	FloorsMin            *int      `json:"floors_min"`
	FloorsMax            *int      `json:"floors_max"`
	IsShareParticipation *bool     `json:"is_share_participation"`
	WallMaterialKey      *string   `json:"wall_material_key"`
}



type HotelDTO struct {
	PropertyID   uuid.UUID `json:"property_id"`
	CheckInTime  *string   `json:"check_in_time"`
	CheckOutTime *string   `json:"check_out_time"`
	RoomsCount   *int      `json:"rooms_count"`
	MaxCapacity  *int      `json:"max_capacity"`
	HasParking   *bool     `json:"has_parking"`
	HasPool      *bool     `json:"has_pool"`
	HasSauna     *bool     `json:"has_sauna"`
	HotelTypeKey *string   `json:"hotel_type_key"`
}