package adapters

import (
	"errors"
	"strconv"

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

func (h *HttpSkillHandler) GetSkillsByUserId(c fiber.Ctx) error {
	// ParseUint ไม่รับเลขติดลบ (Atoi รับ -1 แล้วแปลงเป็น uint จะกลายเป็นเลขมหาศาล)
	userId, err := strconv.ParseUint(c.Params("userId"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	skills, err := h.service.GetSkillsByUserId(uint(userId))
	if err != nil {
		var vErr *core.ValidationError
		if errors.As(err, &vErr) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":  "Validation failed",
				"fields": vErr.Fields,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get skills",
		})
	}

	return c.JSON(skills)
}
