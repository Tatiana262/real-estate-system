package valueobject

import "realt-parser-service-refactor/internal/domain/errorsx"

type Status string

const (
	Active   = "active"
	Archived = "archived"
)

func NewStatus(s string) (Status, error) {
	st := Status(s)
	if !st.isValid() {
		return "", errorsx.ErrStatusValidation
	}
	return st, nil
}

func (s Status) isValid() bool {
	switch s {
	case Active, Archived:
		return true
	}
	return false
}