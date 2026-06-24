package tokenadapter

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"authentication-service/internal/contextkeys"
	"authentication-service/internal/domain/entity"

	"authentication-service/internal/service/outgoingport"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenService struct {
	signingKey []byte
}

func NewTokenService(signingKey string) (*TokenService, error) {
	if signingKey == "" {
		return nil, fmt.Errorf("JWT signing key cannot be empty")
	}
	return &TokenService{signingKey: []byte(signingKey)}, nil
}

type jwtCustomClaims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

// GenerateAccessToken создает короткоживущий JWT с уникальным JTI
func (s *TokenService) GenerateAccessToken(ctx context.Context, user *entity.User, ttl time.Duration) (string, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TokenService",
		"method":    "GenerateAccessToken",
		"user_id":   user.ID.String(),
		"ttl":       ttl.String(),
	})

	logger.Debug(ctx, "Generating new access token", nil)

	// Генерируем уникальный идентификатор для этого конкретного токена
	jti := uuid.New().String()
	now := time.Now()

	claims := &jwtCustomClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti, // Тот самый JTI для Blacklist'а
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "auth-service",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.signingKey)
	if err != nil {
		// logger.Error(ctx, "Failed to sign token", err, nil)
		return "", fmt.Errorf("%w: %v", outgoingport.ErrTokenCreation, err)
	}

	logger.Debug(ctx, "Access token generated successfully", nil)
	return signedToken, nil
}

func (s *TokenService) GenerateRefreshToken() (string, error) {
	// 32 байта криптографически стойкой случайной последовательности
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate random bytes for refresh token: %w", err)
	}

	// Кодируем в Base64 URL-safe, чтобы строку было безопасно передавать в куках
	return base64.URLEncoding.EncodeToString(b), nil
}

func (s *TokenService) ValidateToken(ctx context.Context, tokenString string) (*entity.Claims, error) {
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"component": "TokenService",
		"method":    "ValidateToken",
	})

	logger.Debug(ctx, "Attempting to validate access token", nil)

	token, err := jwt.ParseWithClaims(tokenString, &jwtCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Проверяем, что метод подписи - HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			alg := token.Header["alg"]
			logger.Error(ctx, "Unexpected signing method detected", fmt.Errorf("algorithm %v is not HS256", alg), outgoingport.Fields{"algorithm": alg})
			return nil, fmt.Errorf("unexpected signing method: %v", alg)
		}
		return s.signingKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			logger.Warn(ctx, "Token has expired", nil)
		} else {
			logger.Error(ctx, "Invalid token format or signature", err, nil)
		}
		// Возвращаем доменную ошибку (она одинаковая и для протухшего, и для поддельного токена в целях безопасности)
		return nil, outgoingport.ErrTokenInvalid
	}

	if claims, ok := token.Claims.(*jwtCustomClaims); ok && token.Valid {
		logger.Debug(ctx, "Token mathematically validated successfully", outgoingport.Fields{
			"jti":     claims.ID,
			"user_id": claims.UserID.String(),
		})

		// Возвращаем чистую доменную сущность
		return &entity.Claims{
			JTI:       claims.ID,
			UserID:    claims.UserID,
			Email:     claims.Email,
			Role:      claims.Role,
			ExpiresAt: claims.ExpiresAt.Time, // Достаем время из jwt.NumericDate
		}, nil
	}

	logger.Error(ctx, "Token was parsed without error, but claims type assertion failed", nil, nil)
	return nil, outgoingport.ErrTokenInvalid
}
