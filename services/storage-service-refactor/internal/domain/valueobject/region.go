package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type Region string

const (
	Minsk         = "Minsk"
	MinskRegion   = "Minsk_region"
	BrestRegion   = "Brest_region"
	GrodnoRegion  = "Grodno_region"
	VitebskRegion = "Vitebsk_region"
	GomelRegion   = "Gomel_region"
	MogilevRegion = "Mogilev_region"
)

func NewRegion(l string) (Region, error) {
	loc := Region(l)
	if !loc.isValid() {
		return "", errorsx.ErrLocationValidation
	}
	return loc, nil
}

func (l Region) isValid() bool {
	switch l {
	case Minsk, MinskRegion, BrestRegion, GrodnoRegion,
		VitebskRegion, GomelRegion, MogilevRegion:
		return true
	}
	return false
}