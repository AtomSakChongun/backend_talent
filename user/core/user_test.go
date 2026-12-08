package core

import "testing"

func TestEmploymentValidation(t *testing.T) {
	one, exp := uint(1), 0
	base := User{Email: "a@" + AllowedEmailDomain, Password: "x", FirstName: "A", LastName: "B",
		RoleID: 1, TeamLeaderID: &one, LevelID: &one, JobPositionID: &one, Experience: &exp}

	fieldErr := func(err error, f string) bool {
		v, ok := err.(*ValidationError)
		return ok && v.Fields[f] != ""
	}

	u := base
	blank := "  "
	u.EmployeeCode = &blank
	normalizeEmployment(&u)
	err := ValidateCreateUser(u)
	if !fieldErr(err, "employee_code") || !fieldErr(err, "employment_type_id") {
		t.Fatalf("create must require both fields, got %v", err)
	}
	if err := ValidateUpdateUser(2, u); err != nil {
		t.Fatalf("update must allow blank (keep current), got %v", err)
	}

	code, zero, fullTime := "EMP-001", uint(0), uint(1)
	u.EmployeeCode, u.EmploymentTypeID = &code, &zero
	normalizeEmployment(&u)
	if !fieldErr(ValidateCreateUser(u), "employment_type_id") {
		t.Fatal("employment_type_id 0 must count as missing")
	}
	u.EmploymentTypeID = &fullTime
	if err := ValidateCreateUser(u); err != nil {
		t.Fatalf("valid user rejected: %v", err)
	}
}

func TestTeamLeaderOnlyRequiredForEmployees(t *testing.T) {
	one, exp := uint(1), 0
	u := User{Email: "a@" + AllowedEmailDomain, FirstName: "A", LastName: "B",
		RoleID: 3, LevelID: &one, JobPositionID: &one, Experience: &exp}
	if err := ValidateUpdateUser(2, u); err != nil {
		t.Fatalf("manager without team lead rejected: %v", err)
	}
	u.RoleID = roleEmployee
	if v, ok := ValidateUpdateUser(2, u).(*ValidationError); !ok || v.Fields["team_leader_id"] == "" {
		t.Fatal("employee without team lead must be rejected")
	}
}
