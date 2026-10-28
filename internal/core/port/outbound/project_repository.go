package outbound

import (
	"context"

	"talent/internal/core/domain"
)

type ProjectRepository interface {
	Save(ctx context.Context, project *domain.Project) error
	FindById(ctx context.Context, id int) (*domain.Project, error)
}
