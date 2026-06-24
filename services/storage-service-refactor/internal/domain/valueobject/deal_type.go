package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type DealType string

const (
	DealTypeSale      DealType = "sale"
	DealTypeRent      DealType = "rent"
	DealTypeDailyRent DealType = "daily_rent"
)

func NewDealType(s string) (DealType, error) {
	dt := DealType(s) 
	if !dt.isValid() {
		return "", errorsx.ErrInvalidDealType
	}
	return dt, nil
}

func (dt DealType) isValid() bool {
	switch dt {
	case DealTypeSale, DealTypeRent, DealTypeDailyRent:
		return true
	}
	return false
}