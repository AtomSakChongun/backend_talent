package inbound

import (
	"context"

	"talent/internal/core/domain"
)

type UserService interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetAllUsers(ctx context.Context, page domain.PageRequest) (domain.Page[*domain.User], error)
	GetUserById(ctx context.Context, id int) (*domain.User, error)
}
