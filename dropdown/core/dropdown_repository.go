package core

type DropdownRepository interface {
	GetTeamLeaders() ([]Dropdown, error)
	GetRoles() ([]Dropdown, error)
	GetLevels() ([]Dropdown, error)
	GetJobPositions() ([]Dropdown, error)
	GetSkillCategories() ([]Dropdown, error)
	GetPoficiencies() ([]Dropdown, error)
	GetEmploymentTypes() ([]Dropdown, error)
}
