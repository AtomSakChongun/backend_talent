package adapters

import (
	"fmt"

	"go_talent/project/core"

	"gorm.io/gorm"
)

// Seed เพิ่มโปรเจกต์ตัวอย่าง (รันซ้ำได้ ข้ามชื่อที่มีแล้ว) — ต้องมี Lead/Manager และ job_position อย่างน้อย 1
func Seed(db *gorm.DB) error {
	var owner struct{ ID, RoleID uint }
	res := db.Table("users").Select("id, role_id").
		Where("role_id IN ?", []uint{core.RoleTeamLeader, core.RoleManager}).Order("id").Limit(1).Scan(&owner)
	if res.Error != nil {
		return res.Error
	}
	var jobs []uint
	if err := db.Table("job_position").Where("is_active = ?", true).Order("id").Pluck("id", &jobs).Error; err != nil {
		return err
	}
	if res.RowsAffected == 0 || len(jobs) == 0 {
		return fmt.Errorf("seed needs at least one team leader or manager and one active job_position")
	}

	samples := []core.ProjectInput{
		{Name: "Customer Portal", Description: "Self-service portal for customers", Skills: []string{"React", "TypeScript"}, TeamSize: 4, Priority: "high"},
		{Name: "Payment Gateway", Client: "Acme", Description: "Payment API integration", Skills: []string{"Go", "PostgreSQL"}, TeamSize: 3, Priority: "medium"},
		{Name: "Analytics Dashboard", Client: "Globex", Description: "Internal reporting dashboard", Skills: []string{"Python", "SQL"}, TeamSize: 2, Priority: "low"},
	}
	service := core.NewProjectService(NewGormProjectRepository(db))
	for i, in := range samples {
		var n int64
		if err := db.Table("projects").Where("name = ?", in.Name).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		in.JobPositionID = jobs[i%len(jobs)]
		if _, err := service.Create(core.Actor{UserID: owner.ID, RoleID: owner.RoleID}, in); err != nil {
			return err
		}
	}
	return nil
}
