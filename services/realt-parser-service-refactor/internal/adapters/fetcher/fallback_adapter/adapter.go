package fallbackadapter

import (
	"context"
	"errors"
	"sync"
	"time"

	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/domain/valueobject"
	"realt-parser-service-refactor/internal/service/outgoingport"
)

const (
	ShortCooldownTimeout = 10 * time.Minute
	LongCooldownTimeout = 1 * time.Hour

	RetryAttempts = 5
)


type FallbackAdapter struct {
	primary   outgoingport.Fetcher   
	secondary outgoingport.Fetcher    
	logger    outgoingport.LoggerPort 

	// Состояние предохранителя
	mu             sync.RWMutex 
	isPrimaryDown  bool        
	lastFailedTime time.Time    
	retryCount     int          // Сколько раз мы давали шанс после падения
}

func NewFallbackAdapter(primary, secondary outgoingport.Fetcher, logger outgoingport.LoggerPort) *FallbackAdapter {
	return &FallbackAdapter{
		primary:   primary,
		secondary: secondary,
		logger:    logger,
	}
}

// Проверяем, стоит ли вообще пытаться вызвать фетчер
func (a *FallbackAdapter) shouldTryPrimary() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	// 2. Если он в обычном режиме работы — пробуем
	if !a.isPrimaryDown {
		return true
	}

	return time.Since(a.lastFailedTime) > a.getCooldown()
}

func (a *FallbackAdapter) getCooldown() time.Duration {
	if a.retryCount >= RetryAttempts {
		return LongCooldownTimeout
	}
	return ShortCooldownTimeout
}

// Помечаем, что попытка через прокси провалилась
func (a *FallbackAdapter) recordFailure(ctx context.Context, err error) {
	if ctx.Err() != nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.isPrimaryDown = true
	a.lastFailedTime = time.Now()
	a.retryCount++ // Увеличиваем счетчик неудачных шансов

	a.logger.Warn(ctx, "Primary fetcher infrastructure failure. Switching to fallback.", outgoingport.Fields{
		"retry_attempt": a.retryCount,
		"error_msg":     err.Error(),
	})
}

// Помечаем успех (сбрасываем все счетчики)
func (a *FallbackAdapter) recordSuccess(ctx context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.isPrimaryDown {
		a.isPrimaryDown = false
		a.retryCount = 0 // Сбрасываем счетчик, так как фетчер ожил!
		a.logger.Info(ctx, "Primary fetcher is healthy again.", nil)
	}
}

func (a *FallbackAdapter) FetchDetails(ctx context.Context, adURL string, adId int64) (*entity.RawListing, error) {
	if !a.shouldTryPrimary() {
		return a.secondary.FetchDetails(ctx, adURL, adId)
	}

	record, err := a.primary.FetchDetails(ctx, adURL, adId)
	if err != nil {
		if ctx.Err() != nil {
			return nil, err
		}

		// ИСПРАВЛЕНИЕ: Проверяем тип ошибки!
		if errors.Is(err, outgoingport.ErrFetchInfrastructureFailure) || errors.Is(err, outgoingport.ErrRateLimit) {
			a.recordFailure(ctx, err)
			return a.secondary.FetchDetails(ctx, adURL, adId)
		}

		// Если это бизнес-ошибка (404, парсинг) - просто возвращаем ее
		return nil, err
	}

	a.recordSuccess(ctx)
	return record, nil
}

func (a *FallbackAdapter) FetchSingleSourceLinks(
	ctx context.Context,
	category valueobject.Category,
	location valueobject.Location,
	sourceType valueobject.SourceType,
	handle outgoingport.FetchHandler,
) error {
	if !a.shouldTryPrimary() {
		return a.secondary.FetchSingleSourceLinks(ctx, category, location, sourceType, handle)
	}

	err := a.primary.FetchSingleSourceLinks(ctx, category, location, sourceType, handle)
	if err != nil {
		if ctx.Err() != nil {
			return err
		}

		if errors.Is(err, outgoingport.ErrFetchInfrastructureFailure) || errors.Is(err, outgoingport.ErrRateLimit) {
			a.recordFailure(ctx, err)
			a.logger.Warn(ctx, "Infrastructure failure detected, switching to secondary", outgoingport.Fields{
				"error": err.Error(),
			})
			return a.secondary.FetchSingleSourceLinks(ctx, category, location, sourceType, handle)
		}

		return err
	}

	a.recordSuccess(ctx)
	return nil
}
