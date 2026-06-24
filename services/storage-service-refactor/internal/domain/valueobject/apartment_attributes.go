package valueobject

import (
	"math"

	"storage-service-refactor/internal/domain/errorsx"
)

const (
	areaAptThresholdPercent    = 0.05
	minAreaTotalAptDifference  = 1
	maxAreaTotalAptDifference  = 5
	minAreaLivingAptDifference = 1
	maxAreaLivingAptDifference = 3
)

type ApartmentAttributes struct {
	Rooms                *int
	Floor                *int
	BuildingFloors       *int
	YearBuilt            *int
	AreaTotal            *float64
	AreaLiving           *float64
	AreaKitchen          *float64
	CeilingHeight        *float64
	IsNewBuild           *bool
	PricePerSquareMeter  *float64
	PriceTotalForMinDays *float64
	RepairTypeKey        *string
	BathroomTypeKey      *string
	BalconyTypeKey       *string
	WallMaterialKey      *string
}

func NewApartmentAttributes(
	rooms, floor, bFloors, year *int,
	areaTotal, areaLiving, areaKitchen, ceiling *float64,
	isNew *bool, pricePerSqM *float64, priceTotalForMinDays *float64,
	repairKey, bathroomKey, balconyKey, wallKey *string,
) (ApartmentAttributes, error) {
	if rooms != nil && *rooms < 0 {
		return ApartmentAttributes{}, errorsx.ErrDomainValidation
	}

	if areaTotal != nil && *areaTotal <= 0 {
		return ApartmentAttributes{}, errorsx.ErrInvalidArea
	}

	if areaLiving != nil && *areaLiving < 0 {
		return ApartmentAttributes{}, errorsx.ErrInvalidArea
	}

	if areaKitchen != nil && *areaKitchen < 0 {
		return ApartmentAttributes{}, errorsx.ErrInvalidArea
	}

	return ApartmentAttributes{
		Rooms:               rooms,
		Floor:               floor,
		BuildingFloors:      bFloors,
		YearBuilt:           year,
		AreaTotal:           areaTotal,
		AreaLiving:          areaLiving,
		AreaKitchen:         areaKitchen,
		CeilingHeight:       ceiling,
		IsNewBuild:          isNew,
		PricePerSquareMeter: pricePerSqM,
		BathroomTypeKey:     bathroomKey,
		BalconyTypeKey:      balconyKey,
		WallMaterialKey:     wallKey,
	}, nil
}


func (a ApartmentAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherApt, ok := other.(ApartmentAttributes)
	if !ok {
		return false
	}

	if a.Rooms != nil && otherApt.Rooms != nil && *a.Rooms != *otherApt.Rooms {
		return false
	}
	if a.Floor != nil && otherApt.Floor != nil && *a.Floor != *otherApt.Floor {
		return false
	}
	if a.BuildingFloors != nil && otherApt.BuildingFloors != nil && *a.BuildingFloors != *otherApt.BuildingFloors {
		return false
	}

	// Допускаем ошибку в 1-2 года (кто-то пишет год закладки, кто-то - сдачи)
	if a.YearBuilt != nil && otherApt.YearBuilt != nil {
		if math.Abs(float64(*a.YearBuilt-*otherApt.YearBuilt)) > 2 {
			return false
		}
	}

	// Общая площадь
	if !isAreaSimilar(a.AreaTotal, otherApt.AreaTotal, areaAptThresholdPercent, minAreaTotalAptDifference, maxAreaTotalAptDifference) {
		return false
	}

	// Жилая площадь
	if !isAreaSimilar(a.AreaLiving, otherApt.AreaLiving, areaAptThresholdPercent, minAreaLivingAptDifference, maxAreaLivingAptDifference) {
		return false
	} 

	return true
}
