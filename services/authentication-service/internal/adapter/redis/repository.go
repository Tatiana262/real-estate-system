package redisadapter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	refreshTokenPrefix = "refresh:"
	blacklistPrefix    = "blacklist:"
)

type RedisTokenRepository struct {
	client *redis.Client
}

func NewRedisTokenRepository(client *redis.Client) *RedisTokenRepository {
	return &RedisTokenRepository{
		client: client,
	}
}

// StoreRefreshToken сохраняет Refresh-токен. Ключ - сам токен, значение - ID пользователя.
func (r *RedisTokenRepository) StoreRefreshToken(ctx context.Context, token string, userID string, ttl time.Duration) error {
	key := fmt.Sprintf("%s%s", refreshTokenPrefix, token)

	err := r.client.Set(ctx, key, userID, ttl).Err()
	if err != nil {
		return err
	}

	return nil
}

// GetUserIDByRefreshToken ищет Refresh-токен и возвращает ID пользователя
func (r *RedisTokenRepository) GetUserIDByRefreshToken(ctx context.Context, token string) (string, error) {
	key := fmt.Sprintf("%s%s", refreshTokenPrefix, token)

	userID, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", fmt.Errorf("refresh token not found")
		}
		return "", fmt.Errorf("failed to get refresh token from redis: %w", err)
	}

	return userID, nil
}

// DeleteRefreshToken удаляет Refresh-токен (используется при /refresh и /logout)
func (r *RedisTokenRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	key := fmt.Sprintf("%s%s", refreshTokenPrefix, token)

	err := r.client.Del(ctx, key).Err()
	if err != nil {
		return err
	}

	return nil
}

// BlacklistAccessToken добавляет ID (JTI) Access-токена в черный список до конца его жизни
func (r *RedisTokenRepository) BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error {
	key := fmt.Sprintf("%s%s", blacklistPrefix, jti)

	err := r.client.Set(ctx, key, "revoked", ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to blacklist access token in redis: %w", err)
	}

	return nil
}

// IsAccessTokenBlacklisted проверяет, находится ли JTI в черном списке
func (r *RedisTokenRepository) IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("%s%s", blacklistPrefix, jti)

	err := r.client.Get(ctx, key).Err()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// токен валиден
			return false, nil
		}
		// проблема с Redis
		return false, err
	}

	return true, nil
}
