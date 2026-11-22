package adapters

import "github.com/gofiber/fiber/v3"

// RegisterRoutes ผูก Router ทั้งหมดของ dropdown ไว้ใต้ /dropdowns
func (h *HttpDropdownHandler) RegisterRoutes(router fiber.Router) {
	dropdowns := router.Group("/dropdowns")

	dropdowns.Get("/teamleaders", h.GetTeamLeaders)
	dropdowns.Get("/roles", h.GetRoles)
	dropdowns.Get("/levels", h.GetLevels)
	dropdowns.Get("/jobpositions", h.GetJobPositions)
	dropdowns.Get("/skillcategories", h.GetSkillCategories)
	dropdowns.Get("/proficiencies", h.GetPoficiencies)
}
