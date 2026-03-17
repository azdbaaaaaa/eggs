package repository

import (
	"context"

	"screenplay/internal/model"
)

// ScreenplayRepository defines operations on screenplay documents and versions.
type ScreenplayRepository interface {
	GetCurrentByProject(ctx context.Context, projectID string) (*model.Screenplay, error)
	SaveNewVersion(ctx context.Context, s *model.Screenplay) error
	ListVersions(ctx context.Context, projectID string, limit int64) ([]*model.Screenplay, error)
}

