package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"api-gateway/internal/contextkeys"
	"api-gateway/internal/outgoingport"
	// "bytes"
)

const authTimeout = 10 * time.Second

// Claims - структура, описывающая полезную нагрузку токена, совпадает с Claims из authentication-service
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

type cacheItem struct {
	claims    *Claims
	expiresAt time.Time

}

// Client - клиент для взаимодействия с authentication-service
type Client struct {
	baseURL    string
	httpClient *http.Client

	cacheMu    sync.RWMutex
	tokenCache map[string]cacheItem
	cacheTTL   time.Duration
	stopClean  chan struct{} // Канал для остановки фоновой очистки
}

// NewClient - конструктор клиента
func NewClient(baseURL string) *Client {
	c := &Client{
		baseURL:    baseURL,
		httpClient:  &http.Client{Timeout: authTimeout},

		tokenCache: make(map[string]cacheItem),
		cacheTTL:   1 * time.Minute, // Кэшируем успешный ответ на 1 минуту
		stopClean:  make(chan struct{}),
	}

	go c.startCleanupLoop()
	return c
}

// ValidateToken отправляет токен в заголовках в authentication-service и возвращает claims
func (c *Client) ValidateToken(ctx context.Context, token string) (*Claims, error) {
	logger := contextkeys.LoggerFromContext(ctx)

	if claims, found := c.getFromCache(token); found {
		return claims, nil
	}

	url := c.baseURL + "/api/v1/auth/validate"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		logger.Error(ctx, "Failed to create token validation request", err, nil)
		return nil, fmt.Errorf("failed to create validation request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	traceID := contextkeys.TraceIDFromContext(ctx)
	if traceID != "" {
		req.Header.Set("X-Trace-ID", traceID)
	}


	resp, err := c.httpClient.Do(req)
	if err != nil {
		logger.Error(ctx, "Failed to send validation request to auth service", err, nil)
		return nil, fmt.Errorf("failed to send validation request to auth service: %w", err)
	}
	defer resp.Body.Close()


	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			logger.Warn(ctx, "Token is invalid or expired", nil)
			return nil, fmt.Errorf("token is invalid or expired")
		}

		bodyBytes, _ := io.ReadAll(resp.Body)
		logger.Error(ctx, "Auth service returned non-200 status", err, outgoingport.Fields{
			"status_code": resp.StatusCode,
			"body": string(bodyBytes),
		})
		return nil, fmt.Errorf("auth service returned non-200 status: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var claims Claims
	if err := json.NewDecoder(resp.Body).Decode(&claims); err != nil {
		logger.Error(ctx, "Failed to decode validation token response", err, nil)
		return nil, fmt.Errorf("failed to decode validation response: %w", err)
	}

	c.setInCache(token, &claims)

	return &claims, nil
}



func (c *Client) getFromCache(token string) (*Claims, bool) {
	c.cacheMu.RLock()
	defer c.cacheMu.RUnlock()

	item, found := c.tokenCache[token]
	if !found {
		return nil, false
	}

	// Если время жизни кэша истекло
	if time.Now().After(item.expiresAt) {
		return nil, false
	}

	return item.claims, true
}

func (c *Client) setInCache(token string, claims *Claims) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	c.tokenCache[token] = cacheItem{
		claims:    claims,
		expiresAt: time.Now().Add(c.cacheTTL),
	}
}

// startCleanupLoop раз в 5 минут удаляет протухшие токены из мапы, 
// чтобы Gateway не "съел" всю оперативную память
func (c *Client) startCleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopClean:
			return // Graceful shutdown
		case <-ticker.C:
			now := time.Now()
			c.cacheMu.Lock()
			for token, item := range c.tokenCache {
				if now.After(item.expiresAt) {
					delete(c.tokenCache, token)
				}
			}
			c.cacheMu.Unlock()
		}
	}
}

// Close останавливает фоновую горутину (вызывать при остановке приложения)
func (c *Client) Close() {
	close(c.stopClean)
}
