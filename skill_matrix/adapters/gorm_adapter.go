package adapters

import (
	"go_talent/skill_matrix/core"

	"gorm.io/gorm"
)

// secondary adapter: บันทึก skill ลง database ผ่าน GORM
type GormSkillRepository struct {
	db *gorm.DB
}

func NewGormSkillRepository(db *gorm.DB) core.SkillRepository {
	return &GormSkillRepository{db: db}
}

func (r *GormSkillRepository) Save(skill core.Skill) error {
	skill.IsVerified = false
	if err := r.db.Create(&skill).Error; err != nil {
		return err
	}
	return nil
}
