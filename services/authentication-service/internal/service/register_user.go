package service

import (
	"context"
	"errors"
	"time"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"
	"authentication-service/internal/domain/errorsx"
	"authentication-service/internal/service/outgoingport"
	// "log"
)

type RegisterUserService struct {
	userRepo       outgoingport.UserRepository
	tokenRepo      outgoingport.TokenRepository
	tokenSvc       outgoingport.TokenService
	accessTokenTTL time.Duration
	refreshTTL     time.Duration
}

func NewRegisterUserService(userRepo outgoingport.UserRepository,
	tokenRepo outgoingport.TokenRepository,
	tokenSvc outgoingport.TokenService, accessTokenTTL time.Duration, refTTL time.Duration,
) *RegisterUserService {
	return &RegisterUserService{
		userRepo:       userRepo,
		tokenRepo:      tokenRepo,
		tokenSvc:       tokenSvc,
		accessTokenTTL: accessTokenTTL,
		refreshTTL:     refTTL,
	}
}

func (uc *RegisterUserService) Register(ctx context.Context, email, password string, isAdmin bool) (*entity.User, *entity.TokenPair, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "RegisterUser",
		"email":     email,
	})

	logger.Debug(ctx, "Attempting to register user", nil)

	existingUser, err := uc.userRepo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, outgoingport.ErrNotFound) {
		logger.Error(ctx, "Failed while checking for existing email", err, nil)
		return nil, nil, err
	}
	if existingUser != nil {
		logger.Warn(ctx, "Registration failed: email already in use", nil)
		return nil, nil, errorsx.ErrEmailInUse
	}

	// Создаем нового пользователя (хэширование пароля происходит внутри NewUser)
	user, err := entity.NewUser(email, password, isAdmin)
	if err != nil {
		logger.Error(ctx, "Failed to create new user", err, nil)
		return nil, nil, err
	}

	svcLogger := logger.WithFields(outgoingport.Fields{"user_id": user.ID.String()})

	if err := uc.userRepo.Create(ctx, user); err != nil {
		svcLogger.Error(ctx, "Failed to create user", err, nil)
		return nil, nil, err
	}

	refreshToken, err := uc.tokenSvc.GenerateRefreshToken()
	if err != nil {
		svcLogger.Error(ctx, "Failed to generate refresh token", err, nil)
		return nil, nil, err
	}

	err = uc.tokenRepo.StoreRefreshToken(ctx, refreshToken, user.ID.String(), uc.refreshTTL)
	if err != nil {
		svcLogger.Error(ctx, "Failed to store refresh token", err, nil)
		return nil, nil, err
	}

	accessToken, err := uc.tokenSvc.GenerateAccessToken(ctx, user, uc.accessTokenTTL)
	if err != nil {
		svcLogger.Error(ctx, "Failed to generate access token", err, nil)
		delErr := uc.tokenRepo.DeleteRefreshToken(ctx, refreshToken)
		if delErr != nil {
			svcLogger.Error(ctx, "Failed to delete refresh token", delErr, nil)
		}
		return nil, nil, err
	}

	svcLogger.Info(ctx, "User registered successfully", nil)
	return user, &entity.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
