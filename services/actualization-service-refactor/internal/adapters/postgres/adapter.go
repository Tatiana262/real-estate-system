package postgresadapter

import (
	"fmt"
	"time"

	"actualization-service-refactor/internal/domain/aggregate"
	"actualization-service-refactor/internal/domain/valueobject"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 10 * time.Second

type CampaignRepository struct {
	dbPool *pgxpool.Pool
}

func NewCampaignRepository(dbPool *pgxpool.Pool) (*CampaignRepository, error) {
	if dbPool == nil {
		return nil, fmt.Errorf("dbPool cannot be nil")
	}
	return &CampaignRepository{dbPool: dbPool}, nil
}

// scanner объединяет pgx.Row (от QueryRow) и pgx.Rows (от Query),
type scanner interface {
	Scan(dest ...any) error
}

// scanRowToDomain преобразует сырые данные БД в богатую доменную модель
func (r *CampaignRepository) scanRowToDomain(s scanner) (*aggregate.Campaign, error) {
	var (
		id              uuid.UUID
		sourceCode      string
		categoryCode    string
		locationCode    string
		strategyCode    string
		intervalMinutes int
		batchSize       int
		isActive        bool
		lastRunAtPtr    *time.Time // pgx сам замапит SQL NULL в nil
		createdBy       uuid.UUID
	)

	err := s.Scan(
		&id, &sourceCode, &categoryCode, &locationCode,
		&strategyCode,
		&intervalMinutes, &batchSize, &isActive, &lastRunAtPtr, &createdBy,
	)
	if err != nil {
		return nil, outgoingport.ErrDatabaseAccess
	}

	// 1. Создаем Value Objects
	target, err := valueobject.NewTarget(sourceCode, categoryCode, locationCode)
	if err != nil {
		return nil, fmt.Errorf("invalid target in db (id=%s): %w", id, err)
	}

	strategy, err := valueobject.NewStrategy(strategyCode)
	if err != nil {
		return nil, fmt.Errorf("invalid strategy in db (id=%s): %w", id, err)
	}

	// 2. Распаковываем указатель на время обратно в доменный zero-value
	var lastRunAt time.Time
	if lastRunAtPtr != nil {
		lastRunAt = *lastRunAtPtr
	}

	// 3. Восстанавливаем Агрегат
	campaign := aggregate.RestoreCampaign(
		id,
		target,
		strategy,
		intervalMinutes,
		batchSize,
		isActive,
		lastRunAt,
		createdBy,
	)

	return campaign, nil
}

// timeToPtr преобразует zero-value time.Time в nil,
// чтобы pgx записал в базу чистый NULL
func timeToPtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}
