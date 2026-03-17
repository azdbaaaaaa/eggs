package repository

import (
	"context"

	"screenplay/internal/model"
)

// GenerationTaskRepository defines operations on async generation tasks.
type GenerationTaskRepository interface {
	Create(ctx context.Context, t *model.GenerationTask) error
	FindByID(ctx context.Context, id string) (*model.GenerationTask, error)
	ListByProject(ctx context.Context, projectID string, limit, offset int64) ([]*model.GenerationTask, error)
	UpdateStatus(ctx context.Context, id, status string, progress int, errMsg string) error
}

