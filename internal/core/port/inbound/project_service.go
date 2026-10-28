package inbound

import (
	"context"

	"talent/internal/core/domain"
)

type ProjectService interface {
	CreateProject(ctx context.Context, project *domain.Project) error
	GetProject(ctx context.Context, id int) (*domain.Project, error)
}
