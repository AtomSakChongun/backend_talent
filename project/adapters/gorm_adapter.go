package adapters

import (
	"errors"
	"strings"
	"time"

	"go_talent/project/core"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormProjectRepository struct {
	db *gorm.DB
}

func NewGormProjectRepository(db *gorm.DB) core.ProjectRepository {
	return &GormProjectRepository{db: db}
}

func (r *GormProjectRepository) InTx(fn func(tx core.ProjectRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&GormProjectRepository{db: tx})
	})
}

func (r *GormProjectRepository) JobPositionExists(id uint) (bool, error) {
	var n int64
	err := r.db.Table("job_position").Where("id = ?", id).Count(&n).Error
	return n > 0, err
}

func (r *GormProjectRepository) UserRoles(ids []uint) (map[uint]uint, error) {
	var rows []struct{ ID, RoleID uint }
	if err := r.db.Table("users").Select("id, role_id").Where("id IN ?", ids).Scan(&rows).Error; err != nil {
		return nil, err
	}
	roles := map[uint]uint{}
	for _, row := range rows {
		roles[row.ID] = row.RoleID
	}
	return roles, nil
}

func (r *GormProjectRepository) ExistingSkillNames(names []string) (map[string]string, error) {
	lower := make([]string, len(names))
	for i, n := range names {
		lower[i] = strings.ToLower(n)
	}
	var found []string
	// ถ้ามีหลายแบบตัวพิมพ์ ใช้ชื่อที่ถูกบันทึกก่อน (id น้อยสุด)
	err := r.db.Table(`"skill matrix"`).Where("lower(name) IN ?", lower).Order("id").Pluck("name", &found).Error
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	for _, n := range found {
		key := strings.ToLower(n)
		if _, ok := result[key]; !ok {
			result[key] = n
		}
	}
	return result, nil
}

func (r *GormProjectRepository) projectQuery() *gorm.DB {
	return r.db.Table("projects AS p").
		Select(`p.id, p.name, p.client, p.description, p.job_position_id, jp.name AS job_position,
			p.team_size, p.priority, p.status, p.owner_id, p.ended_at, p.created_at, p.updated_at,
			(SELECT COUNT(*) FROM assignments a WHERE a.project_id = p.id AND a.status = 'accepted') AS accepted_count,
			(SELECT COUNT(*) FROM assignments a WHERE a.project_id = p.id AND a.status = 'pending') AS pending_count`).
		Joins("LEFT JOIN job_position AS jp ON jp.id = p.job_position_id").
		Where("p.deleted_at IS NULL")
}

func (r *GormProjectRepository) scanProjects(q *gorm.DB) ([]core.ProjectResponse, error) {
	items := []core.ProjectResponse{}
	if err := q.Scan(&items).Error; err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return items, nil
	}
	ids := make([]uint, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	var skills []core.ProjectSkill
	if err := r.db.Where("project_id IN ?", ids).Order("project_id, position").Find(&skills).Error; err != nil {
		return nil, err
	}
	byProject := map[uint][]string{}
	for _, s := range skills {
		byProject[s.ProjectID] = append(byProject[s.ProjectID], s.Name)
	}
	for i := range items {
		p := &items[i]
		p.Skills = byProject[p.ID]
		if p.Skills == nil {
			p.Skills = []string{}
		}
		p.CreatedAt, p.UpdatedAt, p.EndedAt = p.CreatedAt.UTC(), p.UpdatedAt.UTC(), utc(p.EndedAt)
	}
	return items, nil
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *GormProjectRepository) ListProjects(f core.ProjectFilter) ([]core.ProjectResponse, error) {
	q := r.projectQuery()
	if f.Status != "" {
		q = q.Where("p.status = ?", f.Status)
	}
	if f.Priority != "" {
		q = q.Where("p.priority = ?", f.Priority)
	}
	if f.Search != "" {
		like := "%" + likeEscaper.Replace(f.Search) + "%"
		q = q.Where("(p.name ILIKE ? OR p.client ILIKE ?)", like, like)
	}
	return r.scanProjects(q.Order("p.created_at DESC, p.id DESC"))
}

