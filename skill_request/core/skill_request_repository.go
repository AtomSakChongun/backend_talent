package core

type SkillRequestRepository interface {
	// FindSkill คืนเจ้าของ skill และ proficiency ปัจจุบัน (ErrSkillNotFound ถ้าไม่มี)
	FindSkill(skillID uint) (ownerID uint, proficiencyID *uint, err error)
	ProficiencyExists(id uint) (bool, error)
	HasPending(skillID uint) (bool, error)
	FindTeamLeaderID(userID uint) (*uint, error)

	// CreateMany บันทึกทุกคำขอใน transaction เดียว (พังตัวเดียว = ไม่บันทึกเลย)
	CreateMany(reqs []SkillRequest) error
	FindByID(id uint) (*SkillRequest, error)
	FindResponseByID(id uint) (*SkillRequestResponse, error)
	FindResponsesByIDs(ids []uint) ([]SkillRequestResponse, error)
	List(filter ListFilter) ([]SkillRequestResponse, error)

	// Approve อัปเดตคำขอเป็น approved และเปลี่ยน proficiency ใน skill matrix ใน transaction เดียว
	Approve(req SkillRequest, reviewerID uint) error
	Decline(req SkillRequest, reviewerID uint) error
	Delete(id uint) error
}
