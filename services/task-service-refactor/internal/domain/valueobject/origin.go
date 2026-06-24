package valueobject

import "task-service-refactor/internal/domain/errorsx"

type Origin string

const (
	OriginScheduled         Origin = "SCHEDULED"
	OriginOnDemand          Origin = "ON_DEMAND"
	OriginManuallyTriggered Origin = "MANUALLY_TRIGGERED"
)

func NewOrigin(o string) (Origin, error) {
	origin := Origin(o)
	if !origin.isValid() {
		return "", errorsx.ErrOriginValidation
	}
	return origin, nil
}

func (s Origin) isValid() bool {
	switch s {
	case OriginScheduled, OriginOnDemand, OriginManuallyTriggered:
		return true
	}
	return false
}

func (or Origin) String() string { return string(or) }