func (r *GormProjectRepository) FindProject(id uint) (*core.ProjectResponse, error) {
	items, err := r.scanProjects(r.projectQuery().Where("p.id = ?", id))
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, core.ErrProjectNotFound
	}
	return &items[0], nil
}

func (r *GormProjectRepository) LockProject(id uint) (*core.Project, error) {
	var p core.Project
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("deleted_at IS NULL").Take(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, core.ErrProjectNotFound
	}
	return &p, err
}

func (r *GormProjectRepository) CreateProject(p *core.Project) error { return r.db.Create(p).Error }
func (r *GormProjectRepository) SaveProject(p *core.Project) error   { return r.db.Save(p).Error }

func (r *GormProjectRepository) ReplaceSkills(projectID uint, names []string) error {
	if err := r.db.Where("project_id = ?", projectID).Delete(&core.ProjectSkill{}).Error; err != nil {
		return err
	}
	skills := make([]core.ProjectSkill, len(names))
	for i, n := range names {
		skills[i] = core.ProjectSkill{ProjectID: projectID, Name: n, Position: i}
	}
	return r.db.Create(&skills).Error
}

func (r *GormProjectRepository) scanAssignments(scope func(*gorm.DB) *gorm.DB) ([]core.AssignmentResponse, error) {
	var rows []struct {
		core.Assignment
		FirstName string
		LastName  string
	}
	q := r.db.Table("assignments AS a").
		Select("a.*, u.first_name, u.last_name").
		Joins("JOIN users AS u ON u.id = a.requested_by").
		Joins("JOIN projects AS p ON p.id = a.project_id AND p.deleted_at IS NULL")
	if err := scope(q).Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]core.AssignmentResponse, len(rows))
	for i, a := range rows {
		items[i] = core.AssignmentResponse{
			ID: a.ID, ProjectID: a.ProjectID, UserID: a.UserID, Status: a.Status,
			Message: a.Message, MatchScore: a.MatchScore,
			RequestedBy:   core.Requester{ID: a.RequestedBy, FirstName: a.FirstName, LastName: a.LastName},
			RequestedAt:   a.RequestedAt.UTC(),
			RespondedAt:   utc(a.RespondedAt),
			DeclineReason: a.DeclineReason,
			CompletedAt:   utc(a.CompletedAt),
		}
	}
	return items, nil
}

func (r *GormProjectRepository) ListAssignments(f core.AssignmentFilter) ([]core.AssignmentResponse, error) {
	return r.scanAssignments(func(q *gorm.DB) *gorm.DB {
		if f.ProjectID != nil {
			q = q.Where("a.project_id = ?", *f.ProjectID)
		}
		if f.UserID != nil {
			q = q.Where("a.user_id = ?", *f.UserID)
		}
		if f.OwnerID != nil {
			q = q.Where("a.user_id = ?", *f.OwnerID)
		}
		if f.Status != "" {
			q = q.Where("a.status = ?", f.Status)
		}
		return q.Order("a.requested_at DESC, a.id DESC")
	})
}

func (r *GormProjectRepository) FindAssignmentResponses(ids []uint) ([]core.AssignmentResponse, error) {
	return r.scanAssignments(func(q *gorm.DB) *gorm.DB { return q.Where("a.id IN ?", ids).Order("a.id") })
}

func (r *GormProjectRepository) FindAssignment(id uint) (*core.Assignment, error) {
	var a core.Assignment
	err := r.db.Take(&a, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, core.ErrAssignmentNotFound
	}
	return &a, err
}

func (r *GormProjectRepository) ProjectAssignments(projectID uint) ([]core.Assignment, error) {
	var items []core.Assignment
	err := r.db.Where("project_id = ?", projectID).Order("id").Find(&items).Error
	return items, err
}

func (r *GormProjectRepository) CreateAssignments(items []core.Assignment) error {
	return r.db.Create(&items).Error
}

func (r *GormProjectRepository) SaveAssignment(a *core.Assignment) error { return r.db.Save(a).Error }

func (r *GormProjectRepository) CreateLogs(logs []core.AssignmentLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.Create(&logs).Error
}
