package aggregate

import (
	"time"

	"task-service-refactor/internal/domain/errorsx"
	"task-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

const MinimumSuccessRateForCompletion = 0.80 

type Task struct {
	id             uuid.UUID
	campaignID     *uuid.UUID // Опционально (для SCHEDULED)
	targetEntityID *uuid.UUID // Опционально (для ON_DEMAND)
	origin         valueobject.Origin

	status   valueobject.Status
	progress valueobject.Progress

	createdAt  time.Time
	updatedAt  time.Time
	finishedAt *time.Time

	userID uuid.UUID
}

// NewTask — фабрика для создания новой задачи
func NewTask(
	id uuid.UUID,
	campaignID *uuid.UUID,
	targetEntityID *uuid.UUID,
	origin valueobject.Origin,
	userID uuid.UUID,
) *Task {
	return &Task{
		id:             id,
		campaignID:     campaignID,
		targetEntityID: targetEntityID,
		origin:         origin,
		status:         valueobject.StatusPending,
		progress:       valueobject.Progress{}, // По умолчанию всё по 0
		createdAt:      time.Now().UTC(),
		updatedAt:      time.Now().UTC(),
		userID:         userID,
	}
}

// RestoreTask для восстановления из БД
func RestoreTask(
	id uuid.UUID,
	campaignID *uuid.UUID,
	targetEntityID *uuid.UUID,
	origin valueobject.Origin,
	status valueobject.Status,
	progress valueobject.Progress,
	createdAt, updatedAt time.Time,
	finishedAt *time.Time,
	userID uuid.UUID,
) *Task {
	return &Task{
		id:             id,
		campaignID:     campaignID,
		targetEntityID: targetEntityID,
		origin:         origin,
		status:         status,
		progress:       progress,
		createdAt:      createdAt,
		updatedAt:      updatedAt,
		finishedAt:     finishedAt,
		userID:         userID,
	}
}


func (t *Task) ResolveIfStale() error {
	if t.status.IsFinished() {
		return errorsx.ErrTaskAlreadyFinished
	}

	now := time.Now().UTC()
	t.finishedAt = &now
	t.updatedAt = now

	// Если мы не знаем объем работы (зависли в PENDING) или прогресс 0 - это точно провал
	if t.status == valueobject.StatusPending {
		t.status = valueobject.StatusFailed
		return nil
	}

	// Считаем текущий процент выполнения
	processedItems := t.progress.New + t.progress.Updated + t.progress.Pinged + t.progress.Errors
	currentRate := float64(processedItems) / float64(t.progress.Expected)

	// Агрегат принимает бизнес-решение
	if currentRate >= MinimumSuccessRateForCompletion {
		t.status = valueobject.StatusCompleted
	} else {
		t.status = valueobject.StatusFailed
	}

	return nil
}


func (t *Task) StartWithExpectation(count int) error {
	if t.status != valueobject.StatusPending {
		return errorsx.ErrInvalidStatusTransition
	}
	if count < 0 {
		return errorsx.ErrNegativeCounter // Новая ошибка
	}
	
	t.progress.Expected = count
	t.updatedAt = time.Now().UTC()

	if count == 0 {
		// Если ждать нечего - сразу успешно закрываем задачу!
		t.status = valueobject.StatusCompleted
		now := time.Now().UTC()
		t.finishedAt = &now
	} else {
		// Если есть объекты - переводим в работу
		t.status = valueobject.StatusRunning
	}

	return nil
}

// IncrementProgress добавляет результаты обработки
func (t *Task) IncrementProgress(new, updated, pinged, errors int) error {
	// if t.status == valueobject.StatusPending {
	// 	return errorsx.ErrTaskNotStartedYet
	// }

	if t.status.IsFinished() {
		return errorsx.ErrTaskAlreadyFinished
	}

	t.progress.New += new
	t.progress.Updated += updated
	t.progress.Pinged += pinged
	t.progress.Errors += errors
	t.updatedAt = time.Now().UTC()

	if t.progress.Expected > 0 {
		processedItems := t.progress.New + t.progress.Updated + t.progress.Pinged + t.progress.Errors
		if processedItems >= t.progress.Expected {
			now := time.Now().UTC()
			t.status = valueobject.StatusCompleted
			t.finishedAt = &now
		}
	}

	return nil
}

// Complete успешно завершает задачу
func (t *Task) Complete() error {
	if t.status.IsFinished() {
		return errorsx.ErrTaskAlreadyFinished
	}

	now := time.Now().UTC()
	t.status = valueobject.StatusCompleted
	t.finishedAt = &now
	t.updatedAt = now
	return nil
}

// Fail завершает задачу с ошибкой
func (t *Task) Fail() error {
	if t.status.IsFinished() {
		return errorsx.ErrTaskAlreadyFinished
	}

	now := time.Now().UTC()
	t.status = valueobject.StatusFailed
	t.finishedAt = &now
	t.updatedAt = now
	return nil
}



func (t *Task) ID() uuid.UUID                  { return t.id }
func (t *Task) Status() valueobject.Status     { return t.status }
func (t *Task) Progress() valueobject.Progress { return t.progress }
func (t *Task) CampaignID() *uuid.UUID         { return t.campaignID }
func (t *Task) TargetEntityID() *uuid.UUID     { return t.targetEntityID }
func (t *Task) Origin() valueobject.Origin                 { return t.origin }

func (t *Task) FinishedAt() *time.Time {
	if !t.status.IsFinished() {
		return nil
	}
	return t.finishedAt
}

func (t *Task) CreatedAt() time.Time           { return t.createdAt }
func (t *Task) UpdatedAt() time.Time           { return t.updatedAt }
func (t *Task) UserID() uuid.UUID              { return t.userID }
