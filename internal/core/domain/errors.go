package domain

import "errors"

// Domain errors. Adapters translate these into transport-specific responses
// (e.g. HTTP status codes) and translate infrastructure errors into these.
var (
	ErrInvalidUser        = errors.New("invalid user")
	ErrEmailAlreadyExists = errors.New("email already exists")

	ErrInvalidProject  = errors.New("invalid project")
	ErrProjectNotFound = errors.New("project not found")

	ErrUSerNotFound = errors.New("user not found")
)
