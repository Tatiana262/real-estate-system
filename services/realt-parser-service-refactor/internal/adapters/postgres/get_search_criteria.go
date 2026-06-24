package postgresadapter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"realt-parser-service-refactor/internal/contextkeys"
	"realt-parser-service-refactor/internal/domain/entity"
	"realt-parser-service-refactor/internal/domain/errorsx"
	"realt-parser-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *PostgresAdapter) GetCriteriaWithProgress(
	ctx context.Context,
	categoryCode string,
	locationCode string,
) (*entity.SearchCriteria, error) {

	// Инфраструктурный таймаут для БД (dbTimeout берется из конфига/констант)
	dbCtx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter":       "PostgresAdapter",
		"method":        "GetCriteriaWithProgress",
		"category_code": categoryCode,
		"location_code": locationCode,
	})

	// Начинаем транзакцию для консистентного чтения (чтобы данные не изменились между двумя селектами)
	tx, err := r.dbPool.Begin(dbCtx)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to begin tx: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer tx.Rollback(context.Background())

	var criteriaID uuid.UUID

	// Получаем ID критерия
	queryCriteria := `
		SELECT sc.id 
		FROM search_criteria sc
		JOIN categories c ON sc.category_id = c.id
		JOIN locations l ON sc.location_id = l.id
		WHERE c.code = $1 AND l.code = $2
	`

	err = tx.QueryRow(dbCtx, queryCriteria, categoryCode, locationCode).Scan(&criteriaID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: invalid category or location code", errorsx.ErrDomainValidation)
		}
		return nil, fmt.Errorf("%w: failed to query search criteria: %v", outgoingport.ErrDatabaseAccess, err)
	}

	// Получаем прогресс (ТОЛЬКО для привязанных источников)
	progresses := make(map[string]time.Time)
	queryProgress := `
		SELECT fs.code, sp.last_ad_time
		FROM search_progress sp
		JOIN fetch_sources fs ON sp.source_id = fs.id
		WHERE sp.criteria_id = $1
	`
	rows, err := tx.Query(dbCtx, queryProgress, criteriaID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to query search progress: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	for rows.Next() {
		var sourceType string
		var lastAdTime time.Time
		if err := rows.Scan(&sourceType, &lastAdTime); err != nil {
			return nil, fmt.Errorf("%w: scan failed: %v", outgoingport.ErrDataUnprocessable, err)
		}
		progresses[sourceType] = lastAdTime
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: rows iteration error: %v", outgoingport.ErrDatabaseAccess, err)
	}

	// Завершаем транзакцию (только чтение, но Commit освобождает ресурсы пула)
	if err := tx.Commit(dbCtx); err != nil {
		return nil, fmt.Errorf("%w: failed to commit transaction: %v", outgoingport.ErrDatabaseAccess, err)
	}

	
	sc, err := entity.RestoreSearchCriteria(criteriaID, categoryCode, locationCode, progresses)
	if err != nil {
		logger.Error(ctx, "Failed to restore search criteria", err, nil)
		return nil, err // Возвращаем ошибку домена (например, ErrDomainValidation)
	}

	return sc, nil
}

// // 1. Меняем сигнатуру интерфейса и метода
// func (r *PostgresAdapter) GetOrCreateCriteriaWithProgress(
// 	ctx context.Context,
// 	categoryCode string,
// 	locationCode string,
// ) (*entity.SearchCriteria, error) {
// 	dbCtx, cancel := context.WithTimeout(ctx, dbTimeout)
// 	defer cancel()

// 	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
// 		"adapter":       "PostgresAdapter",
// 		"method":        "GetOrCreateCriteriaWithProgress",
// 		"category_code": categoryCode,
// 		"location_code": locationCode,
// 	})

// 	tx, err := r.dbPool.Begin(dbCtx)
// 	if err != nil {
// 		return nil, fmt.Errorf("%w: failed to begin tx: %v", outgoingport.ErrDatabaseAccess, err)
// 	}
// 	// ВАЖНО: Rollback должен использовать context.Background() или отдельный таймаут!
// 	defer tx.Rollback(context.Background())

// 	var criteriaID uuid.UUID

// 	// ШАГ 1: Get Or Create (Используем CTE (Common Table Expressions) для атомарности)
// 	// Этот сложный, но красивый запрос делает всё за один проход базы данных:
// 	// Он пытается вставить новую запись. Если такая комбинация уже есть (ON CONFLICT),
// 	// он ничего не делает (DO NOTHING).
// 	// В любом случае, он возвращает ID (через UNION SELECT).
// 	upsertQuery := `
// 		WITH new_criteria AS (
// 			INSERT INTO search_criteria (category_id, location_id)
// 			SELECT c.id, l.id
// 			FROM categories c, locations l
// 			WHERE c.code = $1 AND l.code = $2
// 			ON CONFLICT (category_id, location_id) DO NOTHING
// 			RETURNING id
// 		)
// 		SELECT id FROM new_criteria
// 		UNION ALL
// 		SELECT sc.id 
// 		FROM search_criteria sc
// 		JOIN categories c ON sc.category_id = c.id
// 		JOIN locations l ON sc.location_id = l.id
// 		WHERE c.code = $1 AND l.code = $2
// 		LIMIT 1;
// 	`

