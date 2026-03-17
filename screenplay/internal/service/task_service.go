package service

import (
	"context"

	"screenplay/internal/model"
	"screenplay/internal/repository"
)

// TaskService manages async generation tasks.
type TaskService struct {
	taskRepo repository.GenerationTaskRepository
}

// NewTaskService creates a new TaskService.
func NewTaskService(taskRepo repository.GenerationTaskRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo}
}

// EnqueueFullPipelineTask creates a full-pipeline generation task.
// TODO: add concurrency limits and pre-checks as per PRD.
func (s *TaskService) EnqueueFullPipelineTask(ctx context.Context, projectID string) (*model.GenerationTask, error) {
	t := &model.GenerationTask{
		ProjectID: projectID,
		Type:      "full_pipeline",
		Status:    "queued",
	}
	if err := s.taskRepo.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

