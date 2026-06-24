package outgoingport

import "errors"

var (
	ErrDatabaseAccess     = errors.New("database error")
	ErrTokenCreation     = errors.New("token creation error")
	ErrNotFound           = errors.New("user not found")
	ErrTokenInvalid      = errors.New("invalid jwt token")
)
