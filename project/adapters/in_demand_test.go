package adapters

import (
	"testing"

	skillAdapters "go_talent/skill_matrix/adapters"
	skillCore "go_talent/skill_matrix/core"
)

// อยู่ใน package นี้เพราะใช้ฐานข้อมูลทดสอบที่มีตาราง projects อยู่แล้ว
func TestInDemandSkills(t *testing.T) {
	reset()
	must(db.Exec(`INSERT INTO projects (id, name, job_position_id, team_size, priority, status, owner_id, created_at, updated_at) VALUES
		(1, 'A', 1, 1, 'high', 'matching', 5, now(), now()),
		(2, 'B', 1, 1, 'high', 'matching', 5, now(), now()),
		(3, 'C', 1, 1, 'high', 'completed', 5, now(), now())`).Error)
	must(db.Exec(`INSERT INTO project_skills (project_id, name, position) VALUES
		(1, 'react', 0), (1, 'AWS', 1), (2, 'aws', 0), (2, 'Go', 1), (3, 'Rust', 0)`).Error)
	extra := []skillCore.Skill{{Name: "Go", UserID: emp2}, {Name: "go", UserID: emp3}}
	must(db.Create(&extra).Error)
	defer db.Delete(&extra)

	got, err := skillAdapters.NewGormSkillRepository(db).GetInDemandSkills(emp1)
	if err != nil {
		t.Fatal(err)
	}
	// emp1 มี React แล้ว → ไม่แสดง, Rust อยู่ในโปรเจกต์ที่ปิดแล้ว → ไม่แสดง, AWS ไม่มีใครมี → มาก่อน Go (2 คน)
	want := []skillCore.InDemandSkill{{Name: "AWS", ProjectCount: 2, HolderCount: 0}, {Name: "Go", ProjectCount: 1, HolderCount: 2}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
