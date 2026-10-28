package domain

import "time"

// User is the domain entity. It has no json/gorm tags: each adapter
// owns its own model and maps to/from this struct.
type User struct {
	Id              int
	FirstName       string
	LastName        string
	Email           string
	Password        string
	JobTitle        string
	RoleId          int
	Role            *Role // nil when the user has no role
	LevelId         int
	YearExp         int
	TeamId          int
	DevelopmentGoal string
	IsActive        bool
	UpdatedAt       time.Time
	CreatedAt       time.Time
	UpdatedBy       string
	CreatedBy       string
}
