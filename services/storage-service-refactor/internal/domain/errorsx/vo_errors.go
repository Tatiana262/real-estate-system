package errorsx

import "fmt"

var (
	ErrInvalidAdID      = fmt.Errorf("%w: invalid ad id", ErrDomainValidation)
	ErrSourceValidation = fmt.Errorf("%w: invalid value for source", ErrDomainValidation)

	ErrCoordinateValidation = fmt.Errorf("%w: invalid value for coordinate", ErrDomainValidation)

	ErrCurrencyValidation = fmt.Errorf("%w: invalid value for currency", ErrDomainValidation)
	ErrNegativeAmount     = fmt.Errorf("%w: negative value for money", ErrDomainValidation)

	ErrInvalidFloor = fmt.Errorf("%w: invalid value for floor", ErrDomainValidation)
	ErrInvalidArea  = fmt.Errorf("%w: invalid value for area", ErrDomainValidation)
	ErrInvalidYear  = fmt.Errorf("%w: invalid value for year", ErrDomainValidation)

	ErrStatusValidation = fmt.Errorf("%w: invalid value for status", ErrDomainValidation)

	ErrCategoryValidation = fmt.Errorf("%w: invalid value for category", ErrDomainValidation)

	ErrInvalidDealType   = fmt.Errorf("%w: invalid value for deal type", ErrDomainValidation)
	ErrInvalidSellerType = fmt.Errorf("%w: invalid value for seller type", ErrDomainValidation)

	ErrInvalidParsedAt = fmt.Errorf("%w: invalid value for parsed at", ErrDomainValidation)
	ErrInvalidListedAt = fmt.Errorf("%w: invalid value for listed at", ErrDomainValidation)

	ErrLocationValidation = fmt.Errorf("%w: invalid value for location", ErrDomainValidation)

	ErrMutationTypeValidation = fmt.Errorf("%w: invalid value for mutation type", ErrDomainValidation)
)
