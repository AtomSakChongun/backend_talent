package adapters

import (
	"go_talent/dropdown/core"

	"github.com/gofiber/fiber/v3"
)

type HttpDropdownHandler struct {
	service core.DropdownService
}

func NewHttpDropdownHandler(service core.DropdownService) *HttpDropdownHandler {
	return &HttpDropdownHandler{service: service}
}

// respond ส่ง list กลับ หรือ 500 พร้อมข้อความถ้า error
func respond(c fiber.Ctx, items []core.Dropdown, err error, errMsg string) error {
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": errMsg,
		})
	}
	return c.JSON(items)
}

func (h *HttpDropdownHandler) GetTeamLeaders(c fiber.Ctx) error {
	items, err := h.service.GetTeamLeaders()
	return respond(c, items, err, "Failed to get team leaders")
}

func (h *HttpDropdownHandler) GetRoles(c fiber.Ctx) error {
	items, err := h.service.GetRoles()
	return respond(c, items, err, "Failed to get roles")
}

func (h *HttpDropdownHandler) GetLevels(c fiber.Ctx) error {
	items, err := h.service.GetLevels()
	return respond(c, items, err, "Failed to get levels")
}

func (h *HttpDropdownHandler) GetJobPositions(c fiber.Ctx) error {
	items, err := h.service.GetJobPositions()
	return respond(c, items, err, "Failed to get job positions")
}

func (h *HttpDropdownHandler) GetSkillCategories(c fiber.Ctx) error {
	items, err := h.service.GetSkillCategories()
	return respond(c, items, err, "Failed to get skill categories")
}

func (h *HttpDropdownHandler) GetPoficiencies(c fiber.Ctx) error {
	items, err := h.service.GetPoficiencies()
	return respond(c, items, err, "Failed to get proficiencies")
}

func (h *HttpDropdownHandler) GetEmploymentTypes(c fiber.Ctx) error {
	items, err := h.service.GetEmploymentTypes()
	return respond(c, items, err, "Failed to get employment types")
}
