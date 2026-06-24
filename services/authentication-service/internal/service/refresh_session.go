package service

import (
	"context"
	"time"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"
	"authentication-service/internal/domain/errorsx"
	"authentication-service/internal/service/outgoingport"
)

type RefreshSessionService struct {
	userRepo       outgoingport.UserRepository
	tokenRepo      outgoingport.TokenRepository
	tokenSvc       outgoingport.TokenService
	accessTokenTTL time.Duration
	refreshTTL     time.Duration
}

func NewRefreshSessionService(
	uRepo outgoingport.UserRepository,
	tRepo outgoingport.TokenRepository,
	tSvc outgoingport.TokenService,
	accTTL, refTTL time.Duration,
) *RefreshSessionService {
	return &RefreshSessionService{
		userRepo:       uRepo,
		tokenRepo:      tRepo,
		tokenSvc:       tSvc,
		accessTokenTTL: accTTL,
		refreshTTL:     refTTL,
	}
}

func (uc *RefreshSessionService) Refresh(ctx context.Context, oldRefreshToken string) (*entity.TokenPair, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "RefreshSessionService",
	})

	userIDStr, err := uc.tokenRepo.GetUserIDByRefreshToken(ctx, oldRefreshToken)
	if err != nil {
		logger.Error(ctx, "Failed to get user id by refresh token", err, nil)
		return nil, errorsx.ErrTokenConflict
	}

	err = uc.tokenRepo.DeleteRefreshToken(ctx, oldRefreshToken)
	if err != nil {
		logger.Error(ctx, "Failed to delete refresh token", err, nil)
	}

	user, err := uc.userRepo.FindByID(ctx, userIDStr)
	if err != nil {
		logger.Error(ctx, "Failed to find user by id", err, nil)
		return nil, err
	}

	// 4. Генерируем НОВУЮ пару
	newRefreshToken, err := uc.tokenSvc.GenerateRefreshToken()
	if err != nil {
		logger.Error(ctx, "Failed to generate refresh token", err, nil)
		return nil, err
	}

	newAccessToken, err := uc.tokenSvc.GenerateAccessToken(ctx, user, uc.accessTokenTTL)
	if err != nil {
		logger.Error(ctx, "Failed to generate access token", err, nil)
		delErr := uc.tokenRepo.DeleteRefreshToken(ctx, newRefreshToken)
		if delErr != nil {
			logger.Error(ctx, "Failed to delete refresh token", delErr, nil)
		}
		return nil, err
	}

	// 5. Сохраняем новый рефреш в Redis
	if err := uc.tokenRepo.StoreRefreshToken(ctx, newRefreshToken, user.ID.String(), uc.refreshTTL); err != nil {
		logger.Error(ctx, "Failed to store refresh token", err, nil)
		return nil, err
	}

	logger.Debug(ctx, "Refreshed successfully", nil)

	return &entity.TokenPair{AccessToken: newAccessToken, RefreshToken: newRefreshToken}, nil
}
