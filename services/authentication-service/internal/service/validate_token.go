package service

import (
	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"
	"authentication-service/internal/domain/errorsx"
	"authentication-service/internal/service/outgoingport"
	"context"
)

type ValidateTokenService struct {
	tokenSvc outgoingport.TokenService
	tokenRepo outgoingport.TokenRepository
}

func NewValidateTokenService(tokenSvc outgoingport.TokenService, tokenRepo outgoingport.TokenRepository) *ValidateTokenService {
	return &ValidateTokenService{
		tokenSvc: tokenSvc,
		tokenRepo: tokenRepo,
	}
}

func (uc *ValidateTokenService) Validate(ctx context.Context, tokenString string) (*entity.Claims, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"service": "ValidateTokenService",
	})
	
	logger.Debug(ctx, "Validating token", nil)

	claims, err := uc.tokenSvc.ValidateToken(ctx, tokenString)
	if err != nil {
		logger.Warn(ctx, "Token validation failed", nil)
		return nil, err
	}

	isBlacklisted, err := uc.tokenRepo.IsAccessTokenBlacklisted(ctx, claims.JTI)
	if err != nil {
		logger.Error(ctx, "Checking blacklist failed", err, nil)
		return nil, err // Ошибка БД
	}
	if isBlacklisted {
		return nil, errorsx.ErrTokenConflict // Токен в черном списке!
	}
	
	logger.Info(ctx, "Token validated successfully", outgoingport.Fields{
		"user_id": claims.UserID.String(),
		"role":    claims.Role,
	})
	return claims, nil
}