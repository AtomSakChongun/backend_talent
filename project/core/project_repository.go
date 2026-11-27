package core

type ProjectRepository interface {
	// InTx รัน fn ใน transaction เดียว (fn คืน error = rollback ทั้งหมด)
	InTx(fn func(tx ProjectRepository) error) error

	JobPositionExists(id uint) (bool, error)
	// UserRoles คืน user id → role id เฉพาะ user ที่มีอยู่จริง
	UserRoles(ids []uint) (map[uint]uint, error)
	// ExistingSkillNames คืน lower(ชื่อ) → ชื่อเดิมใน skill matrix
	ExistingSkillNames(names []string) (map[string]string, error)

	ListProjects(filter ProjectFilter) ([]ProjectResponse, error)
	FindProject(id uint) (*ProjectResponse, error)
	// LockProject อ่านแบบ FOR UPDATE — ทุกการเขียน assignment ต้อง lock project ก่อนเสมอ
	LockProject(id uint) (*Project, error)
	CreateProject(p *Project) error
	SaveProject(p *Project) error
	ReplaceSkills(projectID uint, names []string) error

	ListAssignments(filter AssignmentFilter) ([]AssignmentResponse, error)
	FindAssignmentResponses(ids []uint) ([]AssignmentResponse, error)
	FindAssignment(id uint) (*Assignment, error)
	ProjectAssignments(projectID uint) ([]Assignment, error)
	CreateAssignments(items []Assignment) error
	SaveAssignment(a *Assignment) error
	CreateLogs(logs []AssignmentLog) error
}
