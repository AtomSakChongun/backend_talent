package adapters

import (
	"errors"
	"strconv"

	"go_talent/auth"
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

func (h *HttpSkillHandler) GetInDemandSkills(c fiber.Ctx) error {
	userId, err := strconv.ParseUint(c.Params("userId"), 10, 64)
	if err != nil || userId == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}
	skills, err := h.service.GetInDemandSkills(uint(userId))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get in-demand skills"})
	}
	return c.JSON(skills)
}

func actorFrom(c fiber.Ctx) core.Actor {
	return core.Actor{UserID: auth.CurrentUserID(c), RoleID: auth.CurrentRoleID(c)}
}

func parseSkillID(c fiber.Ctx) (uint, bool) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func writeError(c fiber.Ctx, err error, fallback string) error {
	var vErr *core.ValidationError
	switch {
	case errors.As(err, &vErr):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":  "Validation failed",
			"fields": vErr.Fields,
		})
	case errors.Is(err, core.ErrSkillNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, core.ErrForbidden),
		errors.Is(err, core.ErrRaiseNeedsApproval),
		errors.Is(err, core.ErrCannotVerifySelf):
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fallback})
	}
}

func (h *HttpSkillHandler) UpdateSkill(c fiber.Ctx) error {
	id, ok := parseSkillID(c)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid skill ID"})
	}
	var input core.UpdateSkillInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	skill, err := h.service.UpdateSkill(actorFrom(c), id, input)
	if err != nil {
		return writeError(c, err, "Failed to update skill")
	}
	return c.JSON(skill)
}

func (h *HttpSkillHandler) DeleteSkill(c fiber.Ctx) error {
	id, ok := parseSkillID(c)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid skill ID"})
	}
	if err := h.service.DeleteSkill(actorFrom(c), id); err != nil {
		return writeError(c, err, "Failed to delete skill")
	}
	return c.SendStatus(fiber.StatusNoContent)
}
