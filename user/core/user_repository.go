package core

type UserRepository interface {
	Save(user User) error
	FindById(id uint) (*UserResponse, error)
	FindByEmail(email string) (*User, error)
}
