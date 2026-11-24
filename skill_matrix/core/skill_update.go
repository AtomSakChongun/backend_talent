package core

import "errors"

const (
	RoleEmployee   uint = 1
	RoleTeamLeader uint = 2
	RoleManager    uint = 3
)

type Actor struct {
	UserID uint
	RoleID uint
}

type UpdateSkillInput struct {
	ProficiencyID *uint `json:"proficiency_id"`
	IsVerified    *bool `json:"is_verified"`
}

var (
	ErrSkillNotFound = errors.New("skill not found")
	ErrForbidden     = errors.New("you do not have permission to perform this action")
	ErrRaiseNeedsApproval = errors.New("raising your own level needs approval: send a request to POST /skill-requests")
	ErrCannotVerifySelf   = errors.New("only your team lead or a manager can verify your skills")
)
