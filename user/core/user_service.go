package core

type UserService interface {
	CreateUser(user User) error
	GetUserById(id uint) (*UserResponse, error)
}

type userServiceImpl struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) UserService {
	return &userServiceImpl{
		repo: repo,
	}
}

func (s *userServiceImpl) CreateUser(user User) error {

	if err := s.repo.Save(user); err != nil {
		return err
	}
	return nil
}

func (s *userServiceImpl) GetUserById(id uint) (*UserResponse, error) {
	if user, err := s.repo.FindById(id); err != nil {
		return nil, err
	} else {
		return user, nil
	}
}
