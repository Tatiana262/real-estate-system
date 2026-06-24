package incomingport

import (
	"context"
)

type LocationDictFilters struct {
	RegionSysName *string
	District      *string
	Locality      *string
	Subdistrict   *string
}

type DictionaryItem struct {
	SysName string `json:"sys_name"`
	TitleRu string `json:"title_ru"`
}

type CommonDictionariesResponse struct {
	Categories  []DictionaryItem `json:"categories"`
	DealTypes   []DictionaryItem `json:"deal_types"`
	SellerTypes []DictionaryItem `json:"seller_types"`
	Regions     []DictionaryItem `json:"regions"`
}

type CategoryDictionariesResponse struct {
	RepairTypes   []DictionaryItem `json:"repair_types,omitempty"`
	BathroomTypes []DictionaryItem `json:"bathroom_types,omitempty"`
	BalconyTypes  []DictionaryItem `json:"balcony_types,omitempty"`
	WallMaterials []DictionaryItem `json:"wall_materials,omitempty"`

	HouseTypes    []DictionaryItem `json:"house_types,omitempty"`
	RoofMaterials []DictionaryItem `json:"roof_materials,omitempty"`
	WaterTypes    []DictionaryItem `json:"water_types,omitempty"`
	HeatingTypes  []DictionaryItem `json:"heating_types,omitempty"`
	SewageTypes   []DictionaryItem `json:"sewage_types,omitempty"`
	GasTypes      []DictionaryItem `json:"gas_types,omitempty"`
	LandRights    []DictionaryItem `json:"land_rights,omitempty"`

	CommercialTypes []DictionaryItem `json:"commercial_types,omitempty"`

	GarageTypes  []DictionaryItem `json:"garage_types,omitempty"`
	ParkingTypes []DictionaryItem `json:"parking_types,omitempty"`

	HotelTypes []DictionaryItem `json:"hotel_types,omitempty"`
}

type LocationDictionariesResponse struct {
	Districts      []string `json:"districts"`
	Localities     []string `json:"localities"`
	Subdistricts   []string `json:"subdistricts"`
	Microdistricts []string `json:"microdistricts"`
}

type DictsProcessor interface {
	GetCommonDictionaries(ctx context.Context) (*CommonDictionariesResponse, error)
	GetCategoryDictionaries(ctx context.Context, category string) (*CategoryDictionariesResponse, error)
	GetLocationDictionaries(ctx context.Context, filters LocationDictFilters) (*LocationDictionariesResponse, error)
}
