package core

type UserRepository interface {
	Save(user User) error
	Update(id uint, user User) error
	FindById(id uint) (*UserResponse, error)
	FindByEmail(email string) (*User, error)
	GetAllUsers() ([]UserResponse, error)
	ResumeSkills(userID uint) ([]ResumeSkill, error)
	ResumeProjects(userID uint) ([]ResumeProject, error)
}
