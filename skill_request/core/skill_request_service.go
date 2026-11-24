package core

import (
	"fmt"
	"strings"
)

type SkillRequestService interface {
	Create(actor Actor, input CreateInput) (*SkillRequestResponse, error)
	CreateMany(actor Actor, inputs []CreateInput) ([]SkillRequestResponse, error)
	List(actor Actor, status string) ([]SkillRequestResponse, error)
	Review(actor Actor, id uint, input ReviewInput) (*SkillRequestResponse, error)
	Cancel(actor Actor, id uint) error
}

type skillRequestServiceImpl struct {
	repo SkillRequestRepository
}

func NewSkillRequestService(repo SkillRequestRepository) SkillRequestService {
	return &skillRequestServiceImpl{repo: repo}
}

// Create — ขอเลื่อน 1 skill (ใช้ logic เดียวกับ CreateMany)
func (s *skillRequestServiceImpl) Create(actor Actor, input CreateInput) (*SkillRequestResponse, error) {
	items, err := s.create(actor, []CreateInput{input}, false)
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

// CreateMany — ขอเลื่อนหลาย skill พร้อมกัน แบบ all-or-nothing
func (s *skillRequestServiceImpl) CreateMany(actor Actor, inputs []CreateInput) ([]SkillRequestResponse, error) {
	return s.create(actor, inputs, true)
}

// create ตรวจทุกรายการก่อน แล้วค่อยบันทึกพร้อมกัน
// batch = true จะใส่ "requests[i]." หน้า field ที่ผิด เพื่อบอกว่ารายการไหน
func (s *skillRequestServiceImpl) create(actor Actor, inputs []CreateInput, batch bool) ([]SkillRequestResponse, error) {
	if len(inputs) == 0 {
		return nil, fieldError("requests", "at least one request is required")
	}
	if len(inputs) > MaxRequestsPerBatch {
		return nil, fieldError("requests", fmt.Sprintf("at most %d requests at a time", MaxRequestsPerBatch))
	}

	key := func(i int, field string) string {
		if batch {
			return fmt.Sprintf("requests[%d].%s", i, field)
		}
		return field
	}
	// error ที่ไม่ใช่ validation (403/404/409) ระบุ skill เมื่อส่งหลายรายการ
	wrap := func(skillID uint, err error) error {
		if batch {
			return fmt.Errorf("skill_matrix_id %d: %w", skillID, err)
		}
		return err
	}

	fields := map[string]string{}
	seen := map[uint]int{}
	for i, in := range inputs {
		if in.SkillMatrixID == 0 {
			fields[key(i, "skill_matrix_id")] = "skill_matrix_id is required"
		} else if first, dup := seen[in.SkillMatrixID]; dup {
			fields[key(i, "skill_matrix_id")] = fmt.Sprintf("same skill as requests[%d]", first)
		} else {
			seen[in.SkillMatrixID] = i
		}
		if in.ToProficiencyID == 0 {
			fields[key(i, "to_proficiency_id")] = "to_proficiency_id is required"
		}
	}
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	teamleadID, err := s.repo.FindTeamLeaderID(actor.UserID)
	if err != nil {
		return nil, err
	}

	reqs := make([]SkillRequest, 0, len(inputs))
	for i, in := range inputs {
		ownerID, currentID, err := s.repo.FindSkill(in.SkillMatrixID)
		if err != nil {
			return nil, wrap(in.SkillMatrixID, err)
		}
		if ownerID != actor.UserID {
			return nil, wrap(in.SkillMatrixID, ErrForbidden) // ขอได้เฉพาะ skill ของตัวเอง
		}

		exists, err := s.repo.ProficiencyExists(in.ToProficiencyID)
		if err != nil {
			return nil, err
		}
		if !exists {
			fields[key(i, "to_proficiency_id")] = "proficiency not found"
			continue
		}
		// master_proficiency เรียง id จากต่ำไปสูง (1 Beginner → 3 expert) จึงเทียบ id ได้
		if currentID != nil && in.ToProficiencyID <= *currentID {
			fields[key(i, "to_proficiency_id")] = "must be higher than the current proficiency"
			continue
		}

		pending, err := s.repo.HasPending(in.SkillMatrixID)
		if err != nil {
			return nil, err
		}
		if pending {
			return nil, wrap(in.SkillMatrixID, ErrAlreadyPending)
		}

		reqs = append(reqs, SkillRequest{
			SkillID:           in.SkillMatrixID,
			UserID:            actor.UserID,
			TeamleadID:        teamleadID,
			FromProficiencyID: currentID,
			ToProficiencyID:   in.ToProficiencyID,
			Status:            StatusPending,
		})
	}
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}

	if err := s.repo.CreateMany(reqs); err != nil {
		return nil, err
	}
	ids := make([]uint, len(reqs))
	for i, r := range reqs {
		ids[i] = r.ID
	}
	return s.repo.FindResponsesByIDs(ids)
}

// List — Manager เห็นทั้งหมด, Team Lead เห็นของลูกทีม, Employee เห็นของตัวเอง
func (s *skillRequestServiceImpl) List(actor Actor, status string) ([]SkillRequestResponse, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "" && status != StatusPending && status != StatusApproved && status != StatusDeclined {
		return nil, fieldError("status", "status must be pending, approved or declined")
	}

	filter := ListFilter{Status: status}
	switch actor.RoleID {
	case RoleManager:
		// ไม่กรอง
	case RoleTeamLeader:
		filter.TeamleadID = &actor.UserID
	default:
		filter.UserID = &actor.UserID
	}
	return s.repo.List(filter)
}

// Review — Team Lead (เฉพาะลูกทีม) หรือ Manager อนุมัติ/ปฏิเสธคำขอที่ยัง pending
func (s *skillRequestServiceImpl) Review(actor Actor, id uint, input ReviewInput) (*SkillRequestResponse, error) {
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status != StatusApproved && status != StatusDeclined {
		return nil, fieldError("status", "status must be approved or declined")
	}
	if actor.RoleID != RoleTeamLeader && actor.RoleID != RoleManager {
		return nil, ErrForbidden
	}

	req, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.UserID == actor.UserID {
		return nil, ErrForbidden // อนุมัติคำขอของตัวเองไม่ได้
	}
	if actor.RoleID == RoleTeamLeader && (req.TeamleadID == nil || *req.TeamleadID != actor.UserID) {
		return nil, ErrForbidden // team lead อนุมัติได้เฉพาะลูกทีมตัวเอง
	}
	if req.Status != StatusPending {
		return nil, ErrNotPending
	}

	if status == StatusApproved {
		err = s.repo.Approve(*req, actor.UserID)
	} else {
		err = s.repo.Decline(*req, actor.UserID)
	}
	if err != nil {
		return nil, err
	}
	return s.repo.FindResponseByID(id)
}

// Cancel — คนที่ส่งคำขอยกเลิกได้ ระหว่างที่ยัง pending
func (s *skillRequestServiceImpl) Cancel(actor Actor, id uint) error {
	req, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if req.UserID != actor.UserID {
		return ErrForbidden
	}
	if req.Status != StatusPending {
		return ErrNotPending
	}
	return s.repo.Delete(id)
}
