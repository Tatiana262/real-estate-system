package valueobject

import "storage-service-refactor/internal/domain/errorsx"

const (
	areaTotalGpThresholdPercent = 0.05

	minAreaTotalGpDifference = 1
	maxAreaTotalGpDifference = 5
)

type GarageAttributes struct {
	AreaTotalMin    *float64
	AreaTotalMax    *float64
	HasElectricity  *bool
	HasWater        *bool
	GarageTypeKey   *string
	ParkingTypeKey  *string
	WallMaterialKey *string
	HeatingTypeKey  *string
}


func NewGarageAttributes(
	areaMin, areaMax *float64,
	electric, water *bool,
	garageType, parkingType, wall, heating *string,
) (GarageAttributes, error) {
	
	if areaMin != nil && *areaMin <= 0 {
		return GarageAttributes{}, errorsx.ErrInvalidArea
	}
	if areaMax != nil && *areaMax <= 0 {
		return GarageAttributes{}, errorsx.ErrInvalidArea
	}

	if areaMin != nil && areaMax == nil {
        areaMax = areaMin
    } else if areaMax != nil && areaMin == nil {
        areaMin = areaMax
    }

	return GarageAttributes{
		AreaTotalMin:    areaMin,
		AreaTotalMax:    areaMax,
		HasElectricity:  electric,
		HasWater:        water,
		GarageTypeKey:   garageType,
		ParkingTypeKey:  parkingType,
		WallMaterialKey: wall,
		HeatingTypeKey:  heating,
	}, nil
}


func (a GarageAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherGarage, ok := other.(GarageAttributes)
	if !ok {
		return false
	}

	if a.GarageTypeKey != nil && otherGarage.GarageTypeKey != nil && *a.GarageTypeKey != *otherGarage.GarageTypeKey {
		return false
	}
	if a.ParkingTypeKey != nil && otherGarage.ParkingTypeKey != nil && *a.ParkingTypeKey != *otherGarage.ParkingTypeKey {
		return false
	}

	if !isAreaSimilar(a.AreaTotalMin, otherGarage.AreaTotalMin, areaTotalGpThresholdPercent, minAreaTotalGpDifference, maxAreaTotalGpDifference) {
		return false
	}
	if !isAreaSimilar(a.AreaTotalMax, otherGarage.AreaTotalMax, areaTotalGpThresholdPercent, minAreaTotalGpDifference, maxAreaTotalGpDifference) {
		return false
	}

	return true
}
