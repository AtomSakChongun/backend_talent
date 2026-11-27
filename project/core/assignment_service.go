package core

import (
	"fmt"
	"strings"
	"time"
)

func newLog(assignmentID uint, from *string, to string, by uint, at time.Time) AssignmentLog {
	return AssignmentLog{AssignmentID: assignmentID, FromStatus: from, ToStatus: to, ChangedBy: by, ChangedAt: at}
}

func isActive(status string) bool {
	return status == AssignmentPending || status == AssignmentAccepted
}

// ListAssignments — Lead และ Manager เห็นทั้งหมด, Employee เห็นของตัวเอง
func (s *projectServiceImpl) ListAssignments(actor Actor, f AssignmentFilter) ([]AssignmentResponse, error) {
	f.Status = normalize(f.Status)
	if f.Status != "" && !oneOf(f.Status, AssignmentPending, AssignmentAccepted, AssignmentDeclined,
		AssignmentCompleted, AssignmentCancelled) {
		return nil, fieldError("status", "status must be pending, accepted, declined, completed or cancelled")
	}
	f.OwnerID = nil
	if !actor.canManage() {
		f.OwnerID = &actor.UserID
	}
	return s.repo.ListAssignments(f)
}

// Invite — ส่งคำเชิญหลายคนแบบ all-or-nothing
func (s *projectServiceImpl) Invite(actor Actor, projectID uint, invites []InviteInput) ([]AssignmentResponse, error) {
	if !actor.canManage() {
		return nil, ErrForbidden
	}
	var resp []AssignmentResponse
	err := s.repo.InTx(func(tx ProjectRepository) error {
		p, err := tx.LockProject(projectID)
		if err != nil {
			return err
		}
		if p.Status == ProjectCompleted {
			return ErrProjectCompleted
		}
		if err := validateInvites(tx, invites); err != nil {
			return err
		}

		current, err := tx.ProjectAssignments(projectID)
		if err != nil {
			return err
		}
		active := map[uint]bool{}
		for _, a := range current {
			if isActive(a.Status) {
				active[a.UserID] = true
			}
		}

		now := time.Now().UTC()
		items := make([]Assignment, len(invites))
		for i, in := range invites {
			if active[in.UserID] {
				return fmt.Errorf("user_id %d: %w", in.UserID, ErrAlreadyInvited)
			}
			items[i] = Assignment{
				ProjectID: projectID, UserID: in.UserID, Status: AssignmentPending,
				Message: strings.TrimSpace(in.Message), MatchScore: in.MatchScore,
				RequestedBy: actor.UserID, RequestedAt: now,
			}
		}
		if err := tx.CreateAssignments(items); err != nil {
			return err
		}
		ids := make([]uint, len(items))
		logs := make([]AssignmentLog, len(items))
		for i, a := range items {
			ids[i] = a.ID
			logs[i] = newLog(a.ID, nil, a.Status, actor.UserID, now)
		}
		if err := tx.CreateLogs(logs); err != nil {
			return err
		}
		resp, err = tx.FindAssignmentResponses(ids)
		return err
	})
	return resp, err
}

func validateInvites(repo ProjectRepository, invites []InviteInput) error {
	if len(invites) == 0 {
		return fieldError("invites", "at least one invite is required")
	}
	ids := make([]uint, len(invites))
	for i, in := range invites {
		ids[i] = in.UserID
	}
	roles, err := repo.UserRoles(ids)
	if err != nil {
		return err
	}

	fields := map[string]string{}
	seen := map[uint]bool{}
	for i, in := range invites {
		userKey := fmt.Sprintf("invites[%d].user_id", i)
		role, exists := roles[in.UserID]
		switch {
		case in.UserID == 0:
			fields[userKey] = "user_id is required"
		case seen[in.UserID]:
			fields[userKey] = "duplicate user_id"
		case !exists:
			fields[userKey] = "user not found"
		case role == RoleManager:
			fields[userKey] = "a manager cannot be invited"
		}
		seen[in.UserID] = true
		if in.MatchScore != nil && (*in.MatchScore < 0 || *in.MatchScore > MaxMatchScore) {
			fields[fmt.Sprintf("invites[%d].match_score", i)] = fmt.Sprintf("match_score must be between 0 and %d", MaxMatchScore)
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// Respond — เจ้าของคำเชิญตอบรับ / ปฏิเสธ / ล้างคำตอบ ได้จนกว่าโปรเจกต์จะจบ
func (s *projectServiceImpl) Respond(actor Actor, id uint, in RespondInput) (*AssignmentResponse, error) {
	var resp *AssignmentResponse
	err := s.repo.InTx(func(tx ProjectRepository) error {
		a, err := tx.FindAssignment(id)
		if err != nil {
			return err
		}
		if a.UserID != actor.UserID {
			return ErrForbidden
		}
		status := normalize(in.Status)
		if !oneOf(status, AssignmentAccepted, AssignmentDeclined, AssignmentPending) {
			return fieldError("status", "status must be accepted, declined or pending")
		}

		p, err := tx.LockProject(a.ProjectID)
		if err != nil {
			return err
		}
		// อ่านใหม่หลังได้ lock เพราะสถานะอาจเปลี่ยนระหว่างรอ
		if a, err = tx.FindAssignment(id); err != nil {
			return err
		}
		if a.Status == AssignmentCompleted || a.Status == AssignmentCancelled {
			return ErrAssignmentClosed
		}
		if p.Status == ProjectCompleted {
			return ErrProjectCompleted
		}
		// เคย declined แล้วถูกเชิญใหม่: กลับมาใช้คำเชิญเก่าไม่ได้ เพราะจะ active ซ้ำ 2 แถว
		if !isActive(a.Status) && isActive(status) {
			others, err := tx.ProjectAssignments(p.ID)
			if err != nil {
				return err
			}
			for _, o := range others {
				if o.ID != a.ID && o.UserID == a.UserID && isActive(o.Status) {
					return ErrAlreadyInvited
				}
			}
		}

		now := time.Now().UTC()
		from := a.Status
		a.Status, a.RespondedAt, a.DeclineReason = status, &now, nil
		if status == AssignmentPending {
			a.RespondedAt = nil
		}
		if status == AssignmentDeclined && in.DeclineReason != nil {
			if reason := strings.TrimSpace(*in.DeclineReason); reason != "" {
				a.DeclineReason = &reason
			}
		}
		if err := tx.SaveAssignment(a); err != nil {
			return err
		}
		if from != status {
			if err := tx.CreateLogs([]AssignmentLog{newLog(id, &from, status, actor.UserID, now)}); err != nil {
				return err
			}
		}

		before := p.Status
		if err := recomputeStatus(tx, p); err != nil {
			return err
		}
		if p.Status != before {
			if err := tx.SaveProject(p); err != nil {
				return err
			}
		}
		items, err := tx.FindAssignmentResponses([]uint{id})
		if err != nil {
			return err
		}
		resp = &items[0]
		return nil
	})
	return resp, err
}
