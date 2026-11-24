package core

import (
	"errors"
	"time"
)

// สถานะของคำขอเลื่อน proficiency
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusDeclined = "declined"
)

// role id ตามตาราง master_role (ต้องตรงกับ go_talent/auth)
const (
	RoleEmployee   uint = 1
	RoleTeamLeader uint = 2
	RoleManager    uint = 3
)

// SkillRequest = 1 แถวในตาราง requset_skill
type SkillRequest struct {
	ID                uint       `json:"id" gorm:"primaryKey"`
	SkillID           uint       `json:"skill_matrix_id" gorm:"column:skill_id"`
	UserID            uint       `json:"user_id"`
	TeamleadID        *uint      `json:"teamlead_id" gorm:"column:teamlead_id"`
	FromProficiencyID *uint      `json:"from_proficiency_id"`
	ToProficiencyID   uint       `json:"to_proficiency_id"`
	Status            string     `json:"status" gorm:"type:varchar(20);not null;default:pending"`
	ReviewedBy        *uint      `json:"reviewed_by"`
	ReviewedAt        *time.Time `json:"reviewed_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// TableName — ชื่อตารางใน Supabase สะกดว่า "requset_skill"
func (SkillRequest) TableName() string {
	return "requset_skill"
}

// SkillRequestResponse คือข้อมูลที่ส่งกลับให้ frontend (มีชื่อ skill / คน / proficiency แล้ว)
type SkillRequestResponse struct {
	ID                uint       `json:"id"`
	SkillMatrixID     uint       `json:"skill_matrix_id"`
	SkillName         string     `json:"skill_name"`
	UserID            uint       `json:"user_id"`
	UserName          string     `json:"user_name"`
	TeamleadID        *uint      `json:"teamlead_id"`
	FromProficiencyID *uint      `json:"from_proficiency_id"`
	FromProficiency   *string    `json:"from_proficiency"`
	ToProficiencyID   uint       `json:"to_proficiency_id"`
	ToProficiency     string     `json:"to_proficiency"`
	Status            string     `json:"status"`
	ReviewedBy        *uint      `json:"reviewed_by"`
	ReviewedAt        *time.Time `json:"reviewed_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// CreateInput คือคำขอ 1 skill
type CreateInput struct {
	SkillMatrixID   uint `json:"skill_matrix_id"`
	ToProficiencyID uint `json:"to_proficiency_id"`
}

// CreateBody คือ body ของ POST /skill-requests — รับได้ 2 แบบ
//
//	ทีละ skill: { "skill_matrix_id": 2, "to_proficiency_id": 3 }
//	หลาย skill: { "requests": [ { "skill_matrix_id": 2, "to_proficiency_id": 3 }, ... ] }
type CreateBody struct {
	CreateInput
	Requests []CreateInput `json:"requests"`
}

// MaxRequestsPerBatch จำกัดจำนวน skill ที่ส่งได้ในครั้งเดียว
const MaxRequestsPerBatch = 50

// ReviewInput คือ body ของ PUT /skill-requests/:id
type ReviewInput struct {
	Status string `json:"status"`
}

// Actor คือคนที่เรียก API (มาจาก JWT)
type Actor struct {
	UserID uint
	RoleID uint
}

// ListFilter ใช้กรองรายการคำขอ — field ที่เป็น nil/ว่าง = ไม่กรอง
type ListFilter struct {
	Status     string
	UserID     *uint
	TeamleadID *uint
}

var (
	ErrRequestNotFound = errors.New("skill request not found")
	ErrSkillNotFound   = errors.New("skill not found")
	ErrForbidden       = errors.New("you do not have permission to perform this action")
	ErrAlreadyPending  = errors.New("this skill already has a pending request")
	ErrNotPending      = errors.New("this request has already been reviewed")
)

// ValidationError เก็บข้อผิดพลาดราย field (key = ชื่อ field ใน JSON)
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

func fieldError(field, msg string) error {
	return &ValidationError{Fields: map[string]string{field: msg}}
}
