package core

import "strings"

type SkillService interface {
	CreateSkillMatrix(skill Skill) error
	GetSkillsByUserId(userId uint) ([]SkillResponse, error)
	GetInDemandSkills(userId uint) ([]InDemandSkill, error)
	UpdateSkill(actor Actor, id uint, input UpdateSkillInput) (*SkillResponse, error)
	DeleteSkill(actor Actor, id uint) error
}

type skillServiceImpl struct {
	repo SkillRepository
}

func NewSkillService(repo SkillRepository) SkillService {
	return &skillServiceImpl{repo: repo}
}

func (s *skillServiceImpl) CreateSkillMatrix(skill Skill) error {
	skill.Name = strings.TrimSpace(skill.Name)
	if err := ValidateCreateSkill(skill); err != nil {
		return err
	}
	return s.repo.Save(skill)
}

func (s *skillServiceImpl) GetSkillsByUserId(userId uint) ([]SkillResponse, error) {
	if userId == 0 {
		return nil, &ValidationError{Fields: map[string]string{"user_id": "user_id is required"}}
	}
	if skills, err := s.repo.GetSkillsByUserId(userId); err != nil {
		return nil, err
	} else {
		return skills, nil
	}
}

func (s *skillServiceImpl) GetInDemandSkills(userId uint) ([]InDemandSkill, error) {
	return s.repo.GetInDemandSkills(userId)
}

// isReviewer = คนที่ดูแล skill ของ owner ได้: Manager หรือ Team Lead ของ owner (ไม่ใช่ตัว owner เอง)
func (s *skillServiceImpl) isReviewer(actor Actor, ownerID uint) (bool, error) {
	if actor.UserID == ownerID {
		return false, nil
	}
	if actor.RoleID == RoleManager {
		return true, nil
	}
	if actor.RoleID != RoleTeamLeader {
		return false, nil
	}
	leaderID, err := s.repo.TeamLeaderOf(ownerID)
	if err != nil {
		return false, err
	}
	return leaderID != nil && *leaderID == actor.UserID, nil
}

// UpdateSkill — เปลี่ยน proficiency / verified
//
//	เจ้าของ:              ลดระดับได้ / เพิ่มระดับไม่ได้ (ต้องขอผ่าน /skill-requests) / verify ตัวเองไม่ได้
//	Team Lead ของเจ้าของ / Manager: เปลี่ยนระดับได้ทั้งขึ้นและลง / verify ได้
func (s *skillServiceImpl) UpdateSkill(actor Actor, id uint, input UpdateSkillInput) (*SkillResponse, error) {
	if input.ProficiencyID == nil && input.IsVerified == nil {
		return nil, &ValidationError{Fields: map[string]string{
			"body": "send proficiency_id and/or is_verified",
		}}
	}

	skill, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	reviewer, err := s.isReviewer(actor, skill.UserID)
	if err != nil {
		return nil, err
	}
	owner := actor.UserID == skill.UserID
	if !owner && !reviewer {
		return nil, ErrForbidden
	}

	if input.ProficiencyID != nil {
		exists, err := s.repo.ProficiencyExists(*input.ProficiencyID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, &ValidationError{Fields: map[string]string{"proficiency_id": "proficiency not found"}}
		}
		// ไม่มีระดับ = นับเป็นระดับต่ำสุด (id 1 Beginner) เหมือนที่หน้าเว็บแสดง
		// master_proficiency เรียง id จากต่ำไปสูง จึงเทียบ id ได้
		current := uint(1)
		if skill.ProficiencyID != nil {
			current = *skill.ProficiencyID
		}
		if *input.ProficiencyID > current && !reviewer {
			return nil, ErrRaiseNeedsApproval
		}
	}

	if input.IsVerified != nil && *input.IsVerified != skill.IsVerified && !reviewer {
		return nil, ErrCannotVerifySelf
	}

	if err := s.repo.Update(id, input); err != nil {
		return nil, err
	}
	return s.repo.FindResponseByID(id)
}

// DeleteSkill — เจ้าของ, Team Lead ของเจ้าของ หรือ Manager ลบได้
func (s *skillServiceImpl) DeleteSkill(actor Actor, id uint) error {
	skill, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if actor.UserID != skill.UserID {
		reviewer, err := s.isReviewer(actor, skill.UserID)
		if err != nil {
			return err
		}
		if !reviewer {
			return ErrForbidden
		}
	}
	return s.repo.Delete(id)
}
