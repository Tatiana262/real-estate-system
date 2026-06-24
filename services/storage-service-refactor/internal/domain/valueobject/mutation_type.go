package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type MutationType string

const (
	MutationNone   MutationType = ""
	MutationNew    MutationType = "new"
	MutationUpdate MutationType = "update"
)

func NewMutationType(s string) (MutationType, error) {
	m := MutationType(s)
	if !m.isValid() {
		return "", errorsx.ErrMutationTypeValidation
	}
	return m, nil
}

func (m MutationType) isValid() bool {
	switch m {
	case MutationNone, MutationNew, MutationUpdate:
		return true
	}
	return false
}

func (m MutationType) String() string {
	return string(m)
}
