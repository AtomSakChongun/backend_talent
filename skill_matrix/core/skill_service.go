package core

import "strings"

type SkillService interface {
	CreateSkillMatrix(skill Skill) error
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
