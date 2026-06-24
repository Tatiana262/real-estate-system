package aggregate

import (
	"time"

	"actualization-service-refactor/internal/domain/errorsx"
	"actualization-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

const manualRunCooldown = 5 * time.Minute

type Campaign struct {
	id       uuid.UUID
	target   valueobject.Target
	strategy valueobject.Strategy

	interval  time.Duration
	batchSize int
	isActive  bool
	lastRunAt time.Time // Если time.IsZero() — значит кампания еще не запускалась

	createdBy uuid.UUID
}

// NewCampaign — фабрика для создания НОВОЙ кампании.
func NewCampaign(
	id uuid.UUID,
	target valueobject.Target,
	strategy valueobject.Strategy,
	intervalMinutes int,
	batchSize int,
	createdBy uuid.UUID,
) (*Campaign, error) {
	if intervalMinutes <= 0 {
		return nil, errorsx.ErrInvalidInterval
	}

	if (strategy == valueobject.StrategyActualizeActive || strategy == valueobject.StrategyActualizeArch) && batchSize <= 0 {
		return nil, errorsx.ErrInvalidBatchSize // Нужно добавить в errorsx
	}

	return &Campaign{
		id:        id,
		target:    target,
		strategy:  strategy,
		interval:  time.Duration(intervalMinutes) * time.Minute,
		isActive:  true,        // По умолчанию кампания активна
		lastRunAt: time.Time{}, // Инициализируем нулевым временем (ни разу не запускалась)
		batchSize: batchSize,
		createdBy: createdBy,
	}, nil
}

// RestoreCampaign используется репозиторием (БД) для восстановления существующего агрегата.
func RestoreCampaign(
	id uuid.UUID,
	target valueobject.Target,
	strategy valueobject.Strategy,
	intervalMinutes int,
	batchSize int,
	isActive bool,
	lastRunAt time.Time,
	createdBy uuid.UUID,
) *Campaign {
	return &Campaign{
		id:        id,
		target:    target,
		strategy:  strategy,
		interval:  time.Duration(intervalMinutes) * time.Minute,
		batchSize: batchSize,
		isActive:  isActive,
		lastRunAt: lastRunAt,
		createdBy: createdBy,
	}
}

// IsDueForExecution проверяет, пришло ли время для ПЛАНОВОГО запуска.
// func (c *Campaign) IsDueForExecution(now time.Time) bool {
// 	if !c.isActive {
// 		return false
// 	}

// 	// Если никогда не запускалась - пора запускать
// 	if c.lastRunAt.IsZero() {
// 		return true
// 	}

// 	nextRun := c.lastRunAt.Add(c.interval)
// 	// Время пришло, если now >= nextRun
// 	return !now.Before(nextRun)
// }

func (c *Campaign) RecordScheduledExecution(now time.Time) error {
	if !c.isActive {
		return errorsx.ErrCampaignInactive
	}
	
	c.lastRunAt = now
	return nil
}

func (c *Campaign) RecordManualExecution(now time.Time) error {
	// Если кампания уже запускалась, проверяем, прошло ли достаточно времени
	if !c.lastRunAt.IsZero() {
		timeSinceLastRun := now.Sub(c.lastRunAt)
		if timeSinceLastRun < manualRunCooldown {
			return errorsx.ErrCooldownActive
		}
	}

	c.lastRunAt = now
	return nil
}

// Pause ставит кампанию на паузу.
func (c *Campaign) Pause() {
	c.isActive = false
}

// Activate возобновляет кампанию.
func (c *Campaign) Activate() {	//now time.Time
	c.isActive = true
	// c.lastRunAt = now // Сбрасываем таймер!
}

// UpdateInterval изменяет частоту запусков.
func (c *Campaign) UpdateInterval(minutes int) error {
	if minutes <= 0 {
		return errorsx.ErrInvalidInterval
	}
	c.interval = time.Duration(minutes) * time.Minute
	return nil
}

func (c *Campaign) UpdateBatchSize(size int) error {
	if c.strategy == valueobject.StrategySearchNew {
		c.batchSize = 0
		return nil
	}

	if size <= 0 {
		return errorsx.ErrInvalidBatchSize
	}

	c.batchSize = size
	return nil
}

// --- Геттеры для чтения данных (для сохранения в БД или формирования DTO) ---
func (c *Campaign) ID() uuid.UUID                  { return c.id }
func (c *Campaign) Target() valueobject.Target     { return c.target }
func (c *Campaign) Strategy() valueobject.Strategy { return c.strategy }
func (c *Campaign) IntervalMinutes() int           { return int(c.interval.Minutes()) }
func (c *Campaign) IsActive() bool                 { return c.isActive }
func (c *Campaign) LastRunAt() time.Time           { return c.lastRunAt }
func (c *Campaign) BatchSize() int                 { return c.batchSize }
func (c *Campaign) CreatedBy() uuid.UUID           { return c.createdBy }
