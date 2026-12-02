package adapters

import "github.com/gofiber/fiber/v3"

func (h *HttpDropdownHandler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	dropdowns := router.Group("/dropdowns", requireAuth)

	dropdowns.Get("/teamleaders", h.GetTeamLeaders)
	dropdowns.Get("/roles", h.GetRoles)
	dropdowns.Get("/levels", h.GetLevels)
	dropdowns.Get("/jobpositions", h.GetJobPositions)
	dropdowns.Get("/skillcategories", h.GetSkillCategories)
	dropdowns.Get("/proficiencies", h.GetPoficiencies)
	dropdowns.Get("/employmenttypes", h.GetEmploymentTypes)
}