// 	err = tx.QueryRow(dbCtx, upsertQuery, categoryCode, locationCode).Scan(&criteriaID)
// 	if err != nil {
// 		if errors.Is(err, pgx.ErrNoRows) {
// 			// если categoryCode или locationCode не существуют в справочниках
// 			return nil, fmt.Errorf("%w: invalid category or location code", errorsx.ErrDomainValidation)
// 		}
// 		return nil, fmt.Errorf("%w: failed to upsert criteria: %v", outgoingport.ErrDatabaseAccess, err)
// 	}

// 	// Получаем прогресс
// 	progresses := make(map[string]time.Time)
// 	queryProgress := `
// 		SELECT fs.code, sp.last_ad_time
// 		FROM search_progress sp
// 		JOIN fetch_sources fs ON sp.source_id = fs.id
// 		WHERE sp.criteria_id = $1
// 	`
// 	rows, err := tx.Query(dbCtx, queryProgress, criteriaID)
// 	if err != nil {
// 		return nil, fmt.Errorf("%w: failed to query search progress: %v", outgoingport.ErrDatabaseAccess, err)
// 	}
// 	defer rows.Close()

// 	for rows.Next() {
// 		var sourceType string
// 		var lastAdTime time.Time
// 		if err := rows.Scan(&sourceType, &lastAdTime); err != nil {
// 			return nil, fmt.Errorf("%w: scan failed: %v", outgoingport.ErrDataUnprocessable, err)
// 		}
// 		progresses[sourceType] = lastAdTime
// 	}
// 	if err := rows.Err(); err != nil {
// 		return nil, fmt.Errorf("%w: rows iteration error: %v", outgoingport.ErrDatabaseAccess, err)
// 	}

// 	if err := tx.Commit(dbCtx); err != nil {
// 		return nil, fmt.Errorf("%w: failed to commit transaction: %v", outgoingport.ErrDatabaseAccess, err)
// 	}

// 	// ШАГ 3: Восстанавливаем доменную сущность
// 	sc, err := entity.RestoreSearchCriteria(criteriaID, categoryCode, locationCode, progresses)
// 	if err != nil {
// 		logger.Error(ctx, "Failed to restore search criteria", err, nil)
// 		return nil, err
// 	}

// 	return sc, nil
// }

// func (r *PostgresAdapter) GetSearchCriteriaById(ctx context.Context, id uuid.UUID) (*entity.SearchCriteria, error) {
// 	dbCtx, cancel := context.WithTimeout(ctx, dbTimeout)
// 	defer cancel()

// 	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
// 		"adapter":     "PostgresAdapter",
// 		"method":      "GetSearchCriteriaById",
// 		"criteria_id": id,
// 	})

// 	tx, err := r.dbPool.Begin(dbCtx)
// 	if err != nil {
// 		return nil, fmt.Errorf("%w: failed to begin transaction: %v", outgoingport.ErrDatabaseAccess, err)
// 	}
// 	defer tx.Rollback(ctx)

// 	var categoryCode, locationCode string
// 	queryCriteria := `
// 		SELECT c.code, l.code
// 		FROM search_criteria sc
// 		JOIN categories c ON sc.category_id = c.id
// 		JOIN locations l ON sc.location_id = l.id
// 		WHERE sc.id = $1
// 	`
// 	err = tx.QueryRow(dbCtx, queryCriteria, id).Scan(&categoryCode, &locationCode)
// 	if err != nil {
// 		if errors.Is(err, pgx.ErrNoRows) {
// 			return nil, errorsx.ErrSearchCriteriaNotFound
// 		}
// 		return nil, fmt.Errorf("%w: failed to query search criteria: %v", outgoingport.ErrDatabaseAccess, err)
// 	}

// 	progresses := make(map[string]time.Time)
// 	queryProgress := `
// 		SELECT fs.code, sp.last_ad_time
// 		FROM search_progress sp
// 		JOIN fetch_sources fs ON sp.source_id = fs.id
// 		WHERE sp.criteria_id = $1
// 	`
// 	rows, err := tx.Query(dbCtx, queryProgress, id)
// 	if err != nil {
// 		return nil, fmt.Errorf("%w: failed to query search progress: %v", outgoingport.ErrDatabaseAccess, err)
// 	}
// 	defer rows.Close()

// 	for rows.Next() {
// 		var sourceType string
// 		var lastAdTime time.Time
// 		if err := rows.Scan(&sourceType, &lastAdTime); err != nil {
// 			return nil, fmt.Errorf("%w: scan failed: %v", outgoingport.ErrDataUnprocessable, err)
// 		}
// 		progresses[sourceType] = lastAdTime
// 	}
// 	if err := rows.Err(); err != nil {
// 		return nil, fmt.Errorf("%w: rows iteration error: %v", outgoingport.ErrDatabaseAccess, err)
// 	}

// 	if err := tx.Commit(dbCtx); err != nil {
// 		return nil, fmt.Errorf("%w: failed to commit transaction: %v", outgoingport.ErrDatabaseAccess, err)
// 	}

// 	sc, err := entity.RestoreSearchCriteria(id, categoryCode, locationCode, progresses)
// 	if err != nil {
// 		logger.Error(ctx, "Failed to create search criteria", err, nil)
// 		return nil, err
// 	}

// 	return sc, nil
// }
