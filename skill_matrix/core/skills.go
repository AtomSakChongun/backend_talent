package core

import (
	"strings"
	"time"
)

type Skill struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name"`
	UserID        uint      `json:"user_id"`
	CategoryID    uint      `json:"category_id"`
	ProficiencyID *uint     `json:"proficiency_id"`
	IsVerified    bool      `json:"is_verified"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type SkillResponse struct {
	ID              uint      `json:"id"`
	Name            string    `json:"name"`
	UserID          uint      `json:"user_id"`
	CategoryName    string    `json:"category_name"`
	ProficiencyName *string   `json:"proficiency_name,omitempty"`
	IsVerified      bool      `json:"is_verified"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// InDemandSkill = skill ที่โปรเจกต์ที่เปิดรับคน (matching) ต้องการ แต่ user คนนี้ยังไม่มี
type InDemandSkill struct {
	Name         string `json:"name"`
	ProjectCount int    `json:"project_count"` // จำนวนโปรเจกต์ที่เปิดอยู่ที่ต้องการ skill นี้
	HolderCount  int    `json:"holder_count"`  // จำนวนพนักงานที่มี skill นี้แล้ว (น้อย = ขาดแคลน)
}

// TableName บอก GORM ว่า struct นี้ใช้ตารางไหน (ถ้าไม่ระบุ GORM จะหาตาราง "skills")
func (Skill) TableName() string {
	return "skill matrix"
}

// ValidationError เก็บข้อผิดพลาดราย field (key = ชื่อ field ใน JSON)
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

func ValidateCreateSkill(skill Skill) error {
	fields := map[string]string{}

	if strings.TrimSpace(skill.Name) == "" {
		fields["name"] = "name is required"
	}
	if skill.UserID == 0 {
		fields["user_id"] = "user_id is required"
	}
	if skill.CategoryID == 0 {
		fields["category_id"] = "category_id is required"
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}
