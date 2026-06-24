package errorsx

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailInUse        = errors.New("email already in use")

	ErrTokenConflict       = errors.New("token conflict")                
)