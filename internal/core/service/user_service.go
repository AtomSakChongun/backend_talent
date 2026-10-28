package service

import (
	"context"
	"fmt"
	"strings"

	"talent/internal/core/domain"
	"talent/internal/core/port/inbound"
	"talent/internal/core/port/outbound"
	"talent/pkg/utils"
)

const minPasswordLength = 8

type userService struct {
	repository outbound.UserRepository
}

func NewUserService(repository outbound.UserRepository) inbound.UserService {
	return &userService{
		repository: repository,
	}
}

func (s *userService) CreateUser(ctx context.Context, user *domain.User) error {
	if err := validateNewUser(user); err != nil {
		return err
	}

	passwordHash, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = passwordHash
	user.IsActive = true

	return s.repository.Save(ctx, user)
}

func (s *userService) GetAllUsers(ctx context.Context, page domain.PageRequest) (domain.Page[*domain.User], error) {
	// normalize again so the rule holds no matter which adapter calls us
	page = domain.NewPageRequest(page.Page, page.Limit)
	return s.repository.FindAll(ctx, page)
}

func (s *userService) GetUserById(ctx context.Context, id int) (*domain.User, error) {
	user, err := s.repository.FindById(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, domain.ErrUSerNotFound
	}
	return user, nil
}

func validateNewUser(user *domain.User) error {
	if strings.TrimSpace(user.FirstName) == "" {
		return fmt.Errorf("%w: first name is required", domain.ErrInvalidUser)
	}
	if !strings.Contains(user.Email, "@") {
		return fmt.Errorf("%w: email is invalid", domain.ErrInvalidUser)
	}
	if len(user.Password) < minPasswordLength {
		return fmt.Errorf("%w: password must be at least %d characters", domain.ErrInvalidUser, minPasswordLength)
	}
	return nil
}
