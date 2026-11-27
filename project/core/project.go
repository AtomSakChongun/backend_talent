package core

import (
	"errors"
	"time"
)

// สถานะของโปรเจกต์
const (
	ProjectDraft     = "draft"
	ProjectMatching  = "matching"
	ProjectStaffed   = "staffed"
	ProjectCompleted = "completed"
)

// สถานะของคำเชิญ
const (
	AssignmentPending   = "pending"
	AssignmentAccepted  = "accepted"
	AssignmentDeclined  = "declined"
	AssignmentCompleted = "completed"
	AssignmentCancelled = "cancelled"
)

// role id ตามตาราง master_role (ต้องตรงกับ go_talent/auth)
const (
	RoleEmployee   uint = 1
	RoleTeamLeader uint = 2
	RoleManager    uint = 3
)

const (
	MaxNameLength = 150
	MaxTeamSize   = 1<<31 - 1
	MaxMatchScore = 98
	DefaultClient = "Internal"
)

type Project struct {
	ID            uint   `gorm:"primaryKey"`
	Name          string `gorm:"type:varchar(150);not null"`
	Client        string `gorm:"not null;default:Internal"`
	Description   string `gorm:"not null;default:''"`
	JobPositionID uint   `gorm:"not null"`
	TeamSize      int    `gorm:"type:integer;not null"`
	Priority      string `gorm:"type:varchar(10);not null"`
	Status        string `gorm:"type:varchar(20);not null"`
	OwnerID       uint   `gorm:"not null"`
	EndedAt       *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func (Project) TableName() string { return "projects" }

type ProjectSkill struct {
	ID        uint   `gorm:"primaryKey"`
	ProjectID uint   `gorm:"not null"`
	Name      string `gorm:"not null"`
	Position  int    `gorm:"type:integer;not null"`
}

func (ProjectSkill) TableName() string { return "project_skills" }

type Assignment struct {
	ID            uint      `gorm:"primaryKey"`
	ProjectID     uint      `gorm:"not null;index"`
	UserID        uint      `gorm:"not null;index"`
	Status        string    `gorm:"type:varchar(20);not null"`
	Message       string    `gorm:"not null;default:''"`
	MatchScore    *int      `gorm:"type:integer"`
	RequestedBy   uint      `gorm:"not null"`
	RequestedAt   time.Time `gorm:"not null"`
	RespondedAt   *time.Time
	DeclineReason *string
	CompletedAt   *time.Time
	UpdatedAt     time.Time
}

func (Assignment) TableName() string { return "assignments" }

// AssignmentLog — FromStatus เป็น nil ตอนสร้างคำเชิญ
type AssignmentLog struct {
	ID           uint      `gorm:"primaryKey"`
	AssignmentID uint      `gorm:"not null;index"`
	FromStatus   *string   `gorm:"type:varchar(20)"`
	ToStatus     string    `gorm:"type:varchar(20);not null"`
	ChangedBy    uint      `gorm:"not null"`
	ChangedAt    time.Time `gorm:"not null"`
}

func (AssignmentLog) TableName() string { return "assignment_logs" }

type ProjectResponse struct {
	ID            uint       `json:"id"`
	Name          string     `json:"name"`
	Client        string     `json:"client"`
	Description   string     `json:"description"`
	Skills        []string   `json:"skills" gorm:"-"`
	JobPositionID uint       `json:"job_position_id"`
	JobPosition   string     `json:"job_position"`
	TeamSize      int        `json:"team_size"`
	Priority      string     `json:"priority"`
	Status        string     `json:"status"`
	OwnerID       uint       `json:"owner_id"`
	AcceptedCount int64      `json:"accepted_count"`
	PendingCount  int64      `json:"pending_count"`
	EndedAt       *time.Time `json:"ended_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type Requester struct {
	ID        uint   `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type AssignmentResponse struct {
	ID            uint       `json:"id"`
	ProjectID     uint       `json:"project_id"`
	UserID        uint       `json:"user_id"`
	Status        string     `json:"status"`
	Message       string     `json:"message"`
	MatchScore    *int       `json:"match_score"`
	RequestedBy   Requester  `json:"requested_by"`
	RequestedAt   time.Time  `json:"requested_at"`
	RespondedAt   *time.Time `json:"responded_at"`
	DeclineReason *string    `json:"decline_reason"`
	CompletedAt   *time.Time `json:"completed_at"`
}

// ProjectInput คือ body ของ POST และ PUT — ไม่มี status / owner_id / ended_at
// ถ้า client ส่งมาจะถูกเพิกเฉย
type ProjectInput struct {
	Name          string   `json:"name"`
	Client        string   `json:"client"`
	Description   string   `json:"description"`
	Skills        []string `json:"skills"`
	JobPositionID uint     `json:"job_position_id"`
	TeamSize      int      `json:"team_size"`
	Priority      string   `json:"priority"`
}

type InviteInput struct {
	UserID     uint   `json:"user_id"`
	Message    string `json:"message"`
	MatchScore *int   `json:"match_score"`
}

type InviteBody struct {
	Invites []InviteInput `json:"invites"`
}

type RespondInput struct {
	Status        string  `json:"status"`
	DeclineReason *string `json:"decline_reason"`
}

// Actor คือคนที่เรียก API (มาจาก JWT)
type Actor struct {
	UserID uint
	RoleID uint
}

func (a Actor) canManage() bool {
	return a.RoleID == RoleTeamLeader || a.RoleID == RoleManager
}

type ProjectFilter struct {
	Status   string
	Priority string
	Search   string
}

// AssignmentFilter — OwnerID คือขอบเขตตาม role ส่วน UserID คือ filter จาก query
type AssignmentFilter struct {
	ProjectID *uint
	UserID    *uint
	OwnerID   *uint
	Status    string
}

var (
	ErrProjectNotFound    = errors.New("project not found")
	ErrAssignmentNotFound = errors.New("assignment not found")
	ErrForbidden          = errors.New("you do not have permission to perform this action")
	ErrProjectCompleted   = errors.New("this project is already completed")
	ErrHasAssignments     = errors.New("this project has assignments. End the project instead")
	ErrAlreadyInvited     = errors.New("user already has a pending or accepted assignment in this project")
	ErrAssignmentClosed   = errors.New("this assignment is already completed or cancelled")
)

// ValidationError เก็บข้อผิดพลาดราย field (key = ชื่อ field ใน JSON)
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

func fieldError(field, msg string) error {
	return &ValidationError{Fields: map[string]string{field: msg}}
}
