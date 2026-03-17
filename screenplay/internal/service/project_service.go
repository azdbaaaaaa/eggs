package service

import (
	"context"

	"screenplay/internal/model"
	"screenplay/internal/repository"
)

// ProjectService contains business logic around projects.
type ProjectService struct {
	projectRepo repository.ProjectRepository
}

// NewProjectService creates a new ProjectService.
func NewProjectService(projectRepo repository.ProjectRepository) *ProjectService {
	return &ProjectService{projectRepo: projectRepo}
}

// CreateProject is a high-level use case for creating a project.
// TODO: add validations, limits, and team scoping once auth is wired.
func (s *ProjectService) CreateProject(ctx context.Context, ownerID, teamID, name string) (*model.Project, error) {
	p := &model.Project{
		OwnerID: ownerID,
		TeamID:  teamID,
		Name:    name,
		Status:  "draft",
	}
	if err := s.projectRepo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

