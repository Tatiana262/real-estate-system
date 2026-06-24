package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type SellerType string

const (
	SellerTypeOwner     SellerType = "owner"
	SellerTypeAgency    SellerType = "agency"
	SellerTypeDeveloper SellerType = "developer"
	SellerTypeUnknown   SellerType = "unknown"
)

func NewSellerType(s string) (SellerType, error) {
	st := SellerType(s) 

	if !st.isValid() {
		return "", errorsx.ErrInvalidSellerType
	}
	return st, nil
}

func (st SellerType) isValid() bool {
	switch st {
	case SellerTypeOwner, SellerTypeAgency, SellerTypeDeveloper, SellerTypeUnknown:
		return true
	}
	return false
}
