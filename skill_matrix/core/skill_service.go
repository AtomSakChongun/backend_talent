package core

import "strings"

type SkillService interface {
	CreateSkillMatrix(skill Skill) error
	GetSkillsByUserId(userId uint) ([]SkillResponse, error)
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
