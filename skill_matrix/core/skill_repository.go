package core

type SkillRepository interface {
	Save(skill Skill) error
	GetSkillsByUserId(userId uint) ([]SkillResponse, error)
	GetInDemandSkills(userId uint) ([]InDemandSkill, error)
	FindByID(id uint) (*Skill, error)
	FindResponseByID(id uint) (*SkillResponse, error)
	TeamLeaderOf(userID uint) (*uint, error)
	ProficiencyExists(id uint) (bool, error)
	Update(id uint, input UpdateSkillInput) error
	Delete(id uint) error
}
