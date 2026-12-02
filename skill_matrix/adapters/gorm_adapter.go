package adapters

import (
	"errors"
	"time"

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

func (r *GormSkillRepository) responseQuery() *gorm.DB {
	return r.db.Table(`"skill matrix" AS sm`).
		Select(`sm.id, sm.name, sm.user_id,
			skill_category.name AS category_name,
			master_proficiency.name AS proficiency_name,
			sm.is_verified, sm.created_at, sm.updated_at`).
		Joins("LEFT JOIN skill_category ON skill_category.id = sm.category_id").
		Joins("LEFT JOIN master_proficiency ON master_proficiency.id = sm.proficiency_id")
}

func (r *GormSkillRepository) GetSkillsByUserId(userId uint) ([]core.SkillResponse, error) {
	skills := []core.SkillResponse{}
	err := r.responseQuery().
		Where("sm.user_id = ?", userId).
		Order("sm.id").
		Scan(&skills).Error
	if err != nil {
		return nil, err
	}
	return skills, nil
}

// GetInDemandSkills — ชื่อ skill เทียบแบบไม่สนตัวพิมพ์ เรียงจาก skill ที่มีคนถือน้อยสุดก่อน
func (r *GormSkillRepository) GetInDemandSkills(userId uint) ([]core.InDemandSkill, error) {
	skills := []core.InDemandSkill{}
	err := r.db.Raw(`
		WITH demand AS (
			SELECT lower(ps.name) AS key, MIN(ps.name) AS name, COUNT(DISTINCT p.id) AS project_count
			FROM project_skills ps
			JOIN projects p ON p.id = ps.project_id AND p.deleted_at IS NULL AND p.status = 'matching'
			GROUP BY lower(ps.name)
		), holders AS (
			SELECT lower(name) AS key, COUNT(DISTINCT user_id) AS holder_count, BOOL_OR(user_id = ?) AS mine
			FROM "skill matrix"
			GROUP BY lower(name)
		)
		SELECT d.name, d.project_count, COALESCE(h.holder_count, 0) AS holder_count
		FROM demand d
		LEFT JOIN holders h ON h.key = d.key
		WHERE NOT COALESCE(h.mine, false)
		ORDER BY holder_count, d.project_count DESC, d.name`, userId).
		Scan(&skills).Error
	if err != nil {
		return nil, err
	}
	return skills, nil
}

func (r *GormSkillRepository) FindByID(id uint) (*core.Skill, error) {
	var skill core.Skill
	if err := r.db.Take(&skill, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, core.ErrSkillNotFound
		}
		return nil, err
	}
	return &skill, nil
}

func (r *GormSkillRepository) FindResponseByID(id uint) (*core.SkillResponse, error) {
	var resp core.SkillResponse
	res := r.responseQuery().Where("sm.id = ?", id).Limit(1).Scan(&resp)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, core.ErrSkillNotFound
	}
	return &resp, nil
}

func (r *GormSkillRepository) TeamLeaderOf(userID uint) (*uint, error) {
	var row struct{ TeamLeaderID *uint }
	err := r.db.Table("users").Select("team_leader_id").Where("id = ?", userID).Limit(1).Scan(&row).Error
	return row.TeamLeaderID, err
}

func (r *GormSkillRepository) ProficiencyExists(id uint) (bool, error) {
	var n int64
	err := r.db.Table("master_proficiency").Where("id = ?", id).Count(&n).Error
	return n > 0, err
}

func (r *GormSkillRepository) Update(id uint, input core.UpdateSkillInput) error {
	updates := map[string]any{"updated_at": time.Now()}
	if input.ProficiencyID != nil {
		updates["proficiency_id"] = *input.ProficiencyID
	}
	if input.IsVerified != nil {
		updates["is_verified"] = *input.IsVerified
	}
	res := r.db.Model(&core.Skill{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return core.ErrSkillNotFound
	}
	return nil
}

func (r *GormSkillRepository) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// คำขอเลื่อนระดับของ skill นี้ไม่มีความหมายแล้ว ลบทิ้งไปด้วย
		if err := tx.Exec("DELETE FROM requset_skill WHERE skill_id = ?", id).Error; err != nil {
			return err
		}
		res := tx.Delete(&core.Skill{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return core.ErrSkillNotFound
		}
		return nil
	})
}
