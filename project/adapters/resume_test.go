package adapters

import (
	"testing"

	skillCore "go_talent/skill_matrix/core"
	userAdapters "go_talent/user/adapters"
	userCore "go_talent/user/core"
)

// อยู่ใน package นี้เพราะใช้ฐานข้อมูลทดสอบที่มีตาราง projects / assignments อยู่แล้ว
func TestResume(t *testing.T) {
	reset()
	for _, tbl := range []string{"master_role", "master_level", "skill_category", "master_proficiency", "master_employment"} {
		must(db.Exec("CREATE TABLE IF NOT EXISTS " + tbl + " (id bigserial PRIMARY KEY, name text)").Error)
	}
	must(db.Exec("TRUNCATE master_proficiency RESTART IDENTITY").Error)
	must(db.Exec("INSERT INTO master_proficiency (name) VALUES ('Beginner'), ('Intermediate'), ('Expert')").Error)
	must(db.Exec(`INSERT INTO projects (id, name, job_position_id, team_size, priority, status, owner_id, created_at, updated_at, ended_at) VALUES
		(1, 'Old', 1, 1, 'high', 'completed', 5, now(), now(), '2026-01-01'),
		(2, 'Now', 1, 1, 'high', 'staffed', 5, now(), now(), NULL),
		(3, 'Declined', 1, 1, 'high', 'matching', 5, now(), now(), NULL)`).Error)
	must(db.Exec(`INSERT INTO assignments (project_id, user_id, status, requested_by, requested_at, responded_at, completed_at, updated_at) VALUES
		(1, 2, 'completed', 5, now(), '2025-06-01', '2026-01-01', now()),
		(2, 2, 'accepted', 5, now(), '2026-03-01', NULL, now()),
		(3, 2, 'declined', 5, now(), '2026-04-01', NULL, now())`).Error)
	expert, beginner := uint(3), uint(1)
	extra := []skillCore.Skill{
		{Name: "Low", UserID: emp2, ProficiencyID: &beginner},
		{Name: "High", UserID: emp2, ProficiencyID: &expert},
		{Name: "Checked", UserID: emp2, ProficiencyID: &beginner, IsVerified: true},
	}
	must(db.Create(&extra).Error)
	defer db.Delete(&extra)

	svc := userCore.NewUserService(userAdapters.NewGormUserRepository(db), nil, nil)
	r, err := svc.GetResume(emp2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Profile.ID != emp2 {
		t.Fatalf("profile = %+v", r.Profile)
	}
	if len(r.Skills) != 3 || r.Skills[0].Name != "Checked" || r.Skills[1].Name != "High" || *r.Skills[1].Proficiency != "Expert" {
		t.Fatalf("skills = %+v", r.Skills)
	}
	if len(r.Projects) != 2 || r.Projects[0].Name != "Now" || r.Projects[0].EndedAt != nil ||
		r.Projects[1].Name != "Old" || r.Projects[1].EndedAt == nil || r.Projects[1].JobPosition != "Frontend Engineer" {
		t.Fatalf("projects = %+v", r.Projects)
	}
	if _, err := svc.GetResume(999); err == nil {
		t.Fatal("unknown user must fail")
	}
}
