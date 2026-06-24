package valueobject

import "storage-service-refactor/internal/domain/errorsx"

const (
	areaTotalRoomThresholdPercent = 0.05

	minAreaTotalRoomDifference = 0.5
	maxAreaTotalRoomDifference = 2
)

type RoomAttributes struct {
	AreaFlat        *float64
	AreaKitchen     *float64
	RoomsTotal      *int
	AreaRoom        *float64
	RoomsOffered    *int
	FlatShare       *float64
	Floor           *int
	BuildingFloors  *int
	YearBuilt       *int
	IsNewBuild      *bool
	HasFurniture    *bool
	RepairTypeKey   *string
	BathroomTypeKey *string
	BalconyTypeKey  *string
	WallMaterialKey *string
}

// Фабрика
func NewRoomAttributes(
	areaFlat, areaKitchen *float64, roomsTotal *int,
	areaRoom *float64, roomsOffered *int, flatShare *float64,
	floor, bFloors, year *int,
	isNew, hasFurniture *bool,
	repair, bath, balcony, wall *string,
) (RoomAttributes, error) {
	if areaRoom != nil && *areaRoom <= 0 {
		return RoomAttributes{}, errorsx.ErrInvalidArea
	}
	if flatShare != nil && (*flatShare <= 0 || *flatShare > 1) {
		return RoomAttributes{}, errorsx.ErrDomainValidation
	}

	return RoomAttributes{
		AreaFlat:        areaFlat,
		AreaKitchen:     areaKitchen,
		RoomsTotal:      roomsTotal,
		AreaRoom:        areaRoom,
		RoomsOffered:    roomsOffered,
		FlatShare:       flatShare,
		Floor:           floor,
		BuildingFloors:  bFloors,
		YearBuilt:       year,
		IsNewBuild:      isNew,
		HasFurniture:    hasFurniture,
		RepairTypeKey:   repair,
		BathroomTypeKey: bath,
		BalconyTypeKey:  balcony,
		WallMaterialKey: wall,
	}, nil
}

func (a RoomAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherRoom, ok := other.(RoomAttributes)
	if !ok {
		return false
	}

	if a.Floor != nil && otherRoom.Floor != nil && *a.Floor != *otherRoom.Floor {
		return false
	}
	if a.BuildingFloors != nil && otherRoom.BuildingFloors != nil && *a.BuildingFloors != *otherRoom.BuildingFloors {
		return false
	}
	if a.RoomsOffered != nil && otherRoom.RoomsOffered != nil && *a.RoomsOffered != *otherRoom.RoomsOffered {
		return false
	}

	if !isAreaSimilar(a.AreaRoom, otherRoom.AreaRoom, areaTotalRoomThresholdPercent, minAreaTotalRoomDifference, maxAreaTotalRoomDifference) {
		return false
	}

	return true
}
