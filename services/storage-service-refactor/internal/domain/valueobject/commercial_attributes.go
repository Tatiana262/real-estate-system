package valueobject

import "storage-service-refactor/internal/domain/errorsx"

const (
	areaTotalCommThresholdPercent = 0.1

	minAreaTotalCommDifference = 1
	maxAreaTotalCommDifference = 20
)

type CommercialAttributes struct {
	AreaTotalMin         *float64
	AreaTotalMax         *float64
	Floor                *int
	BuildingFloors       *int
	RoomsMin             *int
	RoomsMax             *int
	ProvidesLegalAddress *bool
	HasWater             *bool
	HasHeating           *bool
	HasElectricity       *bool
	HasSewage            *bool
	CommercialTypeKey    *string
	RepairTypeKey        *string
}

func NewCommercialAttributes(
	areaMin, areaMax *float64,
	floor, bFloors, roomsMin, roomsMax *int,
	legAddress, water, heating, electricity, sewage *bool,
	commType, repair *string,
) (CommercialAttributes, error) {

	// 1. Проверки на отрицательные значения
	if areaMin != nil && *areaMin <= 0 {
		return CommercialAttributes{}, errorsx.ErrInvalidArea
	}
	if areaMax != nil && *areaMax <= 0 {
		return CommercialAttributes{}, errorsx.ErrInvalidArea
	}
	if roomsMin != nil && *roomsMin < 0 {
		return CommercialAttributes{}, errorsx.ErrDomainValidation
	}
	if roomsMax != nil && *roomsMax < 0 {
		return CommercialAttributes{}, errorsx.ErrDomainValidation
	}

	// 2. Проверка логики диапазонов (Min <= Max)
	if areaMin != nil && areaMax != nil && *areaMin > *areaMax {
		return CommercialAttributes{}, errorsx.ErrInvalidArea
	}
	if roomsMin != nil && roomsMax != nil && *roomsMin > *roomsMax {
		return CommercialAttributes{}, errorsx.ErrDomainValidation
	}


	// Делаем диапазоны консистентными
    if areaMin != nil && areaMax == nil {
        areaMax = areaMin
    } else if areaMax != nil && areaMin == nil {
        areaMin = areaMax
    }
	// 3. Этажность (Этаж не может быть больше этажности здания)
	// if floor != nil && bFloors != nil && *bFloors > 0 {
	// 	if *floor > *bFloors {
	// 		return CommercialAttributes{}, errorsx.ErrInvalidFloor
	// 	}
	// }

	return CommercialAttributes{
		AreaTotalMin:         areaMin,
		AreaTotalMax:         areaMax,
		Floor:                floor,
		BuildingFloors:       bFloors,
		RoomsMin:             roomsMin,
		RoomsMax:             roomsMax,
		ProvidesLegalAddress: legAddress,
		HasWater:             water,
		HasHeating:           heating,
		HasElectricity:       electricity,
		HasSewage:            sewage,
		CommercialTypeKey:    commType,
		RepairTypeKey:        repair,
	}, nil
}

func (a CommercialAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherComm, ok := other.(CommercialAttributes)
	if !ok {
		return false
	}

	if a.CommercialTypeKey != nil && otherComm.CommercialTypeKey != nil && *a.CommercialTypeKey != *otherComm.CommercialTypeKey {
		return false
	}
	if a.Floor != nil && otherComm.Floor != nil && *a.Floor != *otherComm.Floor {
		return false
	}
	if a.BuildingFloors != nil && otherComm.BuildingFloors != nil && *a.BuildingFloors != *otherComm.BuildingFloors {
		return false
	}

	if a.RoomsMin != nil && otherComm.RoomsMin != nil && *a.RoomsMin != *otherComm.RoomsMin {
		return false
	}
	if a.RoomsMax != nil && otherComm.RoomsMax != nil && *a.RoomsMax != *otherComm.RoomsMax {
		return false
	}

	if !isAreaSimilar(a.AreaTotalMin, otherComm.AreaTotalMin, areaTotalCommThresholdPercent, minAreaTotalCommDifference, maxAreaTotalCommDifference) {
		return false
	}
	if !isAreaSimilar(a.AreaTotalMax, otherComm.AreaTotalMax, areaTotalCommThresholdPercent, minAreaTotalCommDifference, maxAreaTotalCommDifference) {
		return false
	}

	return true
}