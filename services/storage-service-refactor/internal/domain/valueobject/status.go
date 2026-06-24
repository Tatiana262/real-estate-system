package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type Status string

const (
	StatusActive   = "active"
	StatusArchived = "archived"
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
	case StatusActive, StatusArchived:
		return true
	}
	return false
}


func (s Status) Status() string {return string(s)}