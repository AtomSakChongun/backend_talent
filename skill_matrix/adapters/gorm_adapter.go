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

func (r *GormSkillRepository) GetSkillsByUserId(userId uint) ([]core.SkillResponse, error) {
	skills := []core.SkillResponse{}
	err := r.db.Table(`"skill matrix" AS sm`).
		Select(`sm.id, sm.name, sm.user_id,
			skill_category.name AS category_name,
			master_proficiency.name AS proficiency_name,
			sm.is_verified, sm.created_at, sm.updated_at`).
		Joins("LEFT JOIN skill_category ON skill_category.id = sm.category_id").
		Joins("LEFT JOIN master_proficiency ON master_proficiency.id = sm.proficiency_id").
		Where("sm.user_id = ?", userId).
		Order("sm.id").
		Scan(&skills).Error
	if err != nil {
		return nil, err
	}
	return skills, nil
}
