package service

import (
	"context"
	"task-manager/internal/dto"
	"task-manager/internal/repository"
)

type TaskService interface {
	CreateTask(ctx context.Context, request dto.CreateTaskRequestDto) error
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) CreateTask(ctx context.Context, request dto.CreateTaskRequestDto) error {
	return s.repo.Create(ctx, request)
}
