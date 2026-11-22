package adapters

import "github.com/gofiber/fiber/v3"

// RegisterRoutes ผูก Router ทั้งหมดของ skill matrix ไว้ใต้ /skill-matrix
func (h *HttpSkillHandler) RegisterRoutes(router fiber.Router) {
	skills := router.Group("/skillmatrix")

	skills.Post("/", h.CreateSkillMatrix)
	skills.Get("/user/:userId", h.GetSkillsByUserId)
}
