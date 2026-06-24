package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type NewBuildingAttributes struct {
	DeveloperName        *string
	IsCompleted          *bool
	DeadlineQuarter      *int
	DeadlineYear         *int
	FloorsMin            *int
	FloorsMax            *int
	IsShareParticipation *bool
	WallMaterialKey      *string
}

// Фабрика
func NewNewBuildingAttributes(
	developerName *string,
	isCompleted *bool,
	deadlineQuarter, deadlineYear *int,
	floorsMin, floorsMax *int,
	isShare *bool,
	wallKey *string,
) (NewBuildingAttributes, error) {

	if deadlineQuarter != nil && (*deadlineQuarter < 1 || *deadlineQuarter > 4) {
		return NewBuildingAttributes{}, errorsx.ErrDomainValidation
	}
	if floorsMin != nil && *floorsMin <= 0 {
		return NewBuildingAttributes{}, errorsx.ErrInvalidFloor
	}
	if floorsMax != nil && *floorsMax <= 0 {
		return NewBuildingAttributes{}, errorsx.ErrInvalidFloor
	}

	return NewBuildingAttributes{
		DeveloperName:        developerName,
		IsCompleted:          isCompleted,
		DeadlineQuarter:      deadlineQuarter,
		DeadlineYear:         deadlineYear,
		FloorsMin:            floorsMin,
		FloorsMax:            floorsMax,
		IsShareParticipation: isShare,
		WallMaterialKey:      wallKey,
	}, nil
}


func (a NewBuildingAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherNB, ok := other.(NewBuildingAttributes)
	if !ok { return false }

	// 1. Имя застройщика (должно совпадать, если указано)
	if a.DeveloperName != nil && otherNB.DeveloperName != nil && *a.DeveloperName != *otherNB.DeveloperName {
		return false
	}

	// 2. Срок сдачи (Год)
	if a.DeadlineYear != nil && otherNB.DeadlineYear != nil && *a.DeadlineYear != *otherNB.DeadlineYear {
		return false
	}

	// 3. Этажность
	if a.FloorsMax != nil && otherNB.FloorsMax != nil && *a.FloorsMax != *otherNB.FloorsMax {
		return false
	}

	return true
}