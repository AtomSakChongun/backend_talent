package adapters

import (
	"go_talen/user/core"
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
	if err := r.db.Create(&user).Error; err != nil {
		return err
	}
	return nil
}
