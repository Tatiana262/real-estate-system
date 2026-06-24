package service

import (
	"authentication-service/internal/contextkeys"
	"authentication-service/internal/service/outgoingport"
	"context"
	"time"
)

type LogoutService struct {
	tokenRepo outgoingport.TokenRepository
	tokenSvc  outgoingport.TokenService
}

func NewLogoutService(tRepo outgoingport.TokenRepository, tSvc outgoingport.TokenService) *LogoutService {
	return &LogoutService{tokenRepo: tRepo, tokenSvc: tSvc}
}

func (uc *LogoutService) Logout(ctx context.Context, accessTokenString string, refreshTokenString string) error {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "LogoutService",
	})
	
	if refreshTokenString != "" {
		delErr := uc.tokenRepo.DeleteRefreshToken(ctx, refreshTokenString)
		if delErr != nil {
			logger.Error(ctx, "Failed to delete refresh token", delErr, nil)
		}
	}

	if accessTokenString != "" {
		claims, err := uc.tokenSvc.ValidateToken(ctx, accessTokenString)
		
		if err == nil {
			
			timeLeft := time.Until(claims.ExpiresAt)
			if timeLeft > 0 {
				setErr := uc.tokenRepo.BlacklistAccessToken(ctx, claims.JTI, timeLeft)
				if setErr != nil {
					logger.Error(ctx, "Failed to blacklist access token", setErr, nil)
				}
			}
		}
	}

	logger.Info(ctx, "User logged out successfully", nil)

	return nil
}