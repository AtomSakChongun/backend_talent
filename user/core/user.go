package core

import (
	"errors"
	"strings"
	"time"
)

type User struct {
	ID            uint   `json:"id" gorm:"primaryKey"`
	Email         string `json:"email" gorm:"unique"`
	Password      string `json:"password"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	RoleID        uint   `json:"role_id" gorm:"not null"`
	Description   string `json:"description"`
	TeamLeaderID  *uint  `json:"team_leader_id"`
	LevelID       *uint  `json:"level_id"`
	JobPositionID *uint  `json:"job_position_id"`
	Experience    *int   `json:"experience"`
	// pointer: users created before this field have NULL, and Postgres allows many NULLs in a unique index
	EmployeeCode     *string   `json:"employee_code" gorm:"uniqueIndex"`
	EmploymentTypeID *uint     `json:"employment_type_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type UserResponse struct {
	ID             uint        `json:"id"`
	Email          string      `json:"email"`
	FirstName      string      `json:"first_name"`
	LastName       string      `json:"last_name"`
	RoleName       string      `json:"role"`
	Description    string      `json:"description"`
	LevelName      string      `json:"level"`
	JobPosition    string      `json:"job_position"`
	TeamLeader     *TeamLeader `json:"team_leader,omitempty"`
	Experience     int         `json:"experience"`
	EmployeeCode   string      `json:"employee_code"`
	EmploymentType string      `json:"employment_type"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

// Resume = ข้อมูลสำหรับสร้างเรซูเม่ (frontend เป็นคน render / export PDF)
type Resume struct {
	Profile  UserResponse    `json:"profile"`
	Skills   []ResumeSkill   `json:"skills"`
	Projects []ResumeProject `json:"projects"`
}

type ResumeSkill struct {
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Proficiency *string `json:"proficiency"`
	IsVerified  bool    `json:"is_verified"`
}

// ResumeProject = โปรเจกต์ที่ตอบรับหรือทำเสร็จแล้ว; EndedAt nil = ยังทำอยู่
type ResumeProject struct {
	Name        string     `json:"name"`
	Client      string     `json:"client"`
	Description string     `json:"description"`
	JobPosition string     `json:"job_position"`
	Status      string     `json:"status"`
	StartedAt   *time.Time `json:"started_at"`
	EndedAt     *time.Time `json:"ended_at"`
}

type TeamLeader struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	RoleName  string `json:"role"`
}

var ErrInvalidCredentials = errors.New("invalid email or password")

const AllowedEmailDomain = "sirisoft.co.th"

var ErrInvalidEmailDomain = errors.New("email must be @" + AllowedEmailDomain)

// ValidationError เก็บข้อผิดพลาดราย field (key = ชื่อ field ใน JSON)
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return "validation failed"
}

var ErrUserNotFound = errors.New("user not found")

// MasterEmployment คือประเภทการจ้าง (Full-time / Part-time / Contract / Intern)
type MasterEmployment struct {
	ID   uint   `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"unique;not null"`
}

func (MasterEmployment) TableName() string { return "master_employment" }

var ErrInvalidEmploymentType = &ValidationError{Fields: map[string]string{"employment_type_id": "employment_type_id does not exist"}}

var ErrDuplicateEmployeeCode = &ValidationError{Fields: map[string]string{"employee_code": "employee_code already exists"}}

// ValidateCreateUser ตรวจว่าทุก field ถูกกรอก ยกเว้น description
func ValidateCreateUser(user User) error {
	return validateUser(user, true, 0)
}

// ValidateUpdateUser เหมือน create แต่ password ไม่บังคับ (ไม่ส่งมา = ใช้รหัสเดิม)
func ValidateUpdateUser(id uint, user User) error {
	return validateUser(user, false, id)
}

// roleEmployee mirrors auth.RoleEmployee (core must not import auth)
const roleEmployee uint = 1

func validateUser(user User, requirePassword bool, selfID uint) error {
	fields := map[string]string{}

	if user.Email == "" {
		fields["email"] = "email is required"
	} else if err := ValidateEmailDomain(user.Email); err != nil {
		fields["email"] = err.Error()
	}
	if requirePassword && user.Password == "" {
		fields["password"] = "password is required"
	}
	if strings.TrimSpace(user.FirstName) == "" {
		fields["first_name"] = "first_name is required"
	}
	if strings.TrimSpace(user.LastName) == "" {
		fields["last_name"] = "last_name is required"
	}
	if user.RoleID == 0 {
		fields["role_id"] = "role_id is required"
	}
	// only employees report to a team lead; leads and managers send null
	if user.RoleID == roleEmployee && (user.TeamLeaderID == nil || *user.TeamLeaderID == 0) {
		fields["team_leader_id"] = "team_leader_id is required"
	} else if user.TeamLeaderID != nil && selfID != 0 && *user.TeamLeaderID == selfID {
		fields["team_leader_id"] = "user cannot be their own team leader"
	}
	if user.LevelID == nil || *user.LevelID == 0 {
		fields["level_id"] = "level_id is required"
	}
	if user.JobPositionID == nil || *user.JobPositionID == 0 {
		fields["job_position_id"] = "job_position_id is required"
	}
	if user.Experience == nil {
		fields["experience"] = "experience is required"
	} else if *user.Experience < 0 {
		fields["experience"] = "experience must be 0 or greater"
	}

	// update: blank = keep current value (self-edit of a user who has none yet must still save)
	if requirePassword && user.EmployeeCode == nil {
		fields["employee_code"] = "employee_code is required"
	}
	if requirePassword && (user.EmploymentTypeID == nil || *user.EmploymentTypeID == 0) {
		fields["employment_type_id"] = "employment_type_id is required"
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// normalizeEmployment trims the employee code (blank becomes nil) and treats employment_type_id 0 as not sent
func normalizeEmployment(user *User) {
	if user.EmployeeCode != nil {
		code := strings.TrimSpace(*user.EmployeeCode)
		user.EmployeeCode = &code
		if code == "" {
			user.EmployeeCode = nil
		}
	}
	if user.EmploymentTypeID != nil && *user.EmploymentTypeID == 0 {
		user.EmploymentTypeID = nil
	}
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateEmailDomain(email string) error {
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || strings.Contains(domain, "@") || domain != AllowedEmailDomain {
		return ErrInvalidEmailDomain
	}
	return nil
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

type TokenService interface {
	Generate(user User) (token string, expiresIn int64, err error)
}

type PasswordHasher interface {
	Compare(hashed, plain string) bool
}
