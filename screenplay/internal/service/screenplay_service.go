package service

import (
	"context"

	"screenplay/internal/model"
	"screenplay/internal/repository"
)

// ScreenplayService contains use cases around screenplay editing and versions.
type ScreenplayService struct {
	screenplayRepo repository.ScreenplayRepository
}

// NewScreenplayService creates a new ScreenplayService.
func NewScreenplayService(screenplayRepo repository.ScreenplayRepository) *ScreenplayService {
	return &ScreenplayService{screenplayRepo: screenplayRepo}
}

// SaveScreenplay creates a new screenplay version for the given project.
// TODO: enforce length limits and version retention policy.
func (s *ScreenplayService) SaveScreenplay(ctx context.Context, projectID, content string) error {
	sp := &model.Screenplay{
		ProjectID: projectID,
		Content:   content,
	}
	return s.screenplayRepo.SaveNewVersion(ctx, sp)
}

