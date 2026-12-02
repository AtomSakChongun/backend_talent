package adapters

import "github.com/gofiber/fiber/v3"

func (h *HttpSkillHandler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	skills := router.Group("/skillmatrix", requireAuth)

	skills.Post("/", h.CreateSkillMatrix)
	skills.Get("/user/:userId", h.GetSkillsByUserId)
	skills.Get("/user/:userId/in-demand", h.GetInDemandSkills)
	skills.Put("/:id", h.UpdateSkill)   
	skills.Delete("/:id", h.DeleteSkill)
}
