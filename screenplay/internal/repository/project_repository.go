package repository

import (
	"context"

	"screenplay/internal/model"
)

// ProjectRepository defines read/write operations for projects.
// Implementation will be backed by MongoDB.
type ProjectRepository interface {
	Create(ctx context.Context, p *model.Project) error
	FindByID(ctx context.Context, id string) (*model.Project, error)
	ListByOwner(ctx context.Context, ownerID string, limit, offset int64) ([]*model.Project, error)
	ListByTeam(ctx context.Context, teamID string, limit, offset int64) ([]*model.Project, error)
	Update(ctx context.Context, p *model.Project) error
	SoftDelete(ctx context.Context, id string) error
}

