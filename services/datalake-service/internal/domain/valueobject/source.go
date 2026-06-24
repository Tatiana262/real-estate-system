package valueobject

import "datalake-service/internal/domain/errorsx"

type Source string

const (
	KufarSource Source = "kufar"
	RealtSource Source = "realt"
)

func NewSource(s string) (Source, error) {
	src := Source(s)
	if !src.isValid() {
		return "", errorsx.ErrSourceValidation
	}
	return src, nil
}

func (s Source) isValid() bool {
	switch s {
	case KufarSource, RealtSource:
		return true
	}
	return false
}

func (s Source) String() string {
	return string(s)
}
