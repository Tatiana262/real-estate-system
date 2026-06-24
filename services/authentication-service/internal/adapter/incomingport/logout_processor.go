package incomingport

import "context"

type LogoutProcessor interface {
	Logout(ctx context.Context, accessTokenString string, refreshTokenString string) error 
}
