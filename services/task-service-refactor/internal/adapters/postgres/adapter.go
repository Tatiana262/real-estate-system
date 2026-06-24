package postgresadapter

import (
	"fmt"
	"time"

	"task-service-refactor/internal/domain/aggregate"
	"task-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 10 * time.Second

type TaskRepository struct {
	dbPool *pgxpool.Pool
}

func NewTaskRepository(dbPool *pgxpool.Pool) (*TaskRepository, error) {
	if dbPool == nil {
		return nil, fmt.Errorf("dbPool cannot be nil")
	}
	return &TaskRepository{dbPool: dbPool}, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func (r *TaskRepository) scanRowToDomain(s scanner) (*aggregate.Task, error) {
	var (
		id             uuid.UUID
		campaignID     *uuid.UUID // pgx понимает указатели для NULL
		targetEntityID *uuid.UUID
		originStr      string
		statusStr      string

		expected int
		new      int
		updated  int
		pinged   int
		errorsC  int

		createdAt  time.Time
		updatedAt  time.Time
		finishedAt *time.Time
		userID     uuid.UUID
	)

	err := s.Scan(
		&id, &campaignID, &targetEntityID, &originStr, &statusStr,
		&expected, &new, &updated, &pinged, &errorsC,
		&createdAt, &updatedAt, &finishedAt, &userID,
	)
	if err != nil {
		return nil, err
	}

	// Восстанавливаем Value Objects
	origin, err := valueobject.NewOrigin(originStr)
	if err != nil {
		return nil, err
	}
	status, err := valueobject.NewStatus(statusStr)
	if err != nil {
		return nil, err
	}

	progress := valueobject.Progress{
		Expected: expected,
		New:      new,
		Updated:  updated,
		Pinged:   pinged,
		Errors:   errorsC,
	}

	// Восстанавливаем агрегат через специальный конструктор RestoreTask
	task := aggregate.RestoreTask(
		id,
		campaignID,
		targetEntityID,
		origin,
		status,
		progress,
		createdAt,
		updatedAt,
		finishedAt,
		userID,
	)

	return task, nil
}
