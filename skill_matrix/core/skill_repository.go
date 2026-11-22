package core

type SkillRepository interface {
	Save(skill Skill) error
}
