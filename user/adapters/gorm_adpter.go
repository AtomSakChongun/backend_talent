package adapters

import (
	"go_talen/user/core"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// secondary adapter for GORM implementation of UserRepository
type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) core.UserRepository {
	return &GormUserRepository{
		db: db,
	}
}

// CreateUSer saves a new user to the database using GORM
func (r *GormUserRepository) Save(user core.User) error {

	if user.Email == "" || user.Password == "" {
		return core.ErrInvalidCredentials
	}

	

	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	if err := r.db.Create(&user).Error; err != nil {
		return err
	}
	return nil
}

func hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func (r *GormUserRepository) FindById(id uint) (*core.UserResponse, error) {
	var user core.UserResponse
	err := r.db.Table("users").
		Select("users.id, users.email, users.first_name, users.last_name, master_role.role_name, users.description, users.created_at, users.updated_at").
		Joins("LEFT JOIN master_role ON master_role.id = users.role_id").
		Where("users.id = ?", id).
		Take(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormUserRepository) FindByEmail(email string) (*core.User, error) {
	var user core.User
	if err := r.db.Where("email = ?", email).Take(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
