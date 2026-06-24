package valueobject

import "task-service-refactor/internal/domain/errorsx"

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusRunning   Status = "RUNNING"
	StatusCompleted Status = "COMPLETED"
	StatusFailed    Status = "FAILED"
)

func NewStatus(s string) (Status, error) {
	status := Status(s)
	if !status.isValid() {
		return "", errorsx.ErrStatusValidation
	}
	return status, nil
}

func (s Status) isValid() bool {
	switch s {
	case StatusPending, StatusRunning, StatusCompleted, StatusFailed:
		return true
	}
	return false
}

func (s Status) String() string { return string(s) }

// IsFinished проверяет, является ли статус финальным
func (s Status) IsFinished() bool {
	return s == StatusCompleted || s == StatusFailed
}
