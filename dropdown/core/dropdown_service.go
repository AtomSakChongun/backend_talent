package core

type DropdownService interface {
	GetTeamLeaders() ([]Dropdown, error)
	GetRoles() ([]Dropdown, error)
	GetLevels() ([]Dropdown, error)
	GetJobPositions() ([]Dropdown, error)
	GetSkillCategories() ([]Dropdown, error)
	GetPoficiencies() ([]Dropdown, error)
	GetEmploymentTypes() ([]Dropdown, error)
}

type dropdownServiceImpl struct {
	repo DropdownRepository
}

func NewDropdownService(repo DropdownRepository) DropdownService {
	return &dropdownServiceImpl{repo: repo}
}

func (s *dropdownServiceImpl) GetTeamLeaders() ([]Dropdown, error) {
	return s.repo.GetTeamLeaders()
}

func (s *dropdownServiceImpl) GetRoles() ([]Dropdown, error) {
	return s.repo.GetRoles()
}

func (s *dropdownServiceImpl) GetLevels() ([]Dropdown, error) {
	return s.repo.GetLevels()
}

func (s *dropdownServiceImpl) GetJobPositions() ([]Dropdown, error) {
	return s.repo.GetJobPositions()
}

func (s *dropdownServiceImpl) GetSkillCategories() ([]Dropdown, error) {
	return s.repo.GetSkillCategories()
}

func (s *dropdownServiceImpl) GetPoficiencies() ([]Dropdown, error) {
	return s.repo.GetPoficiencies()
}

func (s *dropdownServiceImpl) GetEmploymentTypes() ([]Dropdown, error) {
	return s.repo.GetEmploymentTypes()
}
