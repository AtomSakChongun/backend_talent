package adapters

import (
	"errors"

	"go_talent/skill_matrix/core"

	"github.com/gofiber/fiber/v3"
)

// primary adapter: รับ HTTP request แล้วส่งต่อให้ service
type HttpSkillHandler struct {
	service core.SkillService
}

func NewHttpSkillHandler(service core.SkillService) *HttpSkillHandler {
	return &HttpSkillHandler{service: service}
}

func (h *HttpSkillHandler) CreateSkillMatrix(c fiber.Ctx) error {
	var skill core.Skill
	if err := c.Bind().Body(&skill); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := h.service.CreateSkillMatrix(skill); err != nil {
		var vErr *core.ValidationError
		if errors.As(err, &vErr) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": vErr.Fields,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create skill",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Skill created successfully",
	})
}
