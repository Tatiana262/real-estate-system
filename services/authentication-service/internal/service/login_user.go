package service

import (
	"context"
	"fmt"
	"time"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"
	"authentication-service/internal/domain/errorsx"
	"authentication-service/internal/service/outgoingport"
)

type LoginUserService struct {
	userRepo       outgoingport.UserRepository
	tokenRepo      outgoingport.TokenRepository
	tokenSvc       outgoingport.TokenService
	accessTokenTTL time.Duration
	refreshTTL     time.Duration
}

func NewLoginUserService(userRepo outgoingport.UserRepository,
	tokenRepo outgoingport.TokenRepository,
	tokenSvc outgoingport.TokenService, accessTokenTTL time.Duration, refTTL time.Duration,
) *LoginUserService {
	return &LoginUserService{
		userRepo:       userRepo,
		tokenRepo:      tokenRepo,
		tokenSvc:       tokenSvc,
		accessTokenTTL: accessTokenTTL,
		refreshTTL:     refTTL,
	}
}

func (uc *LoginUserService) Login(ctx context.Context, email, password string) (*entity.User, *entity.TokenPair, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "LoginUserService",
		"email":     email,
	})

	// Находим пользователя по email
	user, err := uc.userRepo.FindByEmail(ctx, email)
	if err != nil {
		logger.Error(ctx, "Failed to find user by email", err, nil)
		return nil, nil, err
	}

	svcLogger := logger.WithFields(outgoingport.Fields{"user_id": user.ID.String()})

	// Проверяем пароль
	if err := user.CheckPassword(password); err != nil {
		svcLogger.Warn(ctx, "Login failed: invalid credentials", nil)
		return nil, nil, fmt.Errorf("%w: %v", errorsx.ErrInvalidCredentials, err)
	}

	refreshToken, err := uc.tokenSvc.GenerateRefreshToken()
	if err != nil {
		svcLogger.Error(ctx, "Failed to generate refresh token after successful login", err, nil)
		return nil, nil, err
	}

	if err := uc.tokenRepo.StoreRefreshToken(ctx, refreshToken, user.ID.String(), uc.refreshTTL); err != nil {
		svcLogger.Error(ctx, "Failed to store refresh token", err, nil)
		return nil, nil, err
	}

	// 3. Генерируем Access Token
	accessToken, err := uc.tokenSvc.GenerateAccessToken(ctx, user, uc.accessTokenTTL)
	if err != nil {
		svcLogger.Error(ctx, "Failed to generate access token after successful login", err, nil)
		delErr := uc.tokenRepo.DeleteRefreshToken(ctx, refreshToken)
		if delErr != nil {
			svcLogger.Error(ctx, "Failed to delete refresh token", delErr, nil)
		}
		return nil, nil, err
	}

	svcLogger.Info(ctx, "User logged in successfully", nil)
	return user, &entity.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
