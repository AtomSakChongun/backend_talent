package http

import (
	"errors"

	"talent/internal/core/domain"

	"github.com/gofiber/fiber/v3"
)

// errorResponse is the body of every non-2xx response.
type errorResponse struct {
	Error string `json:"error" example:"email already exists"`
} //	@name	ErrorResponse

func writeErrorMessage(c fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(errorResponse{Error: message})
}

// writeError maps domain errors to HTTP status codes.
func writeError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidUser),
		errors.Is(err, domain.ErrInvalidProject):
		return writeErrorMessage(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		return writeErrorMessage(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrProjectNotFound),
		errors.Is(err, domain.ErrUSerNotFound):
		return writeErrorMessage(c, fiber.StatusNotFound, err.Error())
	default:
		return writeErrorMessage(c, fiber.StatusInternalServerError, "Internal server error")
	}
}
