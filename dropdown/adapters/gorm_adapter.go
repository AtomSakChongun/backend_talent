package adapters

import (
	"go_talent/dropdown/core"

	"gorm.io/gorm"
)

// teamLeaderRoleID คือ id ของ role "Team Leader" ใน master_role
const teamLeaderRoleID = 2

type GormDropdownRepository struct {
	db *gorm.DB
}

func NewGormDropdownRepository(db *gorm.DB) core.DropdownRepository {
	return &GormDropdownRepository{db: db}
}

func (r *GormDropdownRepository) GetTeamLeaders() ([]core.Dropdown, error) {
	leaders := []core.Dropdown{}
	err := r.db.Table("users").
		Select("users.id, CONCAT_WS(' ', users.first_name, users.last_name) AS name").
		Where("users.role_id = ?", teamLeaderRoleID).
		Order("users.first_name, users.last_name").
		Scan(&leaders).Error
	if err != nil {
		return nil, err
	}
	return leaders, nil
}

func (r *GormDropdownRepository) GetRoles() ([]core.Dropdown, error) {
	return r.simpleList("master_role", false)
}

func (r *GormDropdownRepository) GetLevels() ([]core.Dropdown, error) {
	return r.simpleList("master_level", false)
}

func (r *GormDropdownRepository) GetJobPositions() ([]core.Dropdown, error) {
	return r.simpleList("job_position", true)
}

func (r *GormDropdownRepository) GetPoficiencies() ([]core.Dropdown, error) {
	return r.simpleList("master_proficiency", false)
}

func (r *GormDropdownRepository) simpleList(table string, activeOnly bool) ([]core.Dropdown, error) {
	items := []core.Dropdown{}
	q := r.db.Table(table).Select("id, name")
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if err := q.Order("id").Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *GormDropdownRepository) GetSkillCategories() ([]core.Dropdown, error) {
	return r.simpleList("skill_category", true)
}

func (r *GormDropdownRepository) GetEmploymentTypes() ([]core.Dropdown, error) {
	return r.simpleList("master_employment", false)
}
