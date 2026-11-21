package core

import (
	"errors"
	"strings"
	"time"
)

type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Email        string    `json:"email" gorm:"unique"`
	Password     string    `json:"password"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	RoleID       uint      `json:"role_id" gorm:"not null"`
	Description  string    `json:"description"`
	TeamLeaderID *uint     `json:"team_leader_id"`
	Experience   int       `json:"experience"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserResponse struct {
	ID          uint        `json:"id"`
	Email       string      `json:"email"`
	FirstName   string      `json:"first_name"`
	LastName    string      `json:"last_name"`
	RoleName    string      `json:"role"`
	Description string      `json:"description"`
	TeamLeader  *TeamLeader `json:"team_leader,omitempty"`
	Experience   int        `json:"experience"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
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

type Dropdown struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
