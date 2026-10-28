package outbound

import (
	"context"

	"talent/internal/core/domain"
)

type UserRepository interface {
	Save(ctx context.Context, user *domain.User) error
	FindAll(ctx context.Context, page domain.PageRequest) (domain.Page[*domain.User], error)
	FindById(ctx context.Context, id int) (*domain.User, error)
}
