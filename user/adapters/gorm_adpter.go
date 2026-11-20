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
