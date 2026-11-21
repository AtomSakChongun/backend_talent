package core

type UserRepository interface {
	Save(user User) error
	Update(id uint, user User) error
	FindById(id uint) (*UserResponse, error)
	FindByEmail(email string) (*User, error)
	GetAllUsers() ([]UserResponse, error)
}
