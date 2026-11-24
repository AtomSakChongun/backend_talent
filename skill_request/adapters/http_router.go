package adapters

import (
	"go_talent/auth"

	"github.com/gofiber/fiber/v3"
)

func (h *HttpSkillRequestHandler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	requests := router.Group("/skill-requests", requireAuth)

	requests.Post("/", h.Create)      
	requests.Get("/", h.List)       
	requests.Delete("/:id", h.Cancel)
	requests.Put("/:id", auth.RequireRoles(auth.RoleTeamLeader, auth.RoleManager), h.Review)
}
