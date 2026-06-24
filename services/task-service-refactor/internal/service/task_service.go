package service

import "task-service-refactor/internal/service/outgoingport"

type TaskService struct {
	repo outgoingport.TaskRepository
	notifier outgoingport.TaskNotifier
}

func NewTaskService(repo outgoingport.TaskRepository, notifier outgoingport.TaskNotifier) *TaskService {
	return &TaskService{
		repo: repo,
		notifier: notifier,
	}
}
