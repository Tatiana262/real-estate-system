package valueobject

import "datalake-service/internal/domain/errorsx"

type Status string

const (
	Active Status   = "active"
	Archived Status = "archived"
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

func (s Status) IsChangedTo(newStatus Status) bool {
	return s != newStatus
}