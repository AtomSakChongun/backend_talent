package core

type UserService interface {
	CreateUser(user User) error
	GetUserById(id uint) (*UserResponse, error)
	Login(req LoginRequest) (*LoginResponse, error)
	GetDropdownTeamLeaders() ([]Dropdown, error)
	GetDropdownRoles() ([]Dropdown, error)
	GetDropdownLevels() ([]Dropdown, error)
}

type userServiceImpl struct {
	repo   UserRepository
	hasher PasswordHasher
	tokens TokenService
}

func NewUserService(repo UserRepository, hasher PasswordHasher, tokens TokenService) UserService {
	return &userServiceImpl{
		repo:   repo,
		hasher: hasher,
		tokens: tokens,
	}
}

func (s *userServiceImpl) CreateUser(user User) error {
	user.Email = NormalizeEmail(user.Email)
	if err := ValidateEmailDomain(user.Email); err != nil {
		return err
	}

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

func (s *userServiceImpl) Login(req LoginRequest) (*LoginResponse, error) {
	req.Email = NormalizeEmail(req.Email)
	if req.Password == "" || ValidateEmailDomain(req.Email) != nil {
		return nil, ErrInvalidCredentials
	}

	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !s.hasher.Compare(user.Password, req.Password) {
		return nil, ErrInvalidCredentials
	}

	token, expiresIn, err := s.tokens.Generate(*user)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
	}, nil
}

func (s *userServiceImpl) GetDropdownTeamLeaders() ([]Dropdown, error) {
	return s.repo.GetDropdownTeamLeaders()
}

func (s *userServiceImpl) GetDropdownRoles() ([]Dropdown, error) {
	return s.repo.GetDropdownRoles()
}

func (s *userServiceImpl) GetDropdownLevels() ([]Dropdown, error) {
	return s.repo.GetDropdownLevels()
}
