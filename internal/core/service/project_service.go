package service

import (
	"context"
	"fmt"
	"strings"

	"talent/internal/core/domain"
	"talent/internal/core/port/inbound"
	"talent/internal/core/port/outbound"
)

type projectService struct {
	repository outbound.ProjectRepository
}

func NewProjectService(repository outbound.ProjectRepository) inbound.ProjectService {
	return &projectService{
		repository: repository,
	}
}

func (s *projectService) CreateProject(ctx context.Context, project *domain.Project) error {
	if project.Status == "" {
		project.Status = domain.ProjectStatusPlanning
	}
	if err := validateProject(project); err != nil {
		return err
	}
	return s.repository.Save(ctx, project)
}

func (s *projectService) GetProject(ctx context.Context, id int) (*domain.Project, error) {
	return s.repository.FindById(ctx, id)
}

func validateProject(project *domain.Project) error {
	if strings.TrimSpace(project.Name) == "" {
		return fmt.Errorf("%w: name is required", domain.ErrInvalidProject)
	}
	if !project.Status.IsValid() {
		return fmt.Errorf("%w: unknown status %q", domain.ErrInvalidProject, project.Status)
	}
	if project.StartDate != nil && project.EndDate != nil && project.EndDate.Before(*project.StartDate) {
		return fmt.Errorf("%w: end date must be after start date", domain.ErrInvalidProject)
	}
	return nil
}
