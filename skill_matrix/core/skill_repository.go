package core

type SkillRepository interface {
	Save(skill Skill) error
	GetSkillsByUserId(userId uint) ([]SkillResponse, error)
}
