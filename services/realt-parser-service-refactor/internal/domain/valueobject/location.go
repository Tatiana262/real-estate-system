package valueobject

import "realt-parser-service-refactor/internal/domain/errorsx"

type Location string

const (
	Minsk         = "Minsk"
	MinskRegion   = "Minsk_region"
	BrestRegion   = "Brest_region"
	GrodnoRegion  = "Grodno_region"
	VitebskRegion = "Vitebsk_region"
	GomelRegion   = "Gomel_region"
	MogilevRegion = "Mogilev_region"
)

func NewLocation(l string) (Location, error) {
	loc := Location(l)
	if !loc.isValid() {
		return "", errorsx.ErrLocationValidation	
	}
	return loc, nil
}

func (l Location) isValid() bool {
	switch l {
	case Minsk, MinskRegion, BrestRegion, GrodnoRegion,
		VitebskRegion, GomelRegion, MogilevRegion:
		return true
	}
	return false
}