package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type PriceType string

const (
	PriceTypeTotal     PriceType = "total"
	PriceTypePerM2     PriceType = "per_m2"
	PriceTypePerPerson PriceType = "per_person"
)

func NewPriceType(s string) (PriceType, error) {
	switch PriceType(s) {
	case PriceTypeTotal, PriceTypePerM2, PriceTypePerPerson:
		return PriceType(s), nil
	default:
		return "", errorsx.ErrDomainValidation
	}
}