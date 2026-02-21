package repository

import (
	"context"
	"database/sql"
	"task-manager/internal/dto"
)

type TaskRepository interface {
	Create(ctx context.Context, request dto.CreateTaskRequestDto) error
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, request dto.CreateTaskRequestDto) error {
	query := `
		INSERT INTO tasks (user_id, title, description, status)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.ExecContext(ctx, query,
		request.UserID,
		request.Title,
		request.Description,
		request.Status,
	)

	return err
}
