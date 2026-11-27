package core

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type ProjectService interface {
	List(filter ProjectFilter) ([]ProjectResponse, error)
	Get(id uint) (*ProjectResponse, error)
	Create(actor Actor, input ProjectInput) (*ProjectResponse, error)
	Update(actor Actor, id uint, input ProjectInput) (*ProjectResponse, error)
	Delete(actor Actor, id uint) error
	End(actor Actor, id uint) (*ProjectResponse, error)

	ListAssignments(actor Actor, filter AssignmentFilter) ([]AssignmentResponse, error)
	Invite(actor Actor, projectID uint, invites []InviteInput) ([]AssignmentResponse, error)
	Respond(actor Actor, id uint, input RespondInput) (*AssignmentResponse, error)
}

type projectServiceImpl struct {
	repo ProjectRepository
}

func NewProjectService(repo ProjectRepository) ProjectService {
	return &projectServiceImpl{repo: repo}
}

func oneOf(v string, allowed ...string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

func normalize(v string) string { return strings.ToLower(strings.TrimSpace(v)) }

func validPriority(v string) bool { return oneOf(v, "high", "medium", "low") }

func (s *projectServiceImpl) List(f ProjectFilter) ([]ProjectResponse, error) {
	f.Status, f.Priority, f.Search = normalize(f.Status), normalize(f.Priority), strings.TrimSpace(f.Search)
	if f.Status != "" && !oneOf(f.Status, ProjectDraft, ProjectMatching, ProjectStaffed, ProjectCompleted) {
		return nil, fieldError("status", "status must be draft, matching, staffed or completed")
	}
	if f.Priority != "" && !validPriority(f.Priority) {
		return nil, fieldError("priority", "priority must be high, medium or low")
	}
	return s.repo.ListProjects(f)
}

func (s *projectServiceImpl) Get(id uint) (*ProjectResponse, error) {
	return s.repo.FindProject(id)
}

// prepare trim + ตรวจ input และแทนชื่อ skill ด้วยชื่อเดิมที่มีในระบบ
func prepare(repo ProjectRepository, in *ProjectInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Client = strings.TrimSpace(in.Client)
	in.Description = strings.TrimSpace(in.Description)
	in.Priority = normalize(in.Priority)
	if in.Client == "" {
		in.Client = DefaultClient
	}

	fields := map[string]string{}
	if in.Name == "" {
		fields["name"] = "name is required"
	} else if utf8.RuneCountInString(in.Name) > MaxNameLength {
		fields["name"] = fmt.Sprintf("name must be at most %d characters", MaxNameLength)
	}
	if in.TeamSize < 1 || in.TeamSize > MaxTeamSize {
		fields["team_size"] = "team_size must be 1 or greater"
	}
	if !validPriority(in.Priority) {
		fields["priority"] = "priority must be high, medium or low"
	}
	if len(in.Skills) == 0 {
		fields["skills"] = "at least one skill is required"
	}
	skills := make([]string, len(in.Skills))
	seen := map[string]bool{}
	for i, name := range in.Skills {
		skills[i] = strings.TrimSpace(name)
		key := strings.ToLower(skills[i])
		if key == "" {
			fields["skills"] = "skill name must not be empty"
		} else if seen[key] {
			fields["skills"] = "duplicate skill: " + skills[i]
		}
		seen[key] = true
	}
	if in.JobPositionID == 0 {
		fields["job_position_id"] = "job_position_id is required"
	} else {
		exists, err := repo.JobPositionExists(in.JobPositionID)
		if err != nil {
			return err
		}
		if !exists {
			fields["job_position_id"] = "job position not found"
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}

	existing, err := repo.ExistingSkillNames(skills)
	if err != nil {
		return err
	}
	for i, name := range skills {
		if canonical, ok := existing[strings.ToLower(name)]; ok {
			skills[i] = canonical
		}
	}
	in.Skills = skills
	return nil
}

func (p *Project) apply(in ProjectInput) {
	p.Name, p.Client, p.Description = in.Name, in.Client, in.Description
	p.JobPositionID, p.TeamSize, p.Priority = in.JobPositionID, in.TeamSize, in.Priority
}

func (s *projectServiceImpl) Create(actor Actor, in ProjectInput) (*ProjectResponse, error) {
	if !actor.canManage() {
		return nil, ErrForbidden
	}
	var resp *ProjectResponse
	err := s.repo.InTx(func(tx ProjectRepository) error {
		if err := prepare(tx, &in); err != nil {
			return err
		}
		p := Project{Status: ProjectMatching, OwnerID: actor.UserID}
		p.apply(in)
		if err := tx.CreateProject(&p); err != nil {
			return err
		}
		if err := tx.ReplaceSkills(p.ID, in.Skills); err != nil {
			return err
		}
		var err error
		resp, err = tx.FindProject(p.ID)
		return err
	})
	return resp, err
}

// Update — Team Lead / Manager คนไหนก็แก้ได้ ไม่จำกัดว่าต้องเป็น owner
func (s *projectServiceImpl) Update(actor Actor, id uint, in ProjectInput) (*ProjectResponse, error) {
	if !actor.canManage() {
		return nil, ErrForbidden
	}
	var resp *ProjectResponse
	err := s.repo.InTx(func(tx ProjectRepository) error {
		p, err := tx.LockProject(id)
		if err != nil {
			return err
		}
		if p.Status == ProjectCompleted {
			return ErrProjectCompleted
		}
		if err := prepare(tx, &in); err != nil {
			return err
		}
		sizeChanged := p.TeamSize != in.TeamSize
		p.apply(in)
		if sizeChanged {
			if err := recomputeStatus(tx, p); err != nil {
				return err
			}
		}
		if err := tx.SaveProject(p); err != nil {
			return err
		}
		if err := tx.ReplaceSkills(id, in.Skills); err != nil {
			return err
		}
		resp, err = tx.FindProject(id)
		return err
	})
	return resp, err
}

// recomputeStatus ปรับ matching/staffed ตามจำนวนคนที่ตอบรับ (ผู้เรียกต้อง lock และ save project เอง)
func recomputeStatus(tx ProjectRepository, p *Project) error {
	items, err := tx.ProjectAssignments(p.ID)
	if err != nil {
		return err
	}
	accepted := 0
	for _, a := range items {
		if a.Status == AssignmentAccepted {
			accepted++
		}
	}
	if accepted >= p.TeamSize {
		p.Status = ProjectStaffed
	} else if p.Status == ProjectStaffed {
		p.Status = ProjectMatching
	}
	return nil
}

func (s *projectServiceImpl) Delete(actor Actor, id uint) error {
	if !actor.canManage() {
		return ErrForbidden
	}
	return s.repo.InTx(func(tx ProjectRepository) error {
		p, err := tx.LockProject(id)
		if err != nil {
			return err
		}
		items, err := tx.ProjectAssignments(id)
		if err != nil {
			return err
		}
		if len(items) > 0 {
			return ErrHasAssignments
		}
		now := time.Now().UTC()
		p.DeletedAt = &now
		return tx.SaveProject(p)
	})
}

// End — ย้อนกลับไม่ได้: accepted → completed, pending → cancelled, declined คงเดิม
func (s *projectServiceImpl) End(actor Actor, id uint) (*ProjectResponse, error) {
	if !actor.canManage() {
		return nil, ErrForbidden
	}
	var resp *ProjectResponse
	err := s.repo.InTx(func(tx ProjectRepository) error {
		p, err := tx.LockProject(id)
		if err != nil {
			return err
		}
		if p.Status == ProjectCompleted {
			return ErrProjectCompleted
		}
		now := time.Now().UTC()
		items, err := tx.ProjectAssignments(id)
		if err != nil {
			return err
		}
		logs := []AssignmentLog{}
		for i := range items {
			a := &items[i]
			from := a.Status
			switch from {
			case AssignmentAccepted:
				a.Status, a.CompletedAt = AssignmentCompleted, &now
			case AssignmentPending:
				a.Status = AssignmentCancelled
			default:
				continue
			}
			if err := tx.SaveAssignment(a); err != nil {
				return err
			}
			logs = append(logs, newLog(a.ID, &from, a.Status, actor.UserID, now))
		}
		if err := tx.CreateLogs(logs); err != nil {
			return err
		}
		p.Status, p.EndedAt = ProjectCompleted, &now
		if err := tx.SaveProject(p); err != nil {
			return err
		}
		resp, err = tx.FindProject(id)
		return err
	})
	return resp, err
}
