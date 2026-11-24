package adapters

import (
	"errors"
	"time"

	"go_talent/skill_request/core"

	"gorm.io/gorm"
)

type GormSkillRequestRepository struct {
	db *gorm.DB
}

func NewGormSkillRequestRepository(db *gorm.DB) core.SkillRequestRepository {
	return &GormSkillRequestRepository{db: db}
}

const skillMatrixTable = `"skill matrix"`

func (r *GormSkillRequestRepository) FindSkill(skillID uint) (uint, *uint, error) {
	var row struct {
		UserID        *uint
		ProficiencyID *uint
	}
	res := r.db.Table(skillMatrixTable).
		Select("user_id, proficiency_id").
		Where("id = ?", skillID).
		Limit(1).
		Scan(&row)
	if res.Error != nil {
		return 0, nil, res.Error
	}
	if res.RowsAffected == 0 || row.UserID == nil {
		return 0, nil, core.ErrSkillNotFound
	}
	return *row.UserID, row.ProficiencyID, nil
}

func (r *GormSkillRequestRepository) ProficiencyExists(id uint) (bool, error) {
	var n int64
	err := r.db.Table("master_proficiency").Where("id = ?", id).Count(&n).Error
	return n > 0, err
}

func (r *GormSkillRequestRepository) HasPending(skillID uint) (bool, error) {
	var n int64
	err := r.db.Model(&core.SkillRequest{}).
		Where("skill_id = ? AND status = ?", skillID, core.StatusPending).
		Count(&n).Error
	return n > 0, err
}

func (r *GormSkillRequestRepository) FindTeamLeaderID(userID uint) (*uint, error) {
	var row struct{ TeamLeaderID *uint }
	err := r.db.Table("users").Select("team_leader_id").Where("id = ?", userID).Limit(1).Scan(&row).Error
	return row.TeamLeaderID, err
}

func (r *GormSkillRequestRepository) CreateMany(reqs []core.SkillRequest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&reqs).Error
	})
}

func (r *GormSkillRequestRepository) FindByID(id uint) (*core.SkillRequest, error) {
	var req core.SkillRequest
	if err := r.db.Take(&req, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, core.ErrRequestNotFound
		}
		return nil, err
	}
	return &req, nil
}

// baseQuery = คำขอ + ชื่อ skill / ชื่อคน / ชื่อ proficiency ก่อนและหลัง
func (r *GormSkillRequestRepository) baseQuery() *gorm.DB {
	return r.db.Table("requset_skill AS rs").
		Select(`rs.id, rs.skill_id AS skill_matrix_id, sm.name AS skill_name,
			rs.user_id, CONCAT_WS(' ', u.first_name, u.last_name) AS user_name,
			rs.teamlead_id,
			rs.from_proficiency_id, pf.name AS from_proficiency,
			rs.to_proficiency_id, pt.name AS to_proficiency,
			rs.status, rs.reviewed_by, rs.reviewed_at, rs.created_at, rs.updated_at`).
		Joins(`LEFT JOIN ` + skillMatrixTable + ` AS sm ON sm.id = rs.skill_id`).
		Joins("LEFT JOIN users AS u ON u.id = rs.user_id").
		Joins("LEFT JOIN master_proficiency AS pf ON pf.id = rs.from_proficiency_id").
		Joins("LEFT JOIN master_proficiency AS pt ON pt.id = rs.to_proficiency_id")
}

func (r *GormSkillRequestRepository) FindResponseByID(id uint) (*core.SkillRequestResponse, error) {
	var resp core.SkillRequestResponse
	res := r.baseQuery().Where("rs.id = ?", id).Limit(1).Scan(&resp)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, core.ErrRequestNotFound
	}
	return &resp, nil
}

func (r *GormSkillRequestRepository) FindResponsesByIDs(ids []uint) ([]core.SkillRequestResponse, error) {
	items := []core.SkillRequestResponse{}
	if len(ids) == 0 {
		return items, nil
	}
	err := r.baseQuery().Where("rs.id IN ?", ids).Order("rs.id").Scan(&items).Error
	return items, err
}

func (r *GormSkillRequestRepository) List(filter core.ListFilter) ([]core.SkillRequestResponse, error) {
	q := r.baseQuery()
	if filter.Status != "" {
		q = q.Where("rs.status = ?", filter.Status)
	}
	if filter.UserID != nil {
		q = q.Where("rs.user_id = ?", *filter.UserID)
	}
	if filter.TeamleadID != nil {
		q = q.Where("rs.teamlead_id = ?", *filter.TeamleadID)
	}

	items := []core.SkillRequestResponse{}
	if err := q.Order("rs.created_at DESC").Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// markReviewed เปลี่ยนสถานะเฉพาะตอนที่ยัง pending — กันการกดอนุมัติซ้ำพร้อมกัน 2 คน
func markReviewed(tx *gorm.DB, id uint, status string, reviewerID uint) error {
	now := time.Now()
	res := tx.Model(&core.SkillRequest{}).
		Where("id = ? AND status = ?", id, core.StatusPending).
		Updates(map[string]any{
			"status":      status,
			"reviewed_by": reviewerID,
			"reviewed_at": now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return core.ErrNotPending
	}
	return nil
}

func (r *GormSkillRequestRepository) Approve(req core.SkillRequest, reviewerID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := markReviewed(tx, req.ID, core.StatusApproved, reviewerID); err != nil {
			return err
		}
		res := tx.Table(skillMatrixTable).
			Where("id = ?", req.SkillID).
			Updates(map[string]any{
				"proficiency_id": req.ToProficiencyID,
				"updated_at":     time.Now(),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return core.ErrSkillNotFound // skill ถูกลบไปแล้ว → rollback
		}
		return nil
	})
}

func (r *GormSkillRequestRepository) Decline(req core.SkillRequest, reviewerID uint) error {
	return markReviewed(r.db, req.ID, core.StatusDeclined, reviewerID)
}

func (r *GormSkillRequestRepository) Delete(id uint) error {
	res := r.db.Where("status = ?", core.StatusPending).Delete(&core.SkillRequest{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return core.ErrNotPending
	}
	return nil
}
