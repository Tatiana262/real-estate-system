package valueobject

import (
	"math"

	"storage-service-refactor/internal/domain/errorsx"
)

const (
	areaTotalHsThresholdPercent    = 0.05
	areaPlotHsThresholdPercent    = 0.1

	minAreaTotalHsDifference  = 1
	maxAreaTotalHsDifference  = 10

	minAreaPlotHsDifference = 0.5
	maxAreaPlotHsDifference = 5
)

type HouseAttributes struct {
	AreaTotal         *float64
	AreaLiving        *float64
	AreaKitchen       *float64
	AreaPlot          *float64
	Rooms             *int
	BuildingFloors    *int
	YearBuilt         *int
	CompletionPercent *int
	HasElectricity    *bool
	HasHotWater       *bool
	WallMaterialKey   *string
	HouseTypeKey      *string
	RoofMaterialKey   *string
	WaterTypeKey      *string
	HeatingTypeKey    *string
	SewageTypeKey     *string
	GasTypeKey        *string
	LandRightsKey     *string
	RepairTypeKey     *string
	BathroomTypeKey   *string
}

func NewHouseAttributes(areaTotal, areaLiving, areaKitchen, areaPlot *float64,
	rooms, buildingFloors, yearBuilt, completionPercent *int, hasElectricity, hasHotWater *bool,
	wallMaterialKey, houseTypeKey, roofMaterialKey, waterTypeKey, heatingTypeKey, sewageTypeKey,
	gasTypeKey, landRightsKey, repairTypeKey, bathroomTypeKey *string,
) (HouseAttributes, error) {
	if rooms != nil && *rooms < 0 {
		return HouseAttributes{}, errorsx.ErrDomainValidation
	}

	if areaTotal != nil && *areaTotal <= 0 {
		return HouseAttributes{}, errorsx.ErrInvalidArea
	}

	if areaPlot != nil && *areaPlot < 0 {
		return HouseAttributes{}, errorsx.ErrInvalidArea
	}

	if completionPercent != nil && (*completionPercent < 0 || *completionPercent > 100) {
		return HouseAttributes{}, errorsx.ErrDomainValidation
	}

	return HouseAttributes{
		Rooms:             rooms,
		BuildingFloors:    buildingFloors,
		YearBuilt:         yearBuilt,
		CompletionPercent: completionPercent,
		AreaTotal:         areaTotal,
		AreaLiving:        areaLiving,
		AreaKitchen:       areaKitchen,
		AreaPlot:          areaPlot,
		HasElectricity:    hasElectricity,
		HasHotWater:       hasHotWater,
		WallMaterialKey:   wallMaterialKey,
		HouseTypeKey:      houseTypeKey,
		RoofMaterialKey:   roofMaterialKey,
		WaterTypeKey:      roofMaterialKey,
		HeatingTypeKey:    heatingTypeKey,
		SewageTypeKey:     sewageTypeKey,
		GasTypeKey:        gasTypeKey,
		LandRightsKey:     landRightsKey,
		RepairTypeKey:     repairTypeKey,
		BathroomTypeKey:   bathroomTypeKey,
	}, nil
}

func (a HouseAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherHouse, ok := other.(HouseAttributes)
	if !ok {
		return false
	}

	if a.Rooms != nil && otherHouse.Rooms != nil && *a.Rooms != *otherHouse.Rooms {
		return false
	}

	if a.BuildingFloors != nil && otherHouse.BuildingFloors != nil && *a.BuildingFloors != *otherHouse.BuildingFloors {
		return false
	}

	if a.YearBuilt != nil && otherHouse.YearBuilt != nil {
		if math.Abs(float64(*a.YearBuilt-*otherHouse.YearBuilt)) > 2 {
			return false
		}
	}

	if !isAreaSimilar(a.AreaTotal, otherHouse.AreaTotal, areaTotalHsThresholdPercent, minAreaTotalHsDifference, maxAreaTotalHsDifference) {
		return false
	}

	if !isAreaSimilar(a.AreaPlot, otherHouse.AreaPlot, areaPlotHsThresholdPercent, minAreaPlotHsDifference, maxAreaPlotHsDifference) {
		return false
	}

	return true
}
